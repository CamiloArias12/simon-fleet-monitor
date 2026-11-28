// Model-to-DTO conversions; viewers get masked device serials and no fuel estimate.

package service

import (
	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/security"
)

func toUserResponse(u *database.User) dto.UserResponse {
	return dto.UserResponse{ID: u.ID, Name: u.Name, Email: u.Email, Role: string(u.Role)}
}

func toAlertResponse(a *database.Alert) dto.AlertResponse {
	return dto.AlertResponse{
		ID:              a.ID,
		VehicleID:       a.VehicleID,
		Type:            string(a.Type),
		Severity:        string(a.Severity),
		Status:          string(a.Status),
		Message:         a.Message,
		AutonomyMinutes: a.AutonomyMinutes,
		ConsumptionLph:  a.ConsumptionLph,
		FuelLiters:      a.FuelLiters,
		CreatedAt:       a.CreatedAt,
		AcknowledgedAt:  a.AcknowledgedAt,
		AcknowledgedBy:  a.AcknowledgedBy,
		ResolvedAt:      a.ResolvedAt,
	}
}

func toVehicleResponse(v *database.Vehicle, state *dto.VehicleState, role security.Role) dto.VehicleResponse {
	admin := role == security.RoleAdmin
	devices := make([]dto.DeviceResponse, len(v.Devices))
	for i, d := range v.Devices {
		serial := d.Serial
		if !admin {
			serial = security.MaskSerial(serial)
		}
		devices[i] = dto.DeviceResponse{ID: d.ID, Serial: serial, Status: string(d.Status)}
	}
	res := dto.VehicleResponse{
		ID:                 v.ID,
		Name:               v.Name,
		Plate:              v.Plate,
		TankCapacityLiters: v.TankCapacityLiters,
		Devices:            devices,
		State:              state,
	}
	if !admin && state != nil {
		masked := *state
		masked.FuelEstimate = nil
		res.State = &masked
	}
	return res
}
