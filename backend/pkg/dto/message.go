// API <-> worker contract over RabbitMQ: a breaking change requires deploying both together.

package dto

import (
	"time"

	"github.com/google/uuid"
)

type TelemetryMessage struct {
	DeviceID   uuid.UUID      `json:"deviceId"`
	VehicleID  uuid.UUID      `json:"vehicleId"`
	ReceivedAt time.Time      `json:"receivedAt"`
	Readings   []ReadingInput `json:"readings"`
}

type NotificationMessage struct {
	AlertID         uuid.UUID `json:"alertId"`
	VehicleID       uuid.UUID `json:"vehicleId"`
	Severity        string    `json:"severity"`
	AutonomyMinutes float64   `json:"autonomyMinutes"`
	CreatedAt       time.Time `json:"createdAt"`
}
