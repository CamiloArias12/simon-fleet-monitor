// Tests for the alert state machine: open, escalate, hysteresis and resolve on refuel.

package service

import (
	"testing"
	"time"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/service"

	"github.com/stretchr/testify/assert"
)

func estimate(autonomy float64) dto.FuelEstimate {
	return dto.FuelEstimate{Confident: true, AutonomyMinutes: &autonomy}
}

func activeAlert(severity database.AlertSeverity) *database.Alert {
	return &database.Alert{Severity: severity, CreatedAt: t0}
}

func TestDecideFuelAlert(t *testing.T) {
	refuelAfter := t0.Add(10 * time.Minute)
	refuelBefore := t0.Add(-10 * time.Minute)
	notConfident := dto.FuelEstimate{Confident: false}
	stopped := dto.FuelEstimate{Confident: true}

	cases := []struct {
		name     string
		active   *database.Alert
		est      dto.FuelEstimate
		action   service.AlertAction
		severity database.AlertSeverity
	}{
		{"plenty of fuel", nil, estimate(120), service.AlertKeep, ""},
		{"below 60 opens warning", nil, estimate(45), service.AlertOpen, database.AlertSeverityWarning},
		{"below 15 opens critical", nil, estimate(10), service.AlertOpen, database.AlertSeverityCritical},
		{"exactly 60 does not open", nil, estimate(60), service.AlertKeep, ""},
		{"not confident never opens", nil, notConfident, service.AlertKeep, ""},
		{"stopped never opens", nil, stopped, service.AlertKeep, ""},

		{"still low keeps", activeAlert(database.AlertSeverityWarning), estimate(40), service.AlertKeep, database.AlertSeverityWarning},
		{"hysteresis: 65 keeps", activeAlert(database.AlertSeverityWarning), estimate(65), service.AlertKeep, database.AlertSeverityWarning},
		{"above 72 resolves", activeAlert(database.AlertSeverityWarning), estimate(80), service.AlertResolve, database.AlertSeverityWarning},
		{"below 15 escalates", activeAlert(database.AlertSeverityWarning), estimate(10), service.AlertEscalate, database.AlertSeverityCritical},
		{"stopped keeps alert", activeAlert(database.AlertSeverityWarning), stopped, service.AlertKeep, ""},

		{"critical does not escalate again", activeAlert(database.AlertSeverityCritical), estimate(5), service.AlertKeep, database.AlertSeverityCritical},

		{"refuel after alert resolves", activeAlert(database.AlertSeverityCritical),
			dto.FuelEstimate{RefueledAt: &refuelAfter}, service.AlertResolve, database.AlertSeverityCritical},
		{"refuel before alert does not resolve", activeAlert(database.AlertSeverityWarning),
			dto.FuelEstimate{Confident: true, AutonomyMinutes: ptr(40), RefueledAt: &refuelBefore}, service.AlertKeep, database.AlertSeverityWarning},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			action, severity := service.DecideFuelAlert(tc.active, tc.est)
			assert.Equal(t, tc.action, action)
			assert.Equal(t, tc.severity, severity)
		})
	}
}
