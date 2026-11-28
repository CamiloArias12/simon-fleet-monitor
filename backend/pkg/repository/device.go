// Devices in PostgreSQL. Only an active device installed in a vehicle authenticates; a revoked key has a NULL
// hash, so it never matches. last_seen_at is written in bulk and never moves backwards.

package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DeviceRepository struct {
	db *gorm.DB
}

func NewDeviceRepository(db *gorm.DB) *DeviceRepository {
	return &DeviceRepository{db: db}
}

func (r *DeviceRepository) FindByAPIKeyHash(ctx context.Context, hash string) (dto.DeviceIdentity, error) {
	var id dto.DeviceIdentity
	err := r.db.WithContext(ctx).Raw(`
		SELECT d.id, d.vehicle_id, v.tank_capacity_liters
		FROM devices d JOIN vehicles v ON v.id = d.vehicle_id
		WHERE d.api_key_hash = ? AND d.status = ?`, hash, database.DeviceStatusActive).Take(&id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dto.DeviceIdentity{}, database.ErrNotFound
	}
	if err != nil {
		return dto.DeviceIdentity{}, err
	}
	return id, nil
}

func (r *DeviceRepository) UpdateLastSeen(ctx context.Context, seen map[uuid.UUID]time.Time) error {
	if len(seen) == 0 {
		return nil
	}
	args := make([]any, 0, len(seen)*2)
	rows := make([]string, 0, len(seen))
	for id, at := range seen {
		args = append(args, id, at)
		rows = append(rows, "(?::uuid, ?::timestamptz)")
	}
	query := `UPDATE devices AS d
		SET last_seen_at = GREATEST(COALESCE(d.last_seen_at, s.seen_at), s.seen_at),
		    api_key_last_used_at = now()
		FROM (VALUES ` + strings.Join(rows, ", ") + `) AS s(id, seen_at)
		WHERE d.id = s.id`
	return r.db.WithContext(ctx).Exec(query, args...).Error
}
