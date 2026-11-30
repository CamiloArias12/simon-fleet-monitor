package mocks

import (
	"context"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/security"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

// VehicleCatalog mocks service.VehicleCatalog.
type VehicleCatalog struct{ mock.Mock }

func (m *VehicleCatalog) List(ctx context.Context) ([]database.Vehicle, error) {
	args := m.Called(ctx)
	v, _ := args.Get(0).([]database.Vehicle)
	return v, args.Error(1)
}

func (m *VehicleCatalog) FindByID(ctx context.Context, id uuid.UUID) (*database.Vehicle, error) {
	args := m.Called(ctx, id)
	v, _ := args.Get(0).(*database.Vehicle)
	return v, args.Error(1)
}

// VehicleStateReader mocks service.VehicleStateReader.
type VehicleStateReader struct{ mock.Mock }

func (m *VehicleStateReader) GetMany(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]dto.VehicleState, error) {
	args := m.Called(ctx, ids)
	s, _ := args.Get(0).(map[uuid.UUID]dto.VehicleState)
	return s, args.Error(1)
}

// TelemetryHistory mocks service.TelemetryHistory.
type TelemetryHistory struct{ mock.Mock }

func (m *TelemetryHistory) History(ctx context.Context, id uuid.UUID, q dto.HistoryQuery) (dto.HistoryResponse, error) {
	args := m.Called(ctx, id, q)
	h, _ := args.Get(0).(dto.HistoryResponse)
	return h, args.Error(1)
}

func (m *TelemetryHistory) LatestStates(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]dto.VehicleState, error) {
	args := m.Called(ctx, ids)
	s, _ := args.Get(0).(map[uuid.UUID]dto.VehicleState)
	return s, args.Error(1)
}

// AlertManager mocks service.AlertManager.
type AlertManager struct{ mock.Mock }

func (m *AlertManager) List(ctx context.Context, statuses []database.AlertStatus, limit int) ([]database.Alert, error) {
	args := m.Called(ctx, statuses, limit)
	a, _ := args.Get(0).([]database.Alert)
	return a, args.Error(1)
}

func (m *AlertManager) FindByID(ctx context.Context, id uuid.UUID) (*database.Alert, error) {
	args := m.Called(ctx, id)
	a, _ := args.Get(0).(*database.Alert)
	return a, args.Error(1)
}

func (m *AlertManager) Save(ctx context.Context, a *database.Alert) error {
	return m.Called(ctx, a).Error(0)
}

// VehicleService mocks handler.VehicleService.
type VehicleService struct{ mock.Mock }

func (m *VehicleService) List(ctx context.Context, role security.Role) ([]dto.VehicleResponse, error) {
	args := m.Called(ctx, role)
	v, _ := args.Get(0).([]dto.VehicleResponse)
	return v, args.Error(1)
}

func (m *VehicleService) Get(ctx context.Context, role security.Role, id uuid.UUID) (dto.VehicleResponse, error) {
	args := m.Called(ctx, role, id)
	v, _ := args.Get(0).(dto.VehicleResponse)
	return v, args.Error(1)
}

func (m *VehicleService) History(ctx context.Context, id uuid.UUID, q dto.HistoryQuery) (dto.HistoryResponse, error) {
	args := m.Called(ctx, id, q)
	h, _ := args.Get(0).(dto.HistoryResponse)
	return h, args.Error(1)
}

// AlertService mocks handler.AlertService.
type AlertService struct{ mock.Mock }

func (m *AlertService) List(ctx context.Context, status string, limit int) ([]dto.AlertResponse, error) {
	args := m.Called(ctx, status, limit)
	a, _ := args.Get(0).([]dto.AlertResponse)
	return a, args.Error(1)
}

func (m *AlertService) Acknowledge(ctx context.Context, alertID, userID uuid.UUID) (dto.AlertResponse, error) {
	args := m.Called(ctx, alertID, userID)
	a, _ := args.Get(0).(dto.AlertResponse)
	return a, args.Error(1)
}

// Pinger mocks handler.Pinger.
type Pinger struct{ mock.Mock }

func (m *Pinger) Ping() error {
	return m.Called().Error(0)
}
