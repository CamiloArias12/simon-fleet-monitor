// HTTP handlers for vehicles, their live state and sensor history.

package handler

import (
	"errors"

	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/service"

	"github.com/gofiber/fiber/v2"
)

type VehicleHandler struct {
	vehicles VehicleService
}

func NewVehicleHandler(vehicles VehicleService) *VehicleHandler {
	return &VehicleHandler{vehicles: vehicles}
}

func (h *VehicleHandler) List(c *fiber.Ctx) error {
	vehicles, err := h.vehicles.List(c.UserContext(), currentRole(c))
	if err != nil {
		return err
	}
	return c.JSON(vehicles)
}

func (h *VehicleHandler) Get(c *fiber.Ctx) error {
	id, ok := uuidParam(c, "id")
	if !ok {
		return nil
	}
	vehicle, err := h.vehicles.Get(c.UserContext(), currentRole(c), id)
	if err != nil {
		return vehicleError(c, err)
	}
	return c.JSON(vehicle)
}

func (h *VehicleHandler) History(c *fiber.Ctx) error {
	id, ok := uuidParam(c, "id")
	if !ok {
		return nil
	}
	from, ok := timeQuery(c, "from")
	if !ok {
		return nil
	}
	to, ok := timeQuery(c, "to")
	if !ok {
		return nil
	}
	limit, ok := intQuery(c, "limit")
	if !ok {
		return nil
	}

	q := dto.HistoryQuery{Sensors: listQuery(c, "sensors"), From: from, To: to, Limit: limit}
	history, err := h.vehicles.History(c.UserContext(), id, q)
	if err != nil {
		return vehicleError(c, err)
	}
	return c.JSON(history)
}

func vehicleError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrVehicleNotFound):
		return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{Error: err.Error()})
	case errors.Is(err, service.ErrInvalidQuery):
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: err.Error()})
	}
	return err
}
