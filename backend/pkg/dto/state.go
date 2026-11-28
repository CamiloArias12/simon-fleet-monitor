// Live vehicle state and fuel prediction. Each sensor keeps its own timestamp (they report at different rates);
// the fuel estimate is admin-only and a non-confident one never opens or closes an alert.

package dto

import (
	"time"

	"github.com/google/uuid"
)

type VehicleState struct {
	VehicleID    uuid.UUID         `json:"vehicleId"`
	GPS          *GPSState         `json:"gps,omitempty"`
	Fuel         *FuelState        `json:"fuel,omitempty"`
	Temperature  *TemperatureState `json:"temperature,omitempty"`
	FuelEstimate *FuelEstimate     `json:"fuelEstimate,omitempty"`
	LastSeenAt   time.Time         `json:"lastSeenAt"`
}

type GPSState struct {
	GPSInput
	RecordedAt time.Time `json:"recordedAt"`
}

type FuelState struct {
	Liters     float64   `json:"liters"`
	RecordedAt time.Time `json:"recordedAt"`
}

type TemperatureState struct {
	Celsius    float64   `json:"celsius"`
	RecordedAt time.Time `json:"recordedAt"`
}

type FuelSample struct {
	At     time.Time
	Liters float64
}

type FuelEstimate struct {
	CurrentLiters   float64    `json:"currentLiters"`
	ConsumptionLph  float64    `json:"consumptionLph"`
	AutonomyMinutes *float64   `json:"autonomyMinutes,omitempty"`
	Confident       bool       `json:"confident"`
	RefueledAt      *time.Time `json:"refueledAt,omitempty"`
	EstimatedAt     time.Time  `json:"estimatedAt"`
}
