// Tests for the realtime event payloads.

package realtime

import (
	"encoding/json"
	"testing"

	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/realtime"
	"simon-fleet-api/pkg/security"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func event(t *testing.T, typ string, data any) []byte {
	t.Helper()
	raw, err := json.Marshal(dto.Event{Type: typ, Data: data})
	require.NoError(t, err)
	return raw
}

func TestAlertEventsReachAdminsOnly(t *testing.T) {
	for _, typ := range []string{dto.EventAlertCreated, dto.EventAlertUpdated} {
		p, err := realtime.Payloads(event(t, typ, dto.AlertResponse{ID: uuid.New()}))

		require.NoError(t, err)
		assert.NotNil(t, p.For(security.RoleAdmin), typ)
		assert.Nil(t, p.For(security.RoleViewer), typ+" must not reach viewers")
	}
}

func TestVehicleUpdatedHidesFuelEstimateFromViewers(t *testing.T) {
	autonomy := 40.0
	state := dto.VehicleState{
		VehicleID:    uuid.New(),
		Fuel:         &dto.FuelState{Liters: 8},
		FuelEstimate: &dto.FuelEstimate{Confident: true, AutonomyMinutes: &autonomy},
	}

	p, err := realtime.Payloads(event(t, dto.EventVehicleUpdated, state))
	require.NoError(t, err)

	assert.Contains(t, string(p.For(security.RoleAdmin)), "fuelEstimate")
	viewer := string(p.For(security.RoleViewer))
	assert.NotContains(t, viewer, "fuelEstimate", "estimate is admin-only")
	assert.Contains(t, viewer, `"liters":8`, "sensor data still reaches viewers")
}

func TestPayloadsRejectsMalformedEvents(t *testing.T) {
	for name, raw := range map[string][]byte{
		"not json":     []byte("{"),
		"unknown type": []byte(`{"type":"something","data":{}}`),
		"bad state":    []byte(`{"type":"vehicle.updated","data":"oops"}`),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := realtime.Payloads(raw)
			assert.Error(t, err)
		})
	}
}
