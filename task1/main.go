package main

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"time"
)

type RetryConfig struct {
	MaxRetries int
	BaseDelay  time.Duration
	MaxDelay   time.Duration
}

// IsRetryable returns true for transient errors worth retrying.
func IsRetryable(resp *http.Response, err error) bool {
	if err != nil {
		return true
	}
	switch resp.StatusCode {
	case 429, 500, 502, 503, 504:
		return true
	}
	return false
}

// CalculateBackoff returns exponential backoff duration with Full Jitter.
func CalculateBackoff(attempt int, cfg RetryConfig) time.Duration {
	backoff := cfg.BaseDelay * time.Duration(math.Pow(2, float64(attempt)))
	if backoff > cfg.MaxDelay {
		backoff = cfg.MaxDelay
	}
	return time.Duration(rand.Int63n(int64(backoff) + 1))
}

type PaymentClient struct {
	httpClient *http.Client
	cfg        RetryConfig
	url        string
}

func NewPaymentClient(url string, cfg RetryConfig) *PaymentClient {
	return &PaymentClient{
		httpClient: &http.Client{Timeout: 5 * time.Second},
		cfg:        cfg,
		url:        url,
	}
}

// ExecutePayment sends the payment request with retry logic respecting context cancellation.
func (c *PaymentClient) ExecutePayment(ctx context.Context) (*http.Response, error) {
	var (
		resp *http.Response
		err  error
	)

	for attempt := 0; attempt < c.cfg.MaxRetries; attempt++ {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		req, reqErr := http.NewRequestWithContext(ctx, http.MethodPost, c.url, nil)
		if reqErr != nil {
			return nil, reqErr
		}

		resp, err = c.httpClient.Do(req)

		if err == nil && !IsRetryable(resp, nil) {
			fmt.Printf("Attempt %d: Success! Status: %d\n", attempt+1, resp.StatusCode)
			return resp, nil
		}

		statusCode := 0
		if resp != nil {
			statusCode = resp.StatusCode
			resp.Body.Close()
		}

		if attempt == c.cfg.MaxRetries-1 {
			if err != nil {
				fmt.Printf("Attempt %d: Final failure: %v\n", attempt+1, err)
			} else {
				fmt.Printf("Attempt %d: Final failure: status %d\n", attempt+1, statusCode)
			}
			break
		}

		waitDuration := CalculateBackoff(attempt, c.cfg)

		if err != nil {
			fmt.Printf("Attempt %d failed (error: %v), waiting %v...\n", attempt+1, err, waitDuration)
		} else {
			fmt.Printf("Attempt %d failed (status: %d), waiting %v...\n", attempt+1, statusCode, waitDuration)
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(waitDuration):
		}
	}

	if err != nil {
		return nil, fmt.Errorf("all %d attempts failed: %w", c.cfg.MaxRetries, err)
	}
	return resp, fmt.Errorf("all %d attempts failed with status %d", c.cfg.MaxRetries, resp.StatusCode)
}

func main() {
	rand.Seed(time.Now().UnixNano())

	var requestCount int32

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&requestCount, 1)
		if n <= 3 {
			fmt.Printf("[Server] Request #%d -> 503 Service Unavailable\n", n)
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		fmt.Printf("[Server] Request #%d -> 200 OK\n", n)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "success"}`))
	}))
	defer ts.Close()

	fmt.Println("=== Task 1: Resilient HTTP Client ===")
	fmt.Printf("Test server: %s\n\n", ts.URL)

	cfg := RetryConfig{
		MaxRetries: 5,
		BaseDelay:  500 * time.Millisecond,
		MaxDelay:   10 * time.Second,
	}

	client := NewPaymentClient(ts.URL+"/pay", cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	resp, err := client.ExecutePayment(ctx)
	if err != nil {
		fmt.Printf("\nPayment failed: %v\n", err)
		return
	}
	defer resp.Body.Close()
	fmt.Printf("\nPayment completed successfully! Final status: %d\n", resp.StatusCode)
}
