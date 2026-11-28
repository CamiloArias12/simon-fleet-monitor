// Tests for the worker's batch processing; some batches are out of order on purpose.

package service

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/queue"
	"simon-fleet-api/pkg/service"
	"simon-fleet-api/tests/mocks"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type processorMocks struct {
	readings *mocks.TelemetryStore
	fuel     *mocks.FuelWindowStore
	states   *mocks.VehicleStateStore
	alerts   *mocks.AlertStore
	events   *mocks.EventPublisher
	notify   *mocks.MessagePublisher
	lastSeen *mocks.LastSeenRecorder
}

func newProcessor() (*service.TelemetryProcessor, processorMocks) {
	m := processorMocks{
		&mocks.TelemetryStore{}, &mocks.FuelWindowStore{}, &mocks.VehicleStateStore{},
		&mocks.AlertStore{}, &mocks.EventPublisher{}, &mocks.MessagePublisher{}, &mocks.LastSeenRecorder{},
	}
	p := service.NewTelemetryProcessor(m.readings, m.fuel, m.states, m.alerts, m.events, m.notify, m.lastSeen).
		WithClock(func() time.Time { return t0.Add(time.Hour) })
	return p, m
}

func (m processorMocks) stateEcho() {
	m.states.On("Merge", mock.Anything, mock.Anything).Return(
		func(u dto.VehicleState) dto.VehicleState { return u }, nil)
}

func eventOfType(t string) any {
	return mock.MatchedBy(func(e dto.Event) bool { return e.Type == t })
}

var (
	vehicleID = uuid.Must(uuid.NewV7())
	deviceID  = uuid.Must(uuid.NewV7())
)

func gpsOnlyBatch() []dto.TelemetryMessage {
	return []dto.TelemetryMessage{{DeviceID: deviceID, VehicleID: vehicleID, ReceivedAt: t0, Readings: []dto.ReadingInput{
		{RecordedAt: t0.Add(2 * time.Second), GPS: gps(4.66, -74.05, 40)},
		{RecordedAt: t0, GPS: gps(4.65, -74.06, 38)},
	}}}
}

func TestProcessPersistsThenPublishesLatestState(t *testing.T) {
	p, m := newProcessor()
	m.readings.On("SaveBatch", mock.Anything, mock.Anything).Return(2, nil)
	m.stateEcho()
	m.lastSeen.On("Touch", deviceID, t0.Add(2*time.Second)).Return()
	m.events.On("PublishEvent", mock.Anything, eventOfType(dto.EventVehicleUpdated)).Return(nil)

	require.NoError(t, p.ProcessBatch(ctx, gpsOnlyBatch()))

	m.states.AssertCalled(t, "Merge", mock.Anything, mock.MatchedBy(func(u dto.VehicleState) bool {
		return u.GPS != nil && u.GPS.Latitude == 4.66
	}))
	m.lastSeen.AssertExpectations(t)
	m.events.AssertExpectations(t)
	m.fuel.AssertNotCalled(t, "Append", mock.Anything, mock.Anything, mock.Anything)
}

func TestProcessStopsWhenPersistenceFails(t *testing.T) {
	p, m := newProcessor()
	m.readings.On("SaveBatch", mock.Anything, mock.Anything).Return(0, errors.New("db down"))

	err := p.ProcessBatch(ctx, gpsOnlyBatch())

	assert.Error(t, err, "the batch must be requeued")
	m.states.AssertNotCalled(t, "Merge", mock.Anything, mock.Anything)
	m.events.AssertNotCalled(t, "PublishEvent", mock.Anything, mock.Anything)
}

func fuelBatch() []dto.TelemetryMessage {
	return []dto.TelemetryMessage{{DeviceID: deviceID, VehicleID: vehicleID, ReceivedAt: t0, Readings: []dto.ReadingInput{
		{RecordedAt: t0.Add(30 * time.Minute), Fuel: &dto.FuelInput{Liters: 8}},
	}}}
}

func TestProcessOpensAlertWhenAutonomyIsLow(t *testing.T) {
	p, m := newProcessor()
	m.readings.On("SaveBatch", mock.Anything, mock.Anything).Return(1, nil)
	m.fuel.On("Append", mock.Anything, vehicleID, mock.Anything).Return(nil)
	m.fuel.On("Window", mock.Anything, vehicleID, mock.Anything).Return(series(30, 14, 12, 0), nil)
	m.alerts.On("FindActive", mock.Anything, vehicleID, database.AlertTypeLowFuel).Return(nil, nil)
	m.alerts.On("Create", mock.Anything, mock.MatchedBy(func(a *database.Alert) bool {
		return a.Severity == database.AlertSeverityWarning && a.Status == database.AlertStatusOpen &&
			a.AutonomyMinutes > 39 && a.AutonomyMinutes < 41
	})).Return(nil)
	m.events.On("PublishEvent", mock.Anything, eventOfType(dto.EventAlertCreated)).Return(nil)
	m.notify.On("Publish", mock.Anything, queue.Notifications, mock.Anything).Return(nil)
	m.stateEcho()
	m.lastSeen.On("Touch", mock.Anything, mock.Anything).Return()
	m.events.On("PublishEvent", mock.Anything, eventOfType(dto.EventVehicleUpdated)).Return(nil)

	require.NoError(t, p.ProcessBatch(ctx, fuelBatch()))

	m.alerts.AssertExpectations(t)
	m.notify.AssertExpectations(t)
	m.states.AssertCalled(t, "Merge", mock.Anything, mock.MatchedBy(func(u dto.VehicleState) bool {
		return u.FuelEstimate != nil && u.FuelEstimate.Confident
	}))
}

func TestProcessResolvesAlertAfterRefuelWithoutNotifying(t *testing.T) {
	p, m := newProcessor()
	active := &database.Alert{ID: uuid.Must(uuid.NewV7()), VehicleID: vehicleID, Severity: database.AlertSeverityCritical,
		Status: database.AlertStatusOpen, CreatedAt: t0}
	refuel := append(series(10, 6, 12, 0), dto.FuelSample{At: t0.Add(20 * time.Minute), Liters: 55})

	m.readings.On("SaveBatch", mock.Anything, mock.Anything).Return(1, nil)
	m.fuel.On("Append", mock.Anything, vehicleID, mock.Anything).Return(nil)
	m.fuel.On("Window", mock.Anything, vehicleID, mock.Anything).Return(refuel, nil)
	m.alerts.On("FindActive", mock.Anything, vehicleID, database.AlertTypeLowFuel).Return(active, nil)
	m.alerts.On("Save", mock.Anything, mock.MatchedBy(func(a *database.Alert) bool {
		return a.Status == database.AlertStatusResolved && a.ResolvedAt != nil
	})).Return(nil)
	m.events.On("PublishEvent", mock.Anything, eventOfType(dto.EventAlertUpdated)).Return(nil)
	m.stateEcho()
	m.lastSeen.On("Touch", mock.Anything, mock.Anything).Return()
	m.events.On("PublishEvent", mock.Anything, eventOfType(dto.EventVehicleUpdated)).Return(nil)

	require.NoError(t, p.ProcessBatch(ctx, fuelBatch()))

	m.alerts.AssertExpectations(t)
	m.notify.AssertNotCalled(t, "Publish", mock.Anything, mock.Anything, mock.Anything)
}

func TestProcessReprocessedBatchDoesNotDuplicateAlert(t *testing.T) {
	p, m := newProcessor()
	m.readings.On("SaveBatch", mock.Anything, mock.Anything).Return(0, nil)
	m.fuel.On("Append", mock.Anything, vehicleID, mock.Anything).Return(nil)
	m.fuel.On("Window", mock.Anything, vehicleID, mock.Anything).Return(series(30, 14, 12, 0), nil)
	m.alerts.On("FindActive", mock.Anything, vehicleID, database.AlertTypeLowFuel).Return(nil, nil)
	m.alerts.On("Create", mock.Anything, mock.Anything).Return(database.ErrAlreadyExists)
	m.stateEcho()
	m.lastSeen.On("Touch", mock.Anything, mock.Anything).Return()
	m.events.On("PublishEvent", mock.Anything, eventOfType(dto.EventVehicleUpdated)).Return(nil)

	require.NoError(t, p.ProcessBatch(ctx, fuelBatch()))

	m.events.AssertNotCalled(t, "PublishEvent", mock.Anything, eventOfType(dto.EventAlertCreated))
	m.notify.AssertNotCalled(t, "Publish", mock.Anything, mock.Anything, mock.Anything)
}

func TestProcessEmptyBatch(t *testing.T) {
	p, m := newProcessor()

	require.NoError(t, p.ProcessBatch(ctx, nil))

	m.readings.AssertNotCalled(t, "SaveBatch", mock.Anything, mock.Anything)
}

func manyVehiclesBatch(n int) []dto.TelemetryMessage {
	msgs := make([]dto.TelemetryMessage, n)
	for i := range msgs {
		msgs[i] = dto.TelemetryMessage{DeviceID: uuid.Must(uuid.NewV7()), VehicleID: uuid.Must(uuid.NewV7()), ReceivedAt: t0, Readings: []dto.ReadingInput{
			{RecordedAt: t0, GPS: gps(4.65, -74.06, 30)},
		}}
	}
	return msgs
}

func TestProcessHandlesVehiclesInParallelWithinTheLimit(t *testing.T) {
	p, m := newProcessor()
	m.readings.On("SaveBatch", mock.Anything, mock.Anything).Return(20, nil)
	var inFlight, peak atomic.Int32
	m.states.On("Merge", mock.Anything, mock.Anything).Run(func(mock.Arguments) {
		now := inFlight.Add(1)
		for old := peak.Load(); now > old && !peak.CompareAndSwap(old, now); old = peak.Load() {
		}
		time.Sleep(20 * time.Millisecond)
		inFlight.Add(-1)
	}).Return(func(u dto.VehicleState) dto.VehicleState { return u }, nil)
	m.lastSeen.On("Touch", mock.Anything, mock.Anything).Return()
	m.events.On("PublishEvent", mock.Anything, eventOfType(dto.EventVehicleUpdated)).Return(nil)

	require.NoError(t, p.ProcessBatch(ctx, manyVehiclesBatch(20)))

	m.states.AssertNumberOfCalls(t, "Merge", 20)
	m.events.AssertNumberOfCalls(t, "PublishEvent", 20)
	assert.Greater(t, peak.Load(), int32(1), "vehicles should be processed at the same time")
	assert.LessOrEqual(t, peak.Load(), int32(service.MaxVehiclesInParallel), "never more than the limit at once")
}

func TestProcessOneFailingVehicleRequeuesTheBatch(t *testing.T) {
	p, m := newProcessor()
	batch := manyVehiclesBatch(5)
	failing := batch[2].VehicleID
	m.readings.On("SaveBatch", mock.Anything, mock.Anything).Return(5, nil)
	m.states.On("Merge", mock.Anything, mock.MatchedBy(func(u dto.VehicleState) bool { return u.VehicleID == failing })).
		Return(dto.VehicleState{}, errors.New("redis down"))
	m.stateEcho()
	m.lastSeen.On("Touch", mock.Anything, mock.Anything).Return()
	m.events.On("PublishEvent", mock.Anything, mock.Anything).Return(nil)

	err := p.ProcessBatch(ctx, batch)

	require.Error(t, err, "the whole batch must be requeued")
	assert.Contains(t, err.Error(), failing.String())
}
