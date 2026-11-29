//go:build integration

// VehicleRepository against PostgreSQL: vehicles come with their devices, both in a stable order.

package integration

import (
	"testing"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListLoadsDevicesOrderedBySerial(t *testing.T) {
	reset(t)
	van := seedVehicle(t, "Furgón 03", "QRS789")
	truck := seedVehicle(t, "Camión 01", "KLM123")
	seedDevice(t, &truck.ID, "DEV-0002-BB22", "hash-2", database.DeviceStatusActive)
	seedDevice(t, &truck.ID, "DEV-0001-AA11", "hash-1", database.DeviceStatusActive)

	vehicles, err := repository.NewVehicleRepository(db).List(ctx)

	require.NoError(t, err)
	require.Len(t, vehicles, 2)
	assert.Equal(t, "Camión 01", vehicles[0].Name, "ordered by name")
	require.Len(t, vehicles[0].Devices, 2)
	assert.Equal(t, "DEV-0001-AA11", vehicles[0].Devices[0].Serial)
	assert.Equal(t, "DEV-0002-BB22", vehicles[0].Devices[1].Serial)
	assert.Equal(t, van.ID, vehicles[1].ID)
	assert.Empty(t, vehicles[1].Devices)
}

func TestFindByIDLoadsDevicesOrNotFound(t *testing.T) {
	reset(t)
	v := seedVehicle(t, "Camión 01", "KLM123")
	seedDevice(t, &v.ID, "DEV-0001-AA11", "hash-1", database.DeviceStatusActive)
	repo := repository.NewVehicleRepository(db)

	found, err := repo.FindByID(ctx, v.ID)
	require.NoError(t, err)
	assert.Len(t, found.Devices, 1)

	_, err = repo.FindByID(ctx, uuid.Must(uuid.NewV7()))
	assert.ErrorIs(t, err, database.ErrNotFound)
}
