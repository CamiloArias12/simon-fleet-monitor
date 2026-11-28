// Tests for telemetry ingestion: the vehicle and the rate-limit key come from the device key, not the IP.

package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"simon-fleet-api/initialize"
	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/handler"
	"simon-fleet-api/pkg/service"
	"simon-fleet-api/tests/mocks"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const validKey = "dk_valid"

var testDevice = dto.DeviceIdentity{ID: uuid.Must(uuid.NewV7()), VehicleID: uuid.Must(uuid.NewV7()), TankCapacityLiters: 60}

func newTelemetryApp(t *testing.T, svc handler.TelemetryService, limiter initialize.RateLimiter) *fiber.App {
	t.Helper()
	devices := &mocks.DeviceAuthenticator{}
	devices.On("Authenticate", mock.Anything, validKey).Return(testDevice, nil)
	devices.On("Authenticate", mock.Anything, mock.Anything).Return(dto.DeviceIdentity{}, service.ErrInvalidDeviceKey)

	mw := initialize.NewMiddleware(newSigner(t), limiter, devices)
	h := handler.NewTelemetryHandler(svc)

	app := fiber.New()
	app.Post("/telemetry", mw.DeviceAuth, mw.RateLimit("device", 60, time.Minute, initialize.ByDevice), h.Ingest)
	return app
}

func telemetryRequest(key, body string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/telemetry", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set(initialize.DeviceKeyHeader, key)
	}
	return req
}

const oneReading = `{"readings":[{"recordedAt":"2026-11-27T20:00:00Z","gps":{"latitude":4.65,"longitude":-74.08,"speedKmh":40},"fuel":{"liters":18.5},"temperature":{"celsius":88}}]}`

func TestTelemetryAccepted(t *testing.T) {
	svc := &mocks.TelemetryService{}
	svc.On("Ingest", mock.Anything, testDevice, mock.Anything).
		Return(dto.TelemetryResponse{Accepted: 1, Rejected: []dto.Rejection{}}, nil)
	app := newTelemetryApp(t, svc, allowAll())

	status, body := do(t, app, telemetryRequest(validKey, oneReading))

	assert.Equal(t, http.StatusAccepted, status)
	assert.JSONEq(t, `{"accepted":1,"rejected":[]}`, body)
	svc.AssertExpectations(t)
}

func TestTelemetryInvalidKey(t *testing.T) {
	app := newTelemetryApp(t, &mocks.TelemetryService{}, allowAll())

	for name, key := range map[string]string{"missing": "", "wrong": "dk_wrong"} {
		t.Run(name, func(t *testing.T) {
			status, _ := do(t, app, telemetryRequest(key, oneReading))
			assert.Equal(t, http.StatusUnauthorized, status)
		})
	}
}

func TestTelemetryStructureValidation(t *testing.T) {
	app := newTelemetryApp(t, &mocks.TelemetryService{}, allowAll())

	tooMany := `{"readings":[` + strings.TrimSuffix(strings.Repeat(`{"recordedAt":"2026-11-27T20:00:00Z","fuel":{"liters":1}},`, dto.MaxReadingsPerRequest+1), ",") + `]}`
	for name, body := range map[string]string{
		"empty batch":        `{"readings":[]}`,
		"missing recordedAt": `{"readings":[{"fuel":{"liters":1}}]}`,
		"over 500 readings":  tooMany,
	} {
		t.Run(name, func(t *testing.T) {
			status, _ := do(t, app, telemetryRequest(validKey, body))
			assert.Equal(t, http.StatusBadRequest, status)
		})
	}
}

func TestTelemetryAllRejected(t *testing.T) {
	svc := &mocks.TelemetryService{}
	svc.On("Ingest", mock.Anything, mock.Anything, mock.Anything).
		Return(dto.TelemetryResponse{Rejected: []dto.Rejection{{Index: 0, Error: "reading has no sensors"}}}, service.ErrNoValidReadings)
	app := newTelemetryApp(t, svc, allowAll())

	status, body := do(t, app, telemetryRequest(validKey, `{"readings":[{"recordedAt":"2026-11-27T20:00:00Z"}]}`))

	assert.Equal(t, http.StatusUnprocessableEntity, status)
	assert.Contains(t, body, "no sensors")
}

func TestTelemetryQueueUnavailable(t *testing.T) {
	svc := &mocks.TelemetryService{}
	svc.On("Ingest", mock.Anything, mock.Anything, mock.Anything).Return(dto.TelemetryResponse{}, service.ErrQueueUnavailable)
	app := newTelemetryApp(t, svc, allowAll())

	res, err := app.Test(telemetryRequest(validKey, oneReading))

	require.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, res.StatusCode)
	assert.Equal(t, "5", res.Header.Get("Retry-After"))
}

func TestTelemetryRateLimitedPerVehicle(t *testing.T) {
	limiter := &mocks.RateLimiter{}
	limiter.On("Allow", mock.Anything, "rl:device:"+testDevice.ID.String(), 60, time.Minute).Return(false, 30*time.Second, nil)
	app := newTelemetryApp(t, &mocks.TelemetryService{}, limiter)

	status, _ := do(t, app, telemetryRequest(validKey, oneReading))

	assert.Equal(t, http.StatusTooManyRequests, status)
	limiter.AssertExpectations(t)
}
