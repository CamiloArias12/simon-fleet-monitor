//go:build integration

// Readiness probe against real PostgreSQL and Redis containers: 200 only when every dependency answers.

package integration

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"simon-fleet-api/pkg/handler"
	"simon-fleet-api/tests/mocks"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func startRedis(t *testing.T) *redis.Client {
	t.Helper()
	c, err := testcontainers.Run(ctx, "redis:7-alpine",
		testcontainers.WithExposedPorts("6379/tcp"),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("6379/tcp")),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(c) })
	addr, err := c.PortEndpoint(ctx, "6379/tcp", "")
	require.NoError(t, err)
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	t.Cleanup(func() { _ = rdb.Close() })
	return rdb
}

func health(t *testing.T, rdb *redis.Client, broker handler.Pinger) (int, map[string]string) {
	t.Helper()
	app := fiber.New()
	app.Get("/health", handler.NewHealthCheckHandler(db, rdb, broker).Health)
	res, err := app.Test(httptest.NewRequest(http.MethodGet, "/health", nil), -1)
	require.NoError(t, err)
	raw, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	var body map[string]string
	require.NoError(t, json.Unmarshal(raw, &body))
	return res.StatusCode, body
}

func TestHealthAllUp(t *testing.T) {
	broker := &mocks.Pinger{}
	broker.On("Ping").Return(nil)

	status, body := health(t, startRedis(t), broker)

	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, map[string]string{"status": "ok", "database": "up", "redis": "up", "rabbitmq": "up"}, body)
}

func TestHealthReportsEachDependencyDown(t *testing.T) {
	unreachable := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1})
	t.Cleanup(func() { _ = unreachable.Close() })
	broker := &mocks.Pinger{}
	broker.On("Ping").Return(errors.New("connection closed"))

	status, body := health(t, unreachable, broker)

	assert.Equal(t, http.StatusServiceUnavailable, status)
	assert.Equal(t, map[string]string{"status": "down", "database": "up", "redis": "down", "rabbitmq": "down"}, body)
}
