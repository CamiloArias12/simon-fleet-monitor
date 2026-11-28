// Tests for push token registration (FCM tokens contain ':' and arrive URL-encoded).

package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"simon-fleet-api/initialize"
	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/handler"
	"simon-fleet-api/pkg/security"
	"simon-fleet-api/tests/mocks"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newPushApp(t *testing.T) (*fiber.App, *security.Signer, *mocks.PushTokenService) {
	t.Helper()
	signer := newSigner(t)
	mw := initialize.NewMiddleware(signer, allowAll(), nil)
	svc := &mocks.PushTokenService{}
	h := handler.NewPushTokenHandler(svc)
	app := fiber.New()
	app.Post("/push-tokens", mw.ClientJWT, h.Register)
	app.Delete("/push-tokens/:token", mw.ClientJWT, h.Unregister)
	return app, signer, svc
}

func TestRegisterPushToken(t *testing.T) {
	app, signer, svc := newPushApp(t)
	userID := uuid.Must(uuid.NewV7())
	tok, _, err := signer.Issue(userID.String(), "a@simon.co", security.RoleAdmin)
	require.NoError(t, err)
	svc.On("Register", mock.Anything, userID, dto.RegisterPushTokenRequest{Token: "fcm:abc", Platform: "android"}).Return(nil)

	req := httptest.NewRequest(http.MethodPost, "/push-tokens", strings.NewReader(`{"token":"fcm:abc","platform":"android"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+tok)
	status, _ := do(t, app, req)

	assert.Equal(t, http.StatusNoContent, status)
	svc.AssertExpectations(t)
}

func TestRegisterPushTokenValidation(t *testing.T) {
	app, signer, _ := newPushApp(t)
	tok, _, err := signer.Issue(uuid.NewString(), "a@simon.co", security.RoleAdmin)
	require.NoError(t, err)

	for name, body := range map[string]string{
		"missing token":    `{"platform":"ios"}`,
		"unknown platform": `{"token":"x","platform":"windows"}`,
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/push-tokens", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+tok)
			status, _ := do(t, app, req)
			assert.Equal(t, http.StatusBadRequest, status)
		})
	}
}

func TestUnregisterPushTokenOnlyForCurrentUser(t *testing.T) {
	app, signer, svc := newPushApp(t)
	userID := uuid.Must(uuid.NewV7())
	tok, _, err := signer.Issue(userID.String(), "a@simon.co", security.RoleViewer)
	require.NoError(t, err)
	svc.On("Unregister", mock.Anything, userID, "fcm-token-1").Return(nil)

	status, _ := do(t, app, authed(http.MethodDelete, "/push-tokens/fcm-token-1", tok))

	assert.Equal(t, http.StatusNoContent, status)
	svc.AssertExpectations(t)
}

func TestUnregisterPushTokenDecodesTheToken(t *testing.T) {
	app, signer, svc := newPushApp(t)
	userID := uuid.Must(uuid.NewV7())
	tok, _, err := signer.Issue(userID.String(), "a@simon.co", security.RoleAdmin)
	require.NoError(t, err)
	svc.On("Unregister", mock.Anything, userID, "dwVt:APA91b-x_y").Return(nil)

	status, _ := do(t, app, authed(http.MethodDelete, "/push-tokens/dwVt%3AAPA91b-x_y", tok))

	assert.Equal(t, http.StatusNoContent, status)
	svc.AssertExpectations(t)
}
