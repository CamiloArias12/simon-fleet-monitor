// Text of the push notification for a fuel alert (pure).

package service

import (
	"fmt"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"
)

func BuildAlertNotification(vehicleName string, msg dto.NotificationMessage) dto.PushNotification {
	title := "Combustible bajo · " + vehicleName
	if msg.Severity == string(database.AlertSeverityCritical) {
		title = "⚠️ Combustible crítico · " + vehicleName
	}
	return dto.PushNotification{
		Title: title,
		Body:  fmt.Sprintf("Autonomía estimada: %.0f min. Toca para ver la alerta.", msg.AutonomyMinutes),
		Data: map[string]string{
			"type":      "alert",
			"alertId":   msg.AlertID.String(),
			"vehicleId": msg.VehicleID.String(),
		},
	}
}
