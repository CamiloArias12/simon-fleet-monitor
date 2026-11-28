// Use cases the handlers depend on, implemented by pkg/service.

package handler

import (
	"context"

	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/security"

	"github.com/google/uuid"
)

type AuthService interface {
	Login(ctx context.Context, email, password string) (dto.LoginResponse, error)
	Me(ctx context.Context, userID uuid.UUID) (dto.UserResponse, error)
}

type TelemetryService interface {
	Ingest(ctx context.Context, device dto.DeviceIdentity, req dto.TelemetryRequest) (dto.TelemetryResponse, error)
}

type Pinger interface {
	Ping() error
}

type VehicleService interface {
	List(ctx context.Context, role security.Role) ([]dto.VehicleResponse, error)
	Get(ctx context.Context, role security.Role, id uuid.UUID) (dto.VehicleResponse, error)
	History(ctx context.Context, id uuid.UUID, q dto.HistoryQuery) (dto.HistoryResponse, error)
}

type AlertService interface {
	List(ctx context.Context, status string, limit int) ([]dto.AlertResponse, error)
	Acknowledge(ctx context.Context, alertID, userID uuid.UUID) (dto.AlertResponse, error)
}

type PushTokenService interface {
	Register(ctx context.Context, userID uuid.UUID, req dto.RegisterPushTokenRequest) error
	Unregister(ctx context.Context, userID uuid.UUID, token string) error
}
