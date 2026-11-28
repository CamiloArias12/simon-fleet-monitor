# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Copy go mod files first for better caching
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o bin/main ./cmd/api && \
    CGO_ENABLED=0 go build -o bin/worker ./cmd/worker && \
    CGO_ENABLED=0 go build -o bin/db ./cmd/db

# Final stage
FROM alpine:latest

RUN apk add --no-cache ca-certificates curl && mkdir -p /var/log/app

WORKDIR /app
COPY --from=builder /app/bin ./bin

EXPOSE 3000

HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:3000/ping || exit 1

# The same image runs the worker with: entrypoint ["/app/bin/worker"]
ENTRYPOINT ["/app/bin/main"]
