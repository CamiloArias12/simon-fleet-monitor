// Batching options for consumers. MaxMessages is also the prefetch, so RabbitMQ never sends more than one batch ahead.

package queue

import (
	"context"
	"time"
)

type BatchHandler func(ctx context.Context, bodies [][]byte) error

type BatchOptions struct {
	MaxMessages int
	MaxWait     time.Duration
}
