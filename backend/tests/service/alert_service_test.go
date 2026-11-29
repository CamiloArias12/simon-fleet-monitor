// Tests for alert acknowledgement and its realtime event.

package service

import (
	"testing"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/service"
	"simon-fleet-api/tests/mocks"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var adminID = uuid.Must(uuid.NewV7())

func newAlertService() (*service.AlertService, *mocks.AlertManager, *mocks.EventPublisher) {
	alerts, events := &mocks.AlertManager{}, &mocks.EventPublisher{}
	return service.NewAlertService(alerts, events), alerts, events
}

func openAlert() *database.Alert {
	return &database.Alert{ID: uuid.Must(uuid.NewV7()), VehicleID: truck.ID, Type: database.AlertTypeLowFuel,
		Severity: database.AlertSeverityWarning, Status: database.AlertStatusOpen, CreatedAt: t0}
}

func TestListAlertsDefaultsToActive(t *testing.T) {
	svc, alerts, _ := newAlertService()
	alerts.On("List", ctx, []database.AlertStatus{database.AlertStatusOpen, database.AlertStatusAcknowledged}, 100).
		Return([]database.Alert{*openAlert()}, nil)

	res, err := svc.List(ctx, "", 0)

	require.NoError(t, err)
	assert.Len(t, res, 1)
}

func TestListAlertsRejectsBadParams(t *testing.T) {
	svc, _, _ := newAlertService()

	_, err := svc.List(ctx, "pending", 0)
	assert.ErrorIs(t, err, service.ErrInvalidQuery)

	_, err = svc.List(ctx, "all", 1000)
	assert.ErrorIs(t, err, service.ErrInvalidQuery)
}

func TestAcknowledgeOpenAlert(t *testing.T) {
	svc, alerts, events := newAlertService()
	alert := openAlert()
	alerts.On("FindByID", ctx, alert.ID).Return(alert, nil)
	alerts.On("Save", ctx, mock.MatchedBy(func(a *database.Alert) bool {
		return a.Status == database.AlertStatusAcknowledged && a.AcknowledgedAt != nil && *a.AcknowledgedBy == adminID
	})).Return(nil)
	events.On("PublishEvent", ctx, mock.MatchedBy(func(e dto.Event) bool { return e.Type == dto.EventAlertUpdated })).Return(nil)

	res, err := svc.Acknowledge(ctx, alert.ID, adminID)

	require.NoError(t, err)
	assert.Equal(t, "acknowledged", res.Status)
	alerts.AssertExpectations(t)
	events.AssertExpectations(t)
}

func TestAcknowledgeByDeletedUser(t *testing.T) {
	svc, alerts, events := newAlertService()
	alert := openAlert()
	alerts.On("FindByID", ctx, alert.ID).Return(alert, nil)
	alerts.On("Save", ctx, mock.Anything).Return(database.ErrMissingRef)

	_, err := svc.Acknowledge(ctx, alert.ID, adminID)

	assert.ErrorIs(t, err, service.ErrUserNotFound)
	events.AssertNotCalled(t, "PublishEvent", mock.Anything, mock.Anything)
}

func TestAcknowledgeIsIdempotent(t *testing.T) {
	svc, alerts, events := newAlertService()
	alert := openAlert()
	seen := t0
	alert.Status, alert.AcknowledgedAt, alert.AcknowledgedBy = database.AlertStatusAcknowledged, &seen, &adminID
	alerts.On("FindByID", ctx, alert.ID).Return(alert, nil)

	_, err := svc.Acknowledge(ctx, alert.ID, uuid.Must(uuid.NewV7()))

	require.NoError(t, err)
	alerts.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
	events.AssertNotCalled(t, "PublishEvent", mock.Anything, mock.Anything)
}

func TestAcknowledgeResolvedAlertKeepsStatus(t *testing.T) {
	svc, alerts, events := newAlertService()
	alert := openAlert()
	alert.Status = database.AlertStatusResolved
	alerts.On("FindByID", ctx, alert.ID).Return(alert, nil)
	alerts.On("Save", ctx, mock.MatchedBy(func(a *database.Alert) bool {
		return a.Status == database.AlertStatusResolved && a.AcknowledgedAt != nil
	})).Return(nil)
	events.On("PublishEvent", ctx, mock.Anything).Return(nil)

	res, err := svc.Acknowledge(ctx, alert.ID, adminID)

	require.NoError(t, err)
	assert.Equal(t, "resolved", res.Status)
}

func TestAcknowledgeNotFound(t *testing.T) {
	svc, alerts, _ := newAlertService()
	id := uuid.Must(uuid.NewV7())
	alerts.On("FindByID", ctx, id).Return(nil, database.ErrNotFound)

	_, err := svc.Acknowledge(ctx, id, adminID)

	assert.ErrorIs(t, err, service.ErrAlertNotFound)
}
