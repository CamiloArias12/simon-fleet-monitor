// Tests for the fleet handlers: masking and the acknowledging user come from the token, not the request.

package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"simon-fleet-api/initialize"
	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/handler"
	"simon-fleet-api/pkg/security"
	"simon-fleet-api/pkg/service"
	"simon-fleet-api/tests/mocks"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type fleetApp struct {
	app      *fiber.App
	signer   *security.Signer
	vehicles *mocks.VehicleService
	alerts   *mocks.AlertService
}

func newFleetApp(t *testing.T) fleetApp {
	t.Helper()
	signer := newSigner(t)
	mw := initialize.NewMiddleware(signer, allowAll(), nil)
	vehicles, alerts := &mocks.VehicleService{}, &mocks.AlertService{}
	vh, ah := handler.NewVehicleHandler(vehicles), handler.NewAlertHandler(alerts)

	app := fiber.New()
	app.Get("/vehicles", mw.ClientJWT, vh.List)
	app.Get("/vehicles/:id", mw.ClientJWT, vh.Get)
	app.Get("/vehicles/:id/history", mw.ClientJWT, vh.History)
	app.Get("/alerts", mw.AdminJWT, ah.List)
	app.Post("/alerts/:id/ack", mw.AdminJWT, ah.Acknowledge)
	return fleetApp{app, signer, vehicles, alerts}
}

func (f fleetApp) token(t *testing.T, role security.Role) (string, uuid.UUID) {
	t.Helper()
	id := uuid.Must(uuid.NewV7())
	tok, _, err := f.signer.Issue(id.String(), "u@simon.co", role)
	require.NoError(t, err)
	return tok, id
}

func authed(method, path, token string) *http.Request {
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	return req
}

func TestVehiclesPassesRoleToService(t *testing.T) {
	f := newFleetApp(t)
	tok, _ := f.token(t, security.RoleViewer)
	f.vehicles.On("List", mock.Anything, security.RoleViewer).Return([]dto.VehicleResponse{}, nil)

	status, _ := do(t, f.app, authed(http.MethodGet, "/vehicles", tok))

	assert.Equal(t, http.StatusOK, status)
	f.vehicles.AssertExpectations(t)
}

func TestVehicleInvalidIDAndNotFound(t *testing.T) {
	f := newFleetApp(t)
	tok, _ := f.token(t, security.RoleAdmin)
	missing := uuid.Must(uuid.NewV7())
	f.vehicles.On("Get", mock.Anything, security.RoleAdmin, missing).Return(dto.VehicleResponse{}, service.ErrVehicleNotFound)

	status, _ := do(t, f.app, authed(http.MethodGet, "/vehicles/not-a-uuid", tok))
	assert.Equal(t, http.StatusBadRequest, status)

	status, _ = do(t, f.app, authed(http.MethodGet, "/vehicles/"+missing.String(), tok))
	assert.Equal(t, http.StatusNotFound, status)
}

func TestHistoryParsesQuery(t *testing.T) {
	f := newFleetApp(t)
	tok, _ := f.token(t, security.RoleViewer)
	id := uuid.Must(uuid.NewV7())
	from := time.Date(2026, 11, 27, 18, 0, 0, 0, time.UTC)
	f.vehicles.On("History", mock.Anything, id, dto.HistoryQuery{
		Sensors: []string{"gps", "fuel"}, From: from, Limit: 200,
	}).Return(dto.HistoryResponse{}, nil)

	status, _ := do(t, f.app, authed(http.MethodGet,
		"/vehicles/"+id.String()+"/history?sensors=gps,%20fuel&from=2026-11-27T18:00:00Z&limit=200", tok))

	assert.Equal(t, http.StatusOK, status)
	f.vehicles.AssertExpectations(t)
}

func TestHistoryBadParams(t *testing.T) {
	f := newFleetApp(t)
	tok, _ := f.token(t, security.RoleViewer)
	id := uuid.Must(uuid.NewV7()).String()
	f.vehicles.On("History", mock.Anything, mock.Anything, mock.Anything).Return(dto.HistoryResponse{}, service.ErrInvalidQuery)

	for name, query := range map[string]string{
		"bad from":        "?from=yesterday",
		"bad limit":       "?limit=ten",
		"service rejects": "?sensors=speed",
	} {
		t.Run(name, func(t *testing.T) {
			status, _ := do(t, f.app, authed(http.MethodGet, "/vehicles/"+id+"/history"+query, tok))
			assert.Equal(t, http.StatusBadRequest, status)
		})
	}
}

func TestAlertsAreAdminOnly(t *testing.T) {
	f := newFleetApp(t)
	viewer, _ := f.token(t, security.RoleViewer)

	status, _ := do(t, f.app, authed(http.MethodGet, "/alerts", viewer))
	assert.Equal(t, http.StatusForbidden, status)

	status, _ = do(t, f.app, authed(http.MethodPost, "/alerts/"+uuid.NewString()+"/ack", viewer))
	assert.Equal(t, http.StatusForbidden, status)
}

func TestAcknowledgeUsesTokenUser(t *testing.T) {
	f := newFleetApp(t)
	tok, adminID := f.token(t, security.RoleAdmin)
	alertID := uuid.Must(uuid.NewV7())
	f.alerts.On("Acknowledge", mock.Anything, alertID, adminID).Return(dto.AlertResponse{ID: alertID, Status: "acknowledged"}, nil)

	status, body := do(t, f.app, authed(http.MethodPost, "/alerts/"+alertID.String()+"/ack", tok))

	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "acknowledged")
	f.alerts.AssertExpectations(t)
}

func TestAcknowledgeNotFound(t *testing.T) {
	f := newFleetApp(t)
	tok, _ := f.token(t, security.RoleAdmin)
	f.alerts.On("Acknowledge", mock.Anything, mock.Anything, mock.Anything).Return(dto.AlertResponse{}, service.ErrAlertNotFound)

	status, _ := do(t, f.app, authed(http.MethodPost, "/alerts/"+uuid.NewString()+"/ack", tok))

	assert.Equal(t, http.StatusNotFound, status)
}

func TestAlertsListPassesStatusAndLimit(t *testing.T) {
	f := newFleetApp(t)
	tok, _ := f.token(t, security.RoleAdmin)
	f.alerts.On("List", mock.Anything, "open", 50).Return([]dto.AlertResponse{{Status: "open"}}, nil)

	status, body := do(t, f.app, authed(http.MethodGet, "/alerts?status=open&limit=50", tok))

	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"status":"open"`)
	f.alerts.AssertExpectations(t)
}

func TestAlertsListBadQuery(t *testing.T) {
	f := newFleetApp(t)
	tok, _ := f.token(t, security.RoleAdmin)
	f.alerts.On("List", mock.Anything, "closed", 0).Return(nil, service.ErrInvalidQuery)

	status, _ := do(t, f.app, authed(http.MethodGet, "/alerts?limit=ten", tok))
	assert.Equal(t, http.StatusBadRequest, status, "non-numeric limit")

	status, _ = do(t, f.app, authed(http.MethodGet, "/alerts?status=closed", tok))
	assert.Equal(t, http.StatusBadRequest, status, "service rejects the status")
}

func TestAcknowledgeUserDeleted(t *testing.T) {
	f := newFleetApp(t)
	tok, _ := f.token(t, security.RoleAdmin)
	f.alerts.On("Acknowledge", mock.Anything, mock.Anything, mock.Anything).Return(dto.AlertResponse{}, service.ErrUserNotFound)

	status, _ := do(t, f.app, authed(http.MethodPost, "/alerts/"+uuid.NewString()+"/ack", tok))

	assert.Equal(t, http.StatusUnauthorized, status)
}

func TestAcknowledgeRejectsTokenWithoutUserID(t *testing.T) {
	f := newFleetApp(t)
	tok, _, err := f.signer.Issue("not-a-uuid", "a@simon.co", security.RoleAdmin)
	require.NoError(t, err)

	status, _ := do(t, f.app, authed(http.MethodPost, "/alerts/"+uuid.NewString()+"/ack", tok))

	assert.Equal(t, http.StatusUnauthorized, status)
	f.alerts.AssertNotCalled(t, "Acknowledge", mock.Anything, mock.Anything, mock.Anything)
}

func TestUnexpectedServiceErrorsAre500(t *testing.T) {
	f := newFleetApp(t)
	tok, _ := f.token(t, security.RoleAdmin)
	boom := errors.New("database unavailable")
	id := uuid.Must(uuid.NewV7())
	f.vehicles.On("List", mock.Anything, mock.Anything).Return(nil, boom)
	f.vehicles.On("Get", mock.Anything, mock.Anything, id).Return(dto.VehicleResponse{}, boom)
	f.alerts.On("List", mock.Anything, mock.Anything, mock.Anything).Return(nil, boom)
	f.alerts.On("Acknowledge", mock.Anything, id, mock.Anything).Return(dto.AlertResponse{}, boom)

	for name, req := range map[string]*http.Request{
		"list vehicles": authed(http.MethodGet, "/vehicles", tok),
		"get vehicle":   authed(http.MethodGet, "/vehicles/"+id.String(), tok),
		"list alerts":   authed(http.MethodGet, "/alerts", tok),
		"acknowledge":   authed(http.MethodPost, "/alerts/"+id.String()+"/ack", tok),
	} {
		t.Run(name, func(t *testing.T) {
			status, _ := do(t, f.app, req)
			assert.Equal(t, http.StatusInternalServerError, status)
		})
	}
}
