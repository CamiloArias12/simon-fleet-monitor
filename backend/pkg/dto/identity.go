// Identities built by the auth middleware from a verified token or device key; never sent over HTTP.

package dto

import "github.com/google/uuid"

type DeviceIdentity struct {
	ID                 uuid.UUID `json:"id"`
	VehicleID          uuid.UUID `json:"vehicleId"`
	TankCapacityLiters float64   `json:"tankCapacityLiters"`
}
