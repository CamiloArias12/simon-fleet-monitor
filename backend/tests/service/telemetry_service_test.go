// Tests for telemetry intake: validation, one queue message per batch with the device and its vehicle,
// devices looked up by key hash.

package service

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/queue"
	"simon-fleet-api/pkg/security"
	"simon-fleet-api/pkg/service"
	"simon-fleet-api/tests/mocks"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var device = dto.DeviceIdentity{ID: uuid.Must(uuid.NewV7()), VehicleID: uuid.Must(uuid.NewV7()), TankCapacityLiters: 60}

func newTelemetry(pub service.MessagePublisher) *service.TelemetryService {
	return service.NewTelemetryService(pub).WithClock(func() time.Time { return now })
}

func TestIngestPublishesOnlyValidReadings(t *testing.T) {
	pub := &mocks.MessagePublisher{}
	var published []byte
	pub.On("Publish", mock.Anything, queue.Telemetry, mock.Anything).
		Run(func(args mock.Arguments) { published = args.Get(2).([]byte) }).
		Return(nil)

	noFix := reading(now, 25)
	noFix.GPS = gps(0, 0, 0)
	res, err := newTelemetry(pub).Ingest(ctx, device, dto.TelemetryRequest{Readings: []dto.ReadingInput{
		reading(now, 30),
		noFix,
		reading(now.Add(time.Second), 29.9),
	}})

	require.NoError(t, err)
	assert.Equal(t, 2, res.Accepted)
	require.Len(t, res.Rejected, 1)
	assert.Equal(t, 1, res.Rejected[0].Index)

	var msg dto.TelemetryMessage
	require.NoError(t, json.Unmarshal(published, &msg))
	assert.Equal(t, device.ID, msg.DeviceID, "device comes from its key")
	assert.Equal(t, device.VehicleID, msg.VehicleID, "and its vehicle with it")
	assert.True(t, msg.ReceivedAt.Equal(now))
	assert.Len(t, msg.Readings, 2)
	pub.AssertNumberOfCalls(t, "Publish", 1)
}

func TestIngestNothingValidDoesNotPublish(t *testing.T) {
	pub := &mocks.MessagePublisher{}

	res, err := newTelemetry(pub).Ingest(ctx, device, dto.TelemetryRequest{Readings: []dto.ReadingInput{
		{RecordedAt: now.Add(time.Hour)},
	}})

	assert.ErrorIs(t, err, service.ErrNoValidReadings)
	assert.Len(t, res.Rejected, 1)
	pub.AssertNotCalled(t, "Publish", mock.Anything, mock.Anything, mock.Anything)
}

func TestIngestQueueDown(t *testing.T) {
	pub := &mocks.MessagePublisher{}
	pub.On("Publish", mock.Anything, mock.Anything, mock.Anything).Return(queue.ErrRejected)

	_, err := newTelemetry(pub).Ingest(ctx, device, dto.TelemetryRequest{Readings: []dto.ReadingInput{
		reading(now, 10),
	}})

	assert.ErrorIs(t, err, service.ErrQueueUnavailable)
}

func TestDeviceAuthResolvesDeviceByHash(t *testing.T) {
	plain, hash, err := security.GenerateDeviceKey()
	require.NoError(t, err)
	store := &mocks.DeviceKeyStore{}
	store.On("FindByAPIKeyHash", ctx, hash).Return(device, nil)

	got, err := service.NewDeviceAuthService(store).Authenticate(ctx, plain)

	require.NoError(t, err)
	assert.Equal(t, device, got)
	store.AssertExpectations(t)
}

func TestDeviceAuthRejects(t *testing.T) {
	store := &mocks.DeviceKeyStore{}
	store.On("FindByAPIKeyHash", ctx, mock.Anything).Return(dto.DeviceIdentity{}, database.ErrNotFound)
	svc := service.NewDeviceAuthService(store)

	for name, key := range map[string]string{
		"empty":     "",
		"no prefix": "abc123",
		"unknown":   "dk_" + "00",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := svc.Authenticate(ctx, key)
			assert.ErrorIs(t, err, service.ErrInvalidDeviceKey)
		})
	}
}

func TestDeviceAuthStorageErrorIsNotHidden(t *testing.T) {
	dbErr := errors.New("connection refused")
	store := &mocks.DeviceKeyStore{}
	store.On("FindByAPIKeyHash", ctx, mock.Anything).Return(dto.DeviceIdentity{}, dbErr)

	_, err := service.NewDeviceAuthService(store).Authenticate(ctx, "dk_abc")

	assert.ErrorIs(t, err, dbErr)
}
