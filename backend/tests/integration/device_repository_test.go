//go:build integration

// DeviceRepository against PostgreSQL: only an active device installed in a vehicle authenticates, and
// last_seen_at never moves backwards.

package integration

import (
	"testing"
	"time"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFindByAPIKeyHashReturnsTheDeviceAndItsVehicle(t *testing.T) {
	reset(t)
	v := seedVehicle(t, "Camión 01", "KLM123")
	d := seedDevice(t, &v.ID, "DEV-0001-AA11", "hash-1", database.DeviceStatusActive)

	id, err := repository.NewDeviceRepository(db).FindByAPIKeyHash(ctx, "hash-1")

	require.NoError(t, err)
	assert.Equal(t, d.ID, id.ID)
	assert.Equal(t, v.ID, id.VehicleID)
	assert.Equal(t, 60.0, id.TankCapacityLiters)
}

func TestFindByAPIKeyHashRejectsDevicesThatCannotReport(t *testing.T) {
	reset(t)
	v := seedVehicle(t, "Camión 01", "KLM123")
	seedDevice(t, &v.ID, "DEV-0001-AA11", "inactive", database.DeviceStatusInactive)
	seedDevice(t, nil, "DEV-0002-BB22", "in-storage", database.DeviceStatusActive)
	repo := repository.NewDeviceRepository(db)

	for name, hash := range map[string]string{"inactive": "inactive", "not installed": "in-storage", "unknown": "nope"} {
		t.Run(name, func(t *testing.T) {
			_, err := repo.FindByAPIKeyHash(ctx, hash)
			assert.ErrorIs(t, err, database.ErrNotFound)
		})
	}
}

func TestUpdateLastSeenNeverMovesBackwards(t *testing.T) {
	reset(t)
	v := seedVehicle(t, "Camión 01", "KLM123")
	d := seedDevice(t, &v.ID, "DEV-0001-AA11", "hash-1", database.DeviceStatusActive)
	repo := repository.NewDeviceRepository(db)

	require.NoError(t, repo.UpdateLastSeen(ctx, map[uuid.UUID]time.Time{d.ID: t0.Add(time.Minute)}))
	require.NoError(t, repo.UpdateLastSeen(ctx, map[uuid.UUID]time.Time{d.ID: t0}))

	var stored database.Device
	require.NoError(t, db.Where("id = ?", d.ID).Take(&stored).Error)
	require.NotNil(t, stored.LastSeenAt)
	assert.True(t, stored.LastSeenAt.Equal(t0.Add(time.Minute)), "a late batch does not rewind last_seen_at")
	assert.NotNil(t, stored.APIKeyLastUsedAt)
}

func TestDeletingAVehicleKeepsItsDevicesUninstalled(t *testing.T) {
	reset(t)
	v := seedVehicle(t, "Camión 01", "KLM123")
	d := seedDevice(t, &v.ID, "DEV-0001-AA11", "hash-1", database.DeviceStatusActive)

	require.NoError(t, db.Delete(&database.Vehicle{}, "id = ?", v.ID).Error)

	var stored database.Device
	require.NoError(t, db.Where("id = ?", d.ID).Take(&stored).Error)
	assert.Nil(t, stored.VehicleID, "ON DELETE SET NULL leaves the device in storage")
}
