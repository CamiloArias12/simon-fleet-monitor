// Dependencies of the services, declared here with only the methods each one uses.

package service

import (
	"context"
	"time"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/security"

	"github.com/google/uuid"
)

type UserStore interface {
	FindByEmail(ctx context.Context, email string) (*database.User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*database.User, error)
}

type TokenIssuer interface {
	Issue(subject, email string, role security.Role) (string, security.Claims, error)
}

type DeviceKeyStore interface {
	FindByAPIKeyHash(ctx context.Context, hash string) (dto.DeviceIdentity, error)
}

type MessagePublisher interface {
	Publish(ctx context.Context, queueName string, body []byte) error
}

type TelemetryStore interface {
	SaveBatch(ctx context.Context, msgs []dto.TelemetryMessage) (inserted int, err error)
}

type FuelWindowStore interface {
	Append(ctx context.Context, vehicleID uuid.UUID, samples []dto.FuelSample) error
	Window(ctx context.Context, vehicleID uuid.UUID, since time.Time) ([]dto.FuelSample, error)
}

type VehicleStateStore interface {
	Merge(ctx context.Context, update dto.VehicleState) (dto.VehicleState, error)
}

type AlertStore interface {
	FindActive(ctx context.Context, vehicleID uuid.UUID, alertType database.AlertType) (*database.Alert, error)
	Create(ctx context.Context, alert *database.Alert) error
	Save(ctx context.Context, alert *database.Alert) error
}

type EventPublisher interface {
	PublishEvent(ctx context.Context, event dto.Event) error
}

type LastSeenRecorder interface {
	Touch(deviceID uuid.UUID, at time.Time)
}

type LastSeenStore interface {
	UpdateLastSeen(ctx context.Context, seen map[uuid.UUID]time.Time) error
}

type VehicleCatalog interface {
	List(ctx context.Context) ([]database.Vehicle, error)
	FindByID(ctx context.Context, id uuid.UUID) (*database.Vehicle, error)
}

type VehicleStateReader interface {
	GetMany(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]dto.VehicleState, error)
}

type TelemetryHistory interface {
	History(ctx context.Context, vehicleID uuid.UUID, q dto.HistoryQuery) (dto.HistoryResponse, error)
	LatestStates(ctx context.Context, vehicleIDs []uuid.UUID) (map[uuid.UUID]dto.VehicleState, error)
}

type AlertManager interface {
	List(ctx context.Context, statuses []database.AlertStatus, limit int) ([]database.Alert, error)
	FindByID(ctx context.Context, id uuid.UUID) (*database.Alert, error)
	Save(ctx context.Context, alert *database.Alert) error
}

type PushTokenStore interface {
	Upsert(ctx context.Context, userID uuid.UUID, token string, platform database.Platform) error
	Delete(ctx context.Context, userID uuid.UUID, token string) error
}

type AdminTokenStore interface {
	AdminTokens(ctx context.Context) ([]string, error)
	DeleteTokens(ctx context.Context, tokens []string) error
}

type PushSender interface {
	Send(ctx context.Context, tokens []string, n dto.PushNotification) (invalid []string, err error)
}
