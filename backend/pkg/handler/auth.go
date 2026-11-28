// HTTP handlers for login and the current user.

package handler

import (
	"errors"

	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/service"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	auth AuthService
}

func NewAuthHandler(auth AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest
	if !parseBody(c, &req) {
		return nil
	}

	res, err := h.auth.Login(c.UserContext(), req.Email, req.Password)
	if errors.Is(err, service.ErrInvalidCredentials) {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: err.Error()})
	}
	if err != nil {
		return err
	}
	return c.JSON(res)
}

func (h *AuthHandler) Me(c *fiber.Ctx) error {
	userID, ok := currentUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "unauthorized"})
	}

	user, err := h.auth.Me(c.UserContext(), userID)
	if errors.Is(err, service.ErrUserNotFound) {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "user no longer exists"})
	}
	if err != nil {
		return err
	}
	return c.JSON(user)
}
