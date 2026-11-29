// HTTP handlers for listing and acknowledging alerts.

package handler

import (
	"errors"

	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/service"

	"github.com/gofiber/fiber/v2"
)

type AlertHandler struct {
	alerts AlertService
}

func NewAlertHandler(alerts AlertService) *AlertHandler {
	return &AlertHandler{alerts: alerts}
}

func (h *AlertHandler) List(c *fiber.Ctx) error {
	limit, ok := intQuery(c, "limit")
	if !ok {
		return nil
	}
	alerts, err := h.alerts.List(c.UserContext(), c.Query("status"), limit)
	if errors.Is(err, service.ErrInvalidQuery) {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: err.Error()})
	}
	if err != nil {
		return err
	}
	return c.JSON(alerts)
}

func (h *AlertHandler) Acknowledge(c *fiber.Ctx) error {
	alertID, ok := uuidParam(c, "id")
	if !ok {
		return nil
	}
	userID, ok := currentUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "unauthorized"})
	}

	alert, err := h.alerts.Acknowledge(c.UserContext(), alertID, userID)
	if errors.Is(err, service.ErrAlertNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{Error: err.Error()})
	}
	if errors.Is(err, service.ErrUserNotFound) {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "user no longer exists"})
	}
	if err != nil {
		return err
	}
	return c.JSON(alert)
}
