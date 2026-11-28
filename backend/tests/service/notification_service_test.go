// Tests for push notifications on alerts.

package service

import (
	"errors"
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

func notification(severity database.AlertSeverity) dto.NotificationMessage {
	return dto.NotificationMessage{AlertID: uuid.New(), VehicleID: truck.ID, Severity: string(severity), AutonomyMinutes: 40}
}

func newNotifier() (*service.NotificationService, *mocks.VehicleCatalog, *mocks.AdminTokenStore, *mocks.PushSender) {
	vehicles, tokens, sender := &mocks.VehicleCatalog{}, &mocks.AdminTokenStore{}, &mocks.PushSender{}
	return service.NewNotificationService(vehicles, tokens, sender), vehicles, tokens, sender
}

func TestNotifySendsToAdminPhones(t *testing.T) {
	svc, vehicles, tokens, sender := newNotifier()
	msg := notification(database.AlertSeverityWarning)
	tokens.On("AdminTokens", ctx).Return([]string{"tokA", "tokB"}, nil)
	vehicles.On("FindByID", ctx, truck.ID).Return(&truck, nil)
	sender.On("Send", ctx, []string{"tokA", "tokB"}, mock.MatchedBy(func(n dto.PushNotification) bool {
		return n.Title == "Combustible bajo · Camión 01" && n.Data["alertId"] == msg.AlertID.String()
	})).Return(nil, nil)

	require.NoError(t, svc.Send(ctx, msg))
	sender.AssertExpectations(t)
}

func TestNotifyWithoutPhonesDoesNothing(t *testing.T) {
	svc, _, tokens, sender := newNotifier()
	tokens.On("AdminTokens", ctx).Return([]string{}, nil)

	require.NoError(t, svc.Send(ctx, notification(database.AlertSeverityWarning)))
	sender.AssertNotCalled(t, "Send", mock.Anything, mock.Anything, mock.Anything)
}

func TestNotifyPrunesUnregisteredTokens(t *testing.T) {
	svc, vehicles, tokens, sender := newNotifier()
	tokens.On("AdminTokens", ctx).Return([]string{"good", "stale"}, nil)
	vehicles.On("FindByID", ctx, mock.Anything).Return(&truck, nil)
	sender.On("Send", ctx, mock.Anything, mock.Anything).Return([]string{"stale"}, nil)
	tokens.On("DeleteTokens", ctx, []string{"stale"}).Return(nil)

	require.NoError(t, svc.Send(ctx, notification(database.AlertSeverityWarning)))
	tokens.AssertExpectations(t)
}

func TestNotifySendFailureIsRetried(t *testing.T) {
	svc, vehicles, tokens, sender := newNotifier()
	tokens.On("AdminTokens", ctx).Return([]string{"tok"}, nil)
	vehicles.On("FindByID", ctx, mock.Anything).Return(&truck, nil)
	sender.On("Send", ctx, mock.Anything, mock.Anything).Return(nil, errors.New("FCM unavailable"))

	err := svc.Send(ctx, notification(database.AlertSeverityWarning))

	assert.Error(t, err, "error → RabbitMQ redelivers, then dead-letters after 5 attempts")
}

func TestNotifyUnknownVehicleStillNotifies(t *testing.T) {
	svc, vehicles, tokens, sender := newNotifier()
	tokens.On("AdminTokens", ctx).Return([]string{"tok"}, nil)
	vehicles.On("FindByID", ctx, mock.Anything).Return(nil, database.ErrNotFound)
	sender.On("Send", ctx, mock.Anything, mock.MatchedBy(func(n dto.PushNotification) bool {
		return n.Title == "Combustible bajo · Vehículo"
	})).Return(nil, nil)

	require.NoError(t, svc.Send(ctx, notification(database.AlertSeverityWarning)))
	sender.AssertExpectations(t)
}

func TestBuildAlertNotification(t *testing.T) {
	warning := service.BuildAlertNotification("Camión 01", notification(database.AlertSeverityWarning))
	critical := service.BuildAlertNotification("Camión 01", notification(database.AlertSeverityCritical))

	assert.Equal(t, "Combustible bajo · Camión 01", warning.Title)
	assert.Contains(t, critical.Title, "crítico")
	assert.Contains(t, warning.Body, "40 min")
	assert.Equal(t, "alert", warning.Data["type"])
}
