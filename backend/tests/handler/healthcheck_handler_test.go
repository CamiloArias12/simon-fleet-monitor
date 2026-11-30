// Liveness probe: answers without touching any dependency. Readiness (/health) is in tests/integration.

package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"simon-fleet-api/pkg/handler"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

func TestPingNeedsNoDependencies(t *testing.T) {
	app := fiber.New()
	app.Get("/ping", handler.NewHealthCheckHandler(nil, nil, nil).Ping)

	status, body := do(t, app, httptest.NewRequest(http.MethodGet, "/ping", nil))

	assert.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `{"message":"pong"}`, body)
}
