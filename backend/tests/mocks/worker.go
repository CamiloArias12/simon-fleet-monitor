package mocks

import (
	"context"
	"time"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

// TelemetryStore mocks service.TelemetryStore.
type TelemetryStore struct{ mock.Mock }

func (m *TelemetryStore) SaveBatch(ctx context.Context, msgs []dto.TelemetryMessage) (int, error) {
	args := m.Called(ctx, msgs)
	return args.Int(0), args.Error(1)
}

// FuelWindowStore mocks service.FuelWindowStore.
type FuelWindowStore struct{ mock.Mock }

func (m *FuelWindowStore) Append(ctx context.Context, id uuid.UUID, samples []dto.FuelSample) error {
	return m.Called(ctx, id, samples).Error(0)
}

func (m *FuelWindowStore) Window(ctx context.Context, id uuid.UUID, since time.Time) ([]dto.FuelSample, error) {
	args := m.Called(ctx, id, since)
	s, _ := args.Get(0).([]dto.FuelSample)
	return s, args.Error(1)
}

// VehicleStateStore mocks service.VehicleStateStore.
type VehicleStateStore struct{ mock.Mock }

// Merge returns the configured state, or calls the configured function
// func(dto.VehicleState) dto.VehicleState to derive it from the update.
func (m *VehicleStateStore) Merge(ctx context.Context, update dto.VehicleState) (dto.VehicleState, error) {
	args := m.Called(ctx, update)
	if fn, ok := args.Get(0).(func(dto.VehicleState) dto.VehicleState); ok {
		return fn(update), args.Error(1)
	}
	s, _ := args.Get(0).(dto.VehicleState)
	return s, args.Error(1)
}

// AlertStore mocks service.AlertStore.
type AlertStore struct{ mock.Mock }

func (m *AlertStore) FindActive(ctx context.Context, id uuid.UUID, t database.AlertType) (*database.Alert, error) {
	args := m.Called(ctx, id, t)
	a, _ := args.Get(0).(*database.Alert)
	return a, args.Error(1)
}

func (m *AlertStore) Create(ctx context.Context, a *database.Alert) error {
	return m.Called(ctx, a).Error(0)
}

func (m *AlertStore) Save(ctx context.Context, a *database.Alert) error {
	return m.Called(ctx, a).Error(0)
}

// EventPublisher mocks service.EventPublisher.
type EventPublisher struct{ mock.Mock }

func (m *EventPublisher) PublishEvent(ctx context.Context, e dto.Event) error {
	return m.Called(ctx, e).Error(0)
}

// LastSeenRecorder mocks service.LastSeenRecorder.
type LastSeenRecorder struct{ mock.Mock }

func (m *LastSeenRecorder) Touch(id uuid.UUID, at time.Time) { m.Called(id, at) }

// LastSeenStore mocks service.LastSeenStore.
type LastSeenStore struct{ mock.Mock }

func (m *LastSeenStore) UpdateLastSeen(ctx context.Context, seen map[uuid.UUID]time.Time) error {
	return m.Called(ctx, seen).Error(0)
}
