#!/bin/sh
set -e

run_with_race() {
    local dir=$1
    local label=$2
    echo ""
    echo "============================================================"
    echo "  Running: $label  (with -race flag)"
    echo "============================================================"
    cd /app/$dir
    go run -race .
    cd /app
}

run_with_race "part1_examples" "Part 1 Examples — Retry Patterns"
run_with_race "part2_examples" "Part 2 Examples — Idempotency Middleware"
run_with_race "task1"          "Task 1 — Resilient HTTP Client"
run_with_race "task2"          "Task 2 — Loan Repayment / Idempotency"
