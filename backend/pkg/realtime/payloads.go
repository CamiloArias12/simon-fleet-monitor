// Privacy rules for realtime events, serialized once per role: alert.* only for admins,
// vehicle.updated without the fuel estimate for viewers.

package realtime

import (
	"encoding/json"
	"fmt"
	"strings"

	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/security"
)

type RolePayloads struct {
	Admin  []byte
	Viewer []byte
}

func (p RolePayloads) For(role security.Role) []byte {
	if role == security.RoleAdmin {
		return p.Admin
	}
	return p.Viewer
}

func Payloads(raw []byte) (RolePayloads, error) {
	var env struct {
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return RolePayloads{}, err
	}

	switch {
	case strings.HasPrefix(env.Type, "alert."):
		return RolePayloads{Admin: raw}, nil

	case env.Type == dto.EventVehicleUpdated:
		var state dto.VehicleState
		if err := json.Unmarshal(env.Data, &state); err != nil {
			return RolePayloads{}, fmt.Errorf("decoding vehicle state: %w", err)
		}
		state.FuelEstimate = nil
		viewer, err := json.Marshal(dto.Event{Type: env.Type, Data: state})
		if err != nil {
			return RolePayloads{}, err
		}
		return RolePayloads{Admin: raw, Viewer: viewer}, nil
	}
	return RolePayloads{}, fmt.Errorf("unknown event type %q", env.Type)
}
