// Publishes realtime events on Redis Pub/Sub, which stores nothing: clients of a down instance resync over REST.

package realtime

import (
	"context"
	"encoding/json"

	"simon-fleet-api/pkg/dto"

	"github.com/redis/go-redis/v9"
)

type Publisher struct {
	rdb *redis.Client
}

func NewPublisher(rdb *redis.Client) *Publisher {
	return &Publisher{rdb: rdb}
}

func (p *Publisher) PublishEvent(ctx context.Context, event dto.Event) error {
	raw, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return p.rdb.Publish(ctx, dto.EventsChannel, raw).Err()
}
