// Redis cache of device key lookups so POST /telemetry does not hit PostgreSQL per request.
// Unknown keys are cached briefly too, so a device retrying a bad key cannot hammer the database.

package cache

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"

	"github.com/redis/go-redis/v9"
)

type DeviceKeys struct {
	rdb      *redis.Client
	inner    DeviceKeyLookup
	ttl      time.Duration
	notFound time.Duration
}

const unknownKeyMarker = "-"

func NewDeviceKeys(rdb *redis.Client, inner DeviceKeyLookup) *DeviceKeys {
	return &DeviceKeys{rdb: rdb, inner: inner, ttl: 5 * time.Minute, notFound: 30 * time.Second}
}

func (c *DeviceKeys) FindByAPIKeyHash(ctx context.Context, hash string) (dto.DeviceIdentity, error) {
	key := "device_key:" + hash

	if raw, err := c.rdb.Get(ctx, key).Result(); err == nil {
		if raw == unknownKeyMarker {
			return dto.DeviceIdentity{}, database.ErrNotFound
		}
		var v dto.DeviceIdentity
		if json.Unmarshal([]byte(raw), &v) == nil {
			return v, nil
		}
	}

	v, err := c.inner.FindByAPIKeyHash(ctx, hash)
	switch {
	case errors.Is(err, database.ErrNotFound):
		_ = c.rdb.Set(ctx, key, unknownKeyMarker, c.notFound).Err()
		return dto.DeviceIdentity{}, database.ErrNotFound
	case err != nil:
		return dto.DeviceIdentity{}, err
	}
	if raw, err := json.Marshal(v); err == nil {
		_ = c.rdb.Set(ctx, key, raw, c.ttl).Err()
	}
	return v, nil
}
