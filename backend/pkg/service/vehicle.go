// Fleet use cases. Privacy is applied on the server: viewers get masked device serials and no fuel estimate.

package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/security"

	"github.com/google/uuid"
)

type VehicleService struct {
	vehicles VehicleCatalog
	states   VehicleStateReader
	history  TelemetryHistory
	now      func() time.Time
}

func NewVehicleService(vehicles VehicleCatalog, states VehicleStateReader, history TelemetryHistory) *VehicleService {
	return &VehicleService{vehicles: vehicles, states: states, history: history, now: time.Now}
}

func (s *VehicleService) List(ctx context.Context, role security.Role) ([]dto.VehicleResponse, error) {
	vehicles, err := s.vehicles.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing vehicles: %w", err)
	}
	ids := make([]uuid.UUID, len(vehicles))
	for i, v := range vehicles {
		ids[i] = v.ID
	}
	states, err := s.states.GetMany(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("reading live state: %w", err)
	}

	out := make([]dto.VehicleResponse, len(vehicles))
	for i := range vehicles {
		var state *dto.VehicleState
		if st, ok := states[vehicles[i].ID]; ok {
			state = &st
		}
		out[i] = toVehicleResponse(&vehicles[i], state, role)
	}
	return out, nil
}

func (s *VehicleService) Get(ctx context.Context, role security.Role, id uuid.UUID) (dto.VehicleResponse, error) {
	vehicle, err := s.find(ctx, id)
	if err != nil {
		return dto.VehicleResponse{}, err
	}
	state, err := s.states.Get(ctx, id)
	if err != nil {
		return dto.VehicleResponse{}, fmt.Errorf("reading live state: %w", err)
	}
	var statePtr *dto.VehicleState
	if !state.LastSeenAt.IsZero() {
		statePtr = &state
	}
	return toVehicleResponse(vehicle, statePtr, role), nil
}

func (s *VehicleService) History(ctx context.Context, id uuid.UUID, q dto.HistoryQuery) (dto.HistoryResponse, error) {
	q, err := NormalizeHistoryQuery(q, s.now().UTC())
	if err != nil {
		return dto.HistoryResponse{}, err
	}
	if _, err := s.find(ctx, id); err != nil {
		return dto.HistoryResponse{}, err
	}
	return s.history.History(ctx, id, q)
}

func (s *VehicleService) find(ctx context.Context, id uuid.UUID) (*database.Vehicle, error) {
	vehicle, err := s.vehicles.FindByID(ctx, id)
	if errors.Is(err, database.ErrNotFound) {
		return nil, ErrVehicleNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("finding vehicle: %w", err)
	}
	return vehicle, nil
}
