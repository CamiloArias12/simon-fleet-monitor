//go:build integration

// TelemetryRepository against PostgreSQL: one row per reading, resent batches skipped by the unique key, and
// history and the latest state read per vehicle through its devices.

package integration

import (
	"testing"
	"time"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSaveBatchStoresRowsAndSkipsResentReadings(t *testing.T) {
	reset(t)
	v := seedVehicle(t, "Camión 01", "KLM123")
	d := seedDevice(t, &v.ID, "DEV-0001-AA11", "hash-1", database.DeviceStatusActive)
	repo := repository.NewTelemetryRepository(db)
	batch := []dto.TelemetryMessage{message(d, reading(t0, 30), reading(t0.Add(2*time.Second), 29.9), reading(t0.Add(4*time.Second), 29.8))}

	inserted, err := repo.SaveBatch(ctx, batch)
	require.NoError(t, err)
	assert.Equal(t, 3, inserted)

	inserted, err = repo.SaveBatch(ctx, batch)
	require.NoError(t, err)
	assert.Equal(t, 0, inserted, "a redelivered batch inserts nothing")
	assert.EqualValues(t, 3, count(t, "telemetry"))
}

func TestSaveBatchRejectsAReadingWithoutEverySensor(t *testing.T) {
	reset(t)
	v := seedVehicle(t, "Camión 01", "KLM123")
	d := seedDevice(t, &v.ID, "DEV-0001-AA11", "hash-1", database.DeviceStatusActive)
	incomplete := reading(t0, 30)
	incomplete.Temperature = nil

	_, err := repository.NewTelemetryRepository(db).SaveBatch(ctx, []dto.TelemetryMessage{message(d, reading(t0.Add(-time.Second), 31), incomplete)})

	require.Error(t, err)
	assert.EqualValues(t, 0, count(t, "telemetry"), "the whole batch is rejected")
}

func TestDatabaseRejectsOutOfRangeValues(t *testing.T) {
	reset(t)
	v := seedVehicle(t, "Camión 01", "KLM123")
	d := seedDevice(t, &v.ID, "DEV-0001-AA11", "hash-1", database.DeviceStatusActive)
	bad := reading(t0, 30)
	bad.GPS.Latitude = 95

	_, err := repository.NewTelemetryRepository(db).SaveBatch(ctx, []dto.TelemetryMessage{message(d, bad)})

	require.Error(t, err, "the CHECK constraint guards the column even if validation is skipped")
}

func TestHistoryReadsEveryDeviceOfTheVehicleInTimeOrder(t *testing.T) {
	reset(t)
	truck := seedVehicle(t, "Camión 01", "KLM123")
	van := seedVehicle(t, "Furgón 03", "QRS789")
	gps := seedDevice(t, &truck.ID, "DEV-0001-AA11", "hash-1", database.DeviceStatusActive)
	fuel := seedDevice(t, &truck.ID, "DEV-0002-BB22", "hash-2", database.DeviceStatusActive)
	other := seedDevice(t, &van.ID, "DEV-0003-CC33", "hash-3", database.DeviceStatusActive)
	repo := repository.NewTelemetryRepository(db)
	_, err := repo.SaveBatch(ctx, []dto.TelemetryMessage{
		message(fuel, reading(t0.Add(2*time.Second), 29)),
		message(gps, reading(t0, 30), reading(t0.Add(4*time.Second), 28)),
		message(other, reading(t0.Add(time.Second), 10)),
	})
	require.NoError(t, err)

	q := dto.HistoryQuery{Sensors: []string{"gps", "fuel", "temperature"}, From: t0.Add(-time.Minute), To: t0.Add(time.Minute), Limit: 100}
	res, err := repo.History(ctx, truck.ID, q)

	require.NoError(t, err)
	require.Len(t, res.Fuel, 3, "readings of both devices of the truck, none of the van")
	assert.Equal(t, []float64{30, 29, 28}, []float64{res.Fuel[0].Liters, res.Fuel[1].Liters, res.Fuel[2].Liters})
	assert.Len(t, res.GPS, 3)
	assert.Len(t, res.Temperature, 3)
}

func TestHistoryLimitKeepsTheNewestPoints(t *testing.T) {
	reset(t)
	v := seedVehicle(t, "Camión 01", "KLM123")
	d := seedDevice(t, &v.ID, "DEV-0001-AA11", "hash-1", database.DeviceStatusActive)
	repo := repository.NewTelemetryRepository(db)
	_, err := repo.SaveBatch(ctx, []dto.TelemetryMessage{message(d, reading(t0, 30), reading(t0.Add(time.Second), 29), reading(t0.Add(2*time.Second), 28))})
	require.NoError(t, err)

	res, err := repo.History(ctx, v.ID, dto.HistoryQuery{Sensors: []string{"fuel"}, From: t0.Add(-time.Minute), To: t0.Add(time.Minute), Limit: 2})

	require.NoError(t, err)
	require.Len(t, res.Fuel, 2)
	assert.Equal(t, 29.0, res.Fuel[0].Liters, "the two newest, returned oldest first")
	assert.Equal(t, 28.0, res.Fuel[1].Liters)
	assert.Nil(t, res.GPS, "sensors not asked for are left out")
}

func TestFuelHistorySince(t *testing.T) {
	reset(t)
	v := seedVehicle(t, "Camión 01", "KLM123")
	d := seedDevice(t, &v.ID, "DEV-0001-AA11", "hash-1", database.DeviceStatusActive)
	repo := repository.NewTelemetryRepository(db)
	_, err := repo.SaveBatch(ctx, []dto.TelemetryMessage{message(d, reading(t0, 30), reading(t0.Add(10*time.Minute), 25), reading(t0.Add(20*time.Minute), 20))})
	require.NoError(t, err)

	samples, err := repo.FuelHistory(ctx, v.ID, t0.Add(10*time.Minute))

	require.NoError(t, err)
	require.Len(t, samples, 2)
	assert.Equal(t, 25.0, samples[0].Liters)
	assert.True(t, samples[1].At.Equal(t0.Add(20*time.Minute)))
}

func TestLatestStatesTakesTheNewestReadingAcrossTheVehicleDevices(t *testing.T) {
	reset(t)
	truck := seedVehicle(t, "Camión 01", "KLM123")
	van := seedVehicle(t, "Furgón 03", "QRS789")
	idle := seedVehicle(t, "Moto 07", "XYZ12A")
	gps := seedDevice(t, &truck.ID, "DEV-0001-AA11", "hash-1", database.DeviceStatusActive)
	fuel := seedDevice(t, &truck.ID, "DEV-0002-BB22", "hash-2", database.DeviceStatusActive)
	other := seedDevice(t, &van.ID, "DEV-0003-CC33", "hash-3", database.DeviceStatusActive)
	repo := repository.NewTelemetryRepository(db)
	_, err := repo.SaveBatch(ctx, []dto.TelemetryMessage{
		message(gps, reading(t0, 30), reading(t0.Add(4*time.Second), 28)),
		message(fuel, reading(t0.Add(2*time.Second), 29)),
		message(other, reading(t0.Add(time.Second), 10)),
	})
	require.NoError(t, err)

	states, err := repo.LatestStates(ctx, []uuid.UUID{truck.ID, idle.ID})

	require.NoError(t, err)
	require.Len(t, states, 1, "the van was not asked for and the idle vehicle never reported")
	st := states[truck.ID]
	assert.Equal(t, 28.0, st.Fuel.Liters, "newest reading of either device")
	assert.True(t, st.LastSeenAt.Equal(t0.Add(4*time.Second)))
	require.NotNil(t, st.GPS)
	assert.Equal(t, 4.65, st.GPS.Latitude)
	require.NotNil(t, st.Temperature)
	assert.Nil(t, st.FuelEstimate, "the estimate is computed by the worker, not stored")
}
