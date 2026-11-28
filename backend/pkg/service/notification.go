// Worker use case that pushes alerts to admins' phones; failures are redelivered, then dead-lettered.

package service

import (
	"context"
	"errors"
	"fmt"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"
)

type NotificationService struct {
	vehicles VehicleCatalog
	tokens   AdminTokenStore
	sender   PushSender
}

func NewNotificationService(vehicles VehicleCatalog, tokens AdminTokenStore, sender PushSender) *NotificationService {
	return &NotificationService{vehicles: vehicles, tokens: tokens, sender: sender}
}

func (s *NotificationService) Send(ctx context.Context, msg dto.NotificationMessage) error {
	tokens, err := s.tokens.AdminTokens(ctx)
	if err != nil {
		return fmt.Errorf("loading admin tokens: %w", err)
	}
	if len(tokens) == 0 {
		return nil
	}

	name := "Vehículo"
	vehicle, err := s.vehicles.FindByID(ctx, msg.VehicleID)
	switch {
	case err == nil:
		name = vehicle.Name
	case !errors.Is(err, database.ErrNotFound):
		return fmt.Errorf("finding vehicle: %w", err)
	}

	invalid, sendErr := s.sender.Send(ctx, tokens, BuildAlertNotification(name, msg))
	if len(invalid) > 0 {
		if err := s.tokens.DeleteTokens(ctx, invalid); err != nil {
			return fmt.Errorf("pruning invalid tokens: %w", err)
		}
	}
	if sendErr != nil {
		return fmt.Errorf("sending notification: %w", sendErr)
	}
	return nil
}
