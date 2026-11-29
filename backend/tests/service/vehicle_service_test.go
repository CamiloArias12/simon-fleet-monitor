// Tests for the vehicle service.

package service

import (
	"errors"
	"testing"
	"time"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/security"
	"simon-fleet-api/pkg/service"
	"simon-fleet-api/tests/mocks"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var (
	truck = database.Vehicle{ID: uuid.Must(uuid.NewV7()), Name: "Camión 01", Plate: "KLM123", TankCapacityLiters: 60,
		Devices: []database.Device{deviceRow("DEV-4821-XC54"), deviceRow("DEV-5502-QA10")}}
	idle = database.Vehicle{ID: uuid.Must(uuid.NewV7()), Name: "Camión 02", Plate: "NOP456", TankCapacityLiters: 80,
		Devices: []database.Device{deviceRow("DEV-7310-BQ19")}}
)

func deviceRow(serial string) database.Device {
	return database.Device{ID: uuid.Must(uuid.NewV7()), Serial: serial, Status: database.DeviceStatusActive}
}

func liveState() dto.VehicleState {
	autonomy := 40.0
	return dto.VehicleState{
		VehicleID:    truck.ID,
		Fuel:         &dto.FuelState{Liters: 8, RecordedAt: t0},
		FuelEstimate: &dto.FuelEstimate{Confident: true, AutonomyMinutes: &autonomy},
		LastSeenAt:   t0,
	}
}

func newVehicleService() (*service.VehicleService, *mocks.VehicleCatalog, *mocks.VehicleStateReader, *mocks.TelemetryHistory) {
	catalog, states, history := &mocks.VehicleCatalog{}, &mocks.VehicleStateReader{}, &mocks.TelemetryHistory{}
	return service.NewVehicleService(catalog, states, history), catalog, states, history
}

func TestListVehiclesAdminSeesEverything(t *testing.T) {
	svc, catalog, states, history := newVehicleService()
	catalog.On("List", ctx).Return([]database.Vehicle{truck, idle}, nil)
	states.On("GetMany", ctx, []uuid.UUID{truck.ID, idle.ID}).Return(map[uuid.UUID]dto.VehicleState{truck.ID: liveState()}, nil)
	history.On("LatestStates", ctx, []uuid.UUID{idle.ID}).Return(map[uuid.UUID]dto.VehicleState{}, nil)

	res, err := svc.List(ctx, security.RoleAdmin)

	require.NoError(t, err)
	require.Len(t, res, 2)
	require.Len(t, res[0].Devices, 2, "a vehicle can have several devices")
	assert.Equal(t, "DEV-4821-XC54", res[0].Devices[0].Serial)
	assert.Equal(t, "active", res[0].Devices[0].Status)
	require.NotNil(t, res[0].State)
	assert.NotNil(t, res[0].State.FuelEstimate)
	assert.Nil(t, res[1].State, "a vehicle that never reported has no state")
}

func storedState(id uuid.UUID) dto.VehicleState {
	return dto.VehicleState{VehicleID: id, Fuel: &dto.FuelState{Liters: 30, RecordedAt: t0}, LastSeenAt: t0}
}

func TestListVehiclesFallsBackToPostgresWhenRedisLostAVehicle(t *testing.T) {
	svc, catalog, states, history := newVehicleService()
	catalog.On("List", ctx).Return([]database.Vehicle{truck, idle}, nil)
	states.On("GetMany", ctx, mock.Anything).Return(map[uuid.UUID]dto.VehicleState{truck.ID: liveState()}, nil)
	history.On("LatestStates", ctx, []uuid.UUID{idle.ID}).Return(map[uuid.UUID]dto.VehicleState{idle.ID: storedState(idle.ID)}, nil)

	res, err := svc.List(ctx, security.RoleAdmin)

	require.NoError(t, err)
	assert.Equal(t, 8.0, res[0].State.Fuel.Liters, "live state from Redis is kept")
	require.NotNil(t, res[1].State)
	assert.Equal(t, 30.0, res[1].State.Fuel.Liters, "last reading from PostgreSQL fills the gap")
}

func TestListVehiclesFallsBackToPostgresWhenRedisIsDown(t *testing.T) {
	svc, catalog, states, history := newVehicleService()
	catalog.On("List", ctx).Return([]database.Vehicle{truck}, nil)
	states.On("GetMany", ctx, mock.Anything).Return(nil, errors.New("redis down"))
	history.On("LatestStates", ctx, []uuid.UUID{truck.ID}).Return(map[uuid.UUID]dto.VehicleState{truck.ID: storedState(truck.ID)}, nil)

	res, err := svc.List(ctx, security.RoleAdmin)

	require.NoError(t, err)
	require.NotNil(t, res[0].State)
	assert.Equal(t, 30.0, res[0].State.Fuel.Liters)
}

func TestListVehiclesFailsWhenRedisAndPostgresFail(t *testing.T) {
	svc, catalog, states, history := newVehicleService()
	catalog.On("List", ctx).Return([]database.Vehicle{truck}, nil)
	states.On("GetMany", ctx, mock.Anything).Return(nil, errors.New("redis down"))
	history.On("LatestStates", ctx, mock.Anything).Return(nil, errors.New("postgres down"))

	_, err := svc.List(ctx, security.RoleAdmin)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "redis down")
	assert.Contains(t, err.Error(), "postgres down")
}

func TestListVehiclesViewerGetsMaskedData(t *testing.T) {
	svc, catalog, states, _ := newVehicleService()
	state := liveState()
	catalog.On("List", ctx).Return([]database.Vehicle{truck}, nil)
	states.On("GetMany", ctx, mock.Anything).Return(map[uuid.UUID]dto.VehicleState{truck.ID: state}, nil)

	res, err := svc.List(ctx, security.RoleViewer)

	require.NoError(t, err)
	require.Len(t, res[0].Devices, 2)
	assert.Equal(t, "DEV-****-XC54", res[0].Devices[0].Serial, "serials masked on the server")
	assert.Equal(t, "DEV-****-QA10", res[0].Devices[1].Serial)
	require.NotNil(t, res[0].State)
	assert.Nil(t, res[0].State.FuelEstimate, "fuel estimate is admin-only")
	assert.Equal(t, 8.0, res[0].State.Fuel.Liters, "sensor data is still visible")
}

func TestGetVehicleNotFound(t *testing.T) {
	svc, catalog, _, _ := newVehicleService()
	catalog.On("FindByID", ctx, truck.ID).Return(nil, database.ErrNotFound)

	_, err := svc.Get(ctx, security.RoleAdmin, truck.ID)

	assert.ErrorIs(t, err, service.ErrVehicleNotFound)
}

func TestHistoryAppliesDefaults(t *testing.T) {
	svc, catalog, _, history := newVehicleService()
	catalog.On("FindByID", ctx, truck.ID).Return(&truck, nil)
	history.On("History", ctx, truck.ID, mock.MatchedBy(func(q dto.HistoryQuery) bool {
		return len(q.Sensors) == 3 && q.Limit == 1000 && q.To.Sub(q.From) == time.Hour
	})).Return(dto.HistoryResponse{}, nil)

	_, err := svc.History(ctx, truck.ID, dto.HistoryQuery{})

	require.NoError(t, err)
	history.AssertExpectations(t)
}

func TestNormalizeHistoryQueryRejects(t *testing.T) {
	cases := map[string]dto.HistoryQuery{
		"unknown sensor": {Sensors: []string{"speed"}},
		"from after to":  {From: t0, To: t0.Add(-time.Minute)},
		"over 7 days":    {From: t0.Add(-8 * 24 * time.Hour), To: t0},
		"limit too high": {Limit: 10_000},
		"negative limit": {Limit: -1},
	}
	for name, q := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := service.NormalizeHistoryQuery(q, t0)
			assert.ErrorIs(t, err, service.ErrInvalidQuery)
		})
	}
}

func TestNormalizeHistoryQueryKeepsExplicitValues(t *testing.T) {
	q, err := service.NormalizeHistoryQuery(dto.HistoryQuery{
		Sensors: []string{"fuel"}, From: t0.Add(-6 * time.Hour), To: t0, Limit: 50,
	}, t0.Add(time.Hour))

	require.NoError(t, err)
	assert.Equal(t, []string{"fuel"}, q.Sensors)
	assert.Equal(t, t0.Add(-6*time.Hour), q.From)
	assert.Equal(t, 50, q.Limit)
}
