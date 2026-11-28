// Low-fuel alert state machine (pure): open below 60 min of autonomy, critical below 15, resolve on
// refuel or above 72 (hysteresis). A non-confident or non-consuming estimate changes nothing.

package service

import (
	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"
)

const (
	alertOpenBelow     = 60.0
	alertCriticalBelow = 15.0
	alertResolveAbove  = 72.0
)

type AlertAction int

const (
	AlertKeep AlertAction = iota
	AlertOpen
	AlertEscalate
	AlertResolve
)

func DecideFuelAlert(active *database.Alert, est dto.FuelEstimate) (AlertAction, database.AlertSeverity) {
	if active != nil && est.RefueledAt != nil && est.RefueledAt.After(active.CreatedAt) {
		return AlertResolve, active.Severity
	}
	if !est.Confident || est.AutonomyMinutes == nil {
		return AlertKeep, ""
	}
	autonomy := *est.AutonomyMinutes

	if active == nil {
		switch {
		case autonomy < alertCriticalBelow:
			return AlertOpen, database.AlertSeverityCritical
		case autonomy < alertOpenBelow:
			return AlertOpen, database.AlertSeverityWarning
		}
		return AlertKeep, ""
	}

	switch {
	case autonomy > alertResolveAbove:
		return AlertResolve, active.Severity
	case autonomy < alertCriticalBelow && active.Severity == database.AlertSeverityWarning:
		return AlertEscalate, database.AlertSeverityCritical
	}
	return AlertKeep, active.Severity
}
