// POST /telemetry: answers 202 once the batch is safely queued; the worker stores it afterwards.

package handler

import (
	"errors"

	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/service"

	"github.com/gofiber/fiber/v2"
)

type TelemetryHandler struct {
	telemetry TelemetryService
}

func NewTelemetryHandler(telemetry TelemetryService) *TelemetryHandler {
	return &TelemetryHandler{telemetry: telemetry}
}

const retryAfterSeconds = "5"

func (h *TelemetryHandler) Ingest(c *fiber.Ctx) error {
	device, ok := DeviceFrom(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "invalid device key"})
	}

	var req dto.TelemetryRequest
	if !parseBody(c, &req) {
		return nil
	}

	res, err := h.telemetry.Ingest(c.UserContext(), device, req)
	switch {
	case errors.Is(err, service.ErrNoValidReadings):
		return c.Status(fiber.StatusUnprocessableEntity).JSON(res)
	case errors.Is(err, service.ErrQueueUnavailable):
		c.Set(fiber.HeaderRetryAfter, retryAfterSeconds)
		return c.Status(fiber.StatusServiceUnavailable).JSON(dto.ErrorResponse{Error: "telemetry queue unavailable, retry later"})
	case err != nil:
		return err
	}
	return c.Status(fiber.StatusAccepted).JSON(res)
}
