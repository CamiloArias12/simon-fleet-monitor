// Live state of each vehicle in a Redis hash, one JSON field per sensor with its own timestamp.
// Merge needs no lock: the queue has a single active consumer and each vehicle is handled by one goroutine.

package cache

import (
	"context"
	"encoding/json"
	"fmt"

	"simon-fleet-api/pkg/dto"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type VehicleStates struct {
	rdb *redis.Client
}

func NewVehicleStates(rdb *redis.Client) *VehicleStates {
	return &VehicleStates{rdb: rdb}
}

func vehicleStateKey(id uuid.UUID) string { return "vehicle:" + id.String() + ":state" }

const (
	fieldGPS          = "gps"
	fieldFuel         = "fuel"
	fieldTemperature  = "temperature"
	fieldFuelEstimate = "fuel_estimate"
	fieldLastSeen     = "last_seen"
)

func (r *VehicleStates) Get(ctx context.Context, id uuid.UUID) (dto.VehicleState, error) {
	fields, err := r.rdb.HGetAll(ctx, vehicleStateKey(id)).Result()
	if err != nil {
		return dto.VehicleState{}, err
	}
	return decodeState(id, fields)
}

func (r *VehicleStates) GetMany(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]dto.VehicleState, error) {
	cmds := make([]*redis.MapStringStringCmd, len(ids))
	_, err := r.rdb.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		for i, id := range ids {
			cmds[i] = pipe.HGetAll(ctx, vehicleStateKey(id))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]dto.VehicleState, len(ids))
	for i, cmd := range cmds {
		fields := cmd.Val()
		if len(fields) == 0 {
			continue
		}
		state, err := decodeState(ids[i], fields)
		if err != nil {
			return nil, err
		}
		out[ids[i]] = state
	}
	return out, nil
}

func decodeState(id uuid.UUID, fields map[string]string) (dto.VehicleState, error) {
	state := dto.VehicleState{VehicleID: id}
	for field, dst := range map[string]any{
		fieldGPS: &state.GPS, fieldFuel: &state.Fuel, fieldTemperature: &state.Temperature,
		fieldFuelEstimate: &state.FuelEstimate, fieldLastSeen: &state.LastSeenAt,
	} {
		raw, ok := fields[field]
		if !ok {
			continue
		}
		if err := json.Unmarshal([]byte(raw), dst); err != nil {
			return dto.VehicleState{}, fmt.Errorf("decoding %s: %w", field, err)
		}
	}
	return state, nil
}

func (r *VehicleStates) Merge(ctx context.Context, update dto.VehicleState) (dto.VehicleState, error) {
	current, err := r.Get(ctx, update.VehicleID)
	if err != nil {
		return dto.VehicleState{}, err
	}

	changed := map[string]any{}
	if u := update.GPS; u != nil && (current.GPS == nil || !u.RecordedAt.Before(current.GPS.RecordedAt)) {
		current.GPS, changed[fieldGPS] = u, u
	}
	if u := update.Fuel; u != nil && (current.Fuel == nil || !u.RecordedAt.Before(current.Fuel.RecordedAt)) {
		current.Fuel, changed[fieldFuel] = u, u
	}
	if u := update.Temperature; u != nil && (current.Temperature == nil || !u.RecordedAt.Before(current.Temperature.RecordedAt)) {
		current.Temperature, changed[fieldTemperature] = u, u
	}
	if u := update.FuelEstimate; u != nil && (current.FuelEstimate == nil || !u.EstimatedAt.Before(current.FuelEstimate.EstimatedAt)) {
		current.FuelEstimate, changed[fieldFuelEstimate] = u, u
	}
	if update.LastSeenAt.After(current.LastSeenAt) {
		current.LastSeenAt, changed[fieldLastSeen] = update.LastSeenAt, update.LastSeenAt
	}

	if len(changed) == 0 {
		return current, nil
	}
	values := make([]any, 0, len(changed)*2)
	for field, v := range changed {
		raw, err := json.Marshal(v)
		if err != nil {
			return dto.VehicleState{}, err
		}
		values = append(values, field, raw)
	}
	if err := r.rdb.HSet(ctx, vehicleStateKey(update.VehicleID), values...).Err(); err != nil {
		return dto.VehicleState{}, err
	}
	return current, nil
}
