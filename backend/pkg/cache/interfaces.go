// Sources (implemented by the repositories) the caches fall back to when Redis has no data.

package cache

import (
	"context"
	"time"

	"simon-fleet-api/pkg/dto"

	"github.com/google/uuid"
)

type DeviceKeyLookup interface {
	FindByAPIKeyHash(ctx context.Context, hash string) (dto.DeviceIdentity, error)
}

type FuelHistory interface {
	FuelHistory(ctx context.Context, vehicleID uuid.UUID, since time.Time) ([]dto.FuelSample, error)
}
