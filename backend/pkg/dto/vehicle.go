// Vehicle and history contracts. For viewers device serials are masked and the fuel estimate omitted.

package dto

import (
	"time"

	"github.com/google/uuid"
)

type VehicleResponse struct {
	ID                 uuid.UUID        `json:"id"`
	Name               string           `json:"name"`
	Plate              string           `json:"plate"`
	TankCapacityLiters float64          `json:"tankCapacityLiters"`
	Devices            []DeviceResponse `json:"devices"`
	State              *VehicleState    `json:"state,omitempty"`
}

type DeviceResponse struct {
	ID     uuid.UUID `json:"id"`
	Serial string    `json:"serial"`
	Status string    `json:"status"`
}

type HistoryQuery struct {
	Sensors []string
	From    time.Time
	To      time.Time
	Limit   int
}

type HistoryResponse struct {
	GPS         []GPSState         `json:"gps,omitempty"`
	Fuel        []FuelState        `json:"fuel,omitempty"`
	Temperature []TemperatureState `json:"temperature,omitempty"`
}
