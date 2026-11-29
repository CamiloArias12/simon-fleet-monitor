// Alert listing and acknowledgement. Acknowledging is idempotent (offline retries); a failed broadcast
// is not an error because dashboards catch up on their next refresh.

package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"

	"github.com/google/uuid"
)

type AlertService struct {
	alerts AlertManager
	events EventPublisher
	now    func() time.Time
}

func NewAlertService(alerts AlertManager, events EventPublisher) *AlertService {
	return &AlertService{alerts: alerts, events: events, now: time.Now}
}

const (
	defaultAlertLimit = 100
	maxAlertLimit     = 500
)

func (s *AlertService) List(ctx context.Context, status string, limit int) ([]dto.AlertResponse, error) {
	statuses, err := parseAlertStatus(status)
	if err != nil {
		return nil, err
	}
	switch {
	case limit == 0:
		limit = defaultAlertLimit
	case limit < 0 || limit > maxAlertLimit:
		return nil, fmt.Errorf("%w: limit must be between 1 and %d", ErrInvalidQuery, maxAlertLimit)
	}

	alerts, err := s.alerts.List(ctx, statuses, limit)
	if err != nil {
		return nil, fmt.Errorf("listing alerts: %w", err)
	}
	out := make([]dto.AlertResponse, len(alerts))
	for i := range alerts {
		out[i] = toAlertResponse(&alerts[i])
	}
	return out, nil
}

func (s *AlertService) Acknowledge(ctx context.Context, alertID, userID uuid.UUID) (dto.AlertResponse, error) {
	alert, err := s.alerts.FindByID(ctx, alertID)
	if errors.Is(err, database.ErrNotFound) {
		return dto.AlertResponse{}, ErrAlertNotFound
	}
	if err != nil {
		return dto.AlertResponse{}, fmt.Errorf("finding alert: %w", err)
	}
	if alert.AcknowledgedAt != nil {
		return toAlertResponse(alert), nil
	}

	now := s.now().UTC()
	alert.AcknowledgedAt = &now
	alert.AcknowledgedBy = &userID
	if alert.Status == database.AlertStatusOpen {
		alert.Status = database.AlertStatusAcknowledged
	}
	err = s.alerts.Save(ctx, alert)
	if errors.Is(err, database.ErrMissingRef) {
		return dto.AlertResponse{}, ErrUserNotFound
	}
	if err != nil {
		return dto.AlertResponse{}, fmt.Errorf("saving alert: %w", err)
	}

	res := toAlertResponse(alert)
	_ = s.events.PublishEvent(ctx, dto.Event{Type: dto.EventAlertUpdated, Data: res})
	return res, nil
}

func parseAlertStatus(status string) ([]database.AlertStatus, error) {
	switch status {
	case "", "active":
		return []database.AlertStatus{database.AlertStatusOpen, database.AlertStatusAcknowledged}, nil
	case "all":
		return nil, nil
	case string(database.AlertStatusOpen), string(database.AlertStatusAcknowledged), string(database.AlertStatusResolved):
		return []database.AlertStatus{database.AlertStatus(status)}, nil
	}
	return nil, fmt.Errorf("%w: status must be active, all, open, acknowledged or resolved", ErrInvalidQuery)
}
