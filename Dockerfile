FROM golang:1.21-alpine

RUN apk add --no-cache gcc musl-dev

WORKDIR /app

COPY part1_examples/ ./part1_examples/
COPY part2_examples/ ./part2_examples/
COPY task1/          ./task1/
COPY task2/          ./task2/

WORKDIR /app/task2
RUN go mod tidy

COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

WORKDIR /app

CMD ["/entrypoint.sh"]
