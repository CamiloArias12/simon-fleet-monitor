// Alert as returned by the API and sent in alert events.

package dto

import (
	"time"

	"github.com/google/uuid"
)

type AlertResponse struct {
	ID              uuid.UUID  `json:"id"`
	VehicleID       uuid.UUID  `json:"vehicleId"`
	Type            string     `json:"type"`
	Severity        string     `json:"severity"`
	Status          string     `json:"status"`
	Message         string     `json:"message"`
	AutonomyMinutes float64    `json:"autonomyMinutes"`
	ConsumptionLph  float64    `json:"consumptionLph"`
	FuelLiters      float64    `json:"fuelLiters"`
	CreatedAt       time.Time  `json:"createdAt"`
	AcknowledgedAt  *time.Time `json:"acknowledgedAt,omitempty"`
	AcknowledgedBy  *uuid.UUID `json:"acknowledgedBy,omitempty"`
	ResolvedAt      *time.Time `json:"resolvedAt,omitempty"`
}
