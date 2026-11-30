// Tests for the login handler and the auth middleware.

package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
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

var testSecret = []byte("0123456789abcdef0123456789abcdef")

func newSigner(t *testing.T) *security.Signer {
	t.Helper()
	s, err := security.NewSigner(testSecret, "test", time.Hour)
	require.NoError(t, err)
	return s
}

func newApp(t *testing.T, auth handler.AuthService, limiter initialize.RateLimiter) (*fiber.App, *security.Signer) {
	t.Helper()
	signer := newSigner(t)
	mw := initialize.NewMiddleware(signer, limiter, nil)
	h := handler.NewAuthHandler(auth)

	app := fiber.New()
	app.Post("/auth/login", mw.RateLimit("login", 10, 15*time.Minute, initialize.ByIP), h.Login)
	app.Get("/auth/me", mw.ClientJWT, h.Me)
	app.Get("/admin-only", mw.AdminJWT, func(c *fiber.Ctx) error { return c.SendString("ok") })
	return app, signer
}

func allowAll() *mocks.RateLimiter {
	l := &mocks.RateLimiter{}
	l.On("Allow", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(true, time.Duration(0), nil)
	return l
}

func do(t *testing.T, app *fiber.App, req *http.Request) (int, string) {
	t.Helper()
	res, err := app.Test(req)
	require.NoError(t, err)
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return res.StatusCode, string(body)
}

func loginRequest(body string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func bearer(path, token string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	return req
}

func TestLoginOK(t *testing.T) {
	auth := &mocks.AuthService{}
	auth.On("Login", mock.Anything, "ana@simon.co", "Secret123!").
		Return(dto.LoginResponse{Token: "tok", User: dto.UserResponse{Email: "ana@simon.co"}}, nil)
	app, _ := newApp(t, auth, allowAll())

	status, body := do(t, app, loginRequest(`{"email":"ana@simon.co","password":"Secret123!"}`))

	assert.Equal(t, http.StatusOK, status)
	var res dto.LoginResponse
	require.NoError(t, json.Unmarshal([]byte(body), &res))
	assert.Equal(t, "tok", res.Token)
}

func TestLoginValidation(t *testing.T) {
	app, _ := newApp(t, &mocks.AuthService{}, allowAll())

	cases := map[string]string{
		"invalid JSON":   `{not json`,
		"missing fields": `{}`,
		"invalid email":  `{"email":"not-an-email","password":"x"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			status, _ := do(t, app, loginRequest(body))
			assert.Equal(t, http.StatusBadRequest, status)
		})
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	auth := &mocks.AuthService{}
	auth.On("Login", mock.Anything, mock.Anything, mock.Anything).Return(dto.LoginResponse{}, service.ErrInvalidCredentials)
	app, _ := newApp(t, auth, allowAll())

	status, body := do(t, app, loginRequest(`{"email":"ana@simon.co","password":"wrong"}`))

	assert.Equal(t, http.StatusUnauthorized, status)
	assert.Contains(t, body, "invalid email or password")
}

func TestLoginRateLimited(t *testing.T) {
	limiter := &mocks.RateLimiter{}
	limiter.On("Allow", mock.Anything, mock.MatchedBy(func(k string) bool { return strings.HasPrefix(k, "rl:login:") }),
		10, 15*time.Minute).Return(false, 90*time.Second, nil)
	app, _ := newApp(t, &mocks.AuthService{}, limiter)

	res, err := app.Test(loginRequest(`{"email":"ana@simon.co","password":"x"}`))

	require.NoError(t, err)
	assert.Equal(t, http.StatusTooManyRequests, res.StatusCode)
	assert.Equal(t, "91", res.Header.Get("Retry-After"))
}

func TestLoginRateLimiterDownLetsRequestsThrough(t *testing.T) {
	limiter := &mocks.RateLimiter{}
	limiter.On("Allow", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(false, time.Duration(0), errors.New("redis down"))
	auth := &mocks.AuthService{}
	auth.On("Login", mock.Anything, mock.Anything, mock.Anything).Return(dto.LoginResponse{Token: "tok"}, nil)
	app, _ := newApp(t, auth, limiter)

	status, _ := do(t, app, loginRequest(`{"email":"ana@simon.co","password":"x"}`))

	assert.Equal(t, http.StatusOK, status)
}

func TestClientJWTRejects(t *testing.T) {
	app, _ := newApp(t, &mocks.AuthService{}, allowAll())

	other, err := security.NewSigner([]byte("ffffffffffffffffffffffffffffffff"), "test", time.Hour)
	require.NoError(t, err)
	foreign, _, err := other.Issue(uuid.NewString(), "x@y.z", security.RoleAdmin)
	require.NoError(t, err)

	noHeader := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	basic := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	basic.Header.Set("Authorization", "Basic abc")

	for name, req := range map[string]*http.Request{
		"no header":     noHeader,
		"wrong scheme":  basic,
		"garbage token": bearer("/auth/me", "not.a.jwt"),
		"foreign token": bearer("/auth/me", foreign),
	} {
		t.Run(name, func(t *testing.T) {
			status, _ := do(t, app, req)
			assert.Equal(t, http.StatusUnauthorized, status)
		})
	}
}

func TestMeWithValidToken(t *testing.T) {
	userID := uuid.Must(uuid.NewV7())
	auth := &mocks.AuthService{}
	auth.On("Me", mock.Anything, userID).Return(dto.UserResponse{ID: userID, Role: "viewer"}, nil)
	app, signer := newApp(t, auth, allowAll())
	token, _, err := signer.Issue(userID.String(), "v@simon.co", security.RoleViewer)
	require.NoError(t, err)

	status, body := do(t, app, bearer("/auth/me", token))

	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, userID.String())
	auth.AssertExpectations(t)
}

func TestMeUserDeleted(t *testing.T) {
	userID := uuid.Must(uuid.NewV7())
	auth := &mocks.AuthService{}
	auth.On("Me", mock.Anything, userID).Return(dto.UserResponse{}, service.ErrUserNotFound)
	app, signer := newApp(t, auth, allowAll())
	token, _, err := signer.Issue(userID.String(), "v@simon.co", security.RoleViewer)
	require.NoError(t, err)

	status, _ := do(t, app, bearer("/auth/me", token))

	assert.Equal(t, http.StatusUnauthorized, status)
}

func TestAdminJWT(t *testing.T) {
	app, signer := newApp(t, &mocks.AuthService{}, allowAll())
	viewer, _, err := signer.Issue(uuid.NewString(), "v@simon.co", security.RoleViewer)
	require.NoError(t, err)
	admin, _, err := signer.Issue(uuid.NewString(), "a@simon.co", security.RoleAdmin)
	require.NoError(t, err)

	status, _ := do(t, app, bearer("/admin-only", viewer))
	assert.Equal(t, http.StatusForbidden, status, "viewer must get 403")

	status, body := do(t, app, bearer("/admin-only", admin))
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, "ok", body)
}

func TestWebSocketJWT(t *testing.T) {
	signer := newSigner(t)
	mw := initialize.NewMiddleware(signer, allowAll(), nil)
	app := fiber.New()
	app.Get("/ws", mw.WebSocketJWT, func(c *fiber.Ctx) error {
		claims, ok := handler.ClaimsFrom(c)
		require.True(t, ok)
		return c.SendString(string(claims.Role))
	})
	valid, _, err := signer.Issue(uuid.NewString(), "a@simon.co", security.RoleAdmin)
	require.NoError(t, err)

	upgrade := func(token string) *http.Request {
		req := httptest.NewRequest(http.MethodGet, "/ws?token="+token, nil)
		req.Header.Set("Connection", "Upgrade")
		req.Header.Set("Upgrade", "websocket")
		return req
	}

	status, _ := do(t, app, httptest.NewRequest(http.MethodGet, "/ws?token="+valid, nil))
	assert.Equal(t, http.StatusUpgradeRequired, status, "plain GET is not an upgrade")

	status, _ = do(t, app, upgrade("not.a.jwt"))
	assert.Equal(t, http.StatusUnauthorized, status, "bad token")

	status, body := do(t, app, upgrade(valid))
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, "admin", body, "claims reach the handler")
}

func TestLoginUnexpectedErrorIs500(t *testing.T) {
	auth := &mocks.AuthService{}
	auth.On("Login", mock.Anything, mock.Anything, mock.Anything).Return(dto.LoginResponse{}, errors.New("database unavailable"))
	app, _ := newApp(t, auth, allowAll())

	status, _ := do(t, app, loginRequest(`{"email":"a@simon.co","password":"secret123"}`))

	assert.Equal(t, http.StatusInternalServerError, status)
}
