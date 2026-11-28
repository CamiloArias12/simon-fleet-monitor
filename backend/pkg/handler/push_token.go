// HTTP handlers for phone push tokens. Fiber does not unescape path params and FCM tokens contain ':'
// (sent as %3A), so the token is decoded with url.PathUnescape.

package handler

import (
	"net/url"

	"simon-fleet-api/pkg/dto"

	"github.com/gofiber/fiber/v2"
)

type PushTokenHandler struct {
	tokens PushTokenService
}

func NewPushTokenHandler(tokens PushTokenService) *PushTokenHandler {
	return &PushTokenHandler{tokens: tokens}
}

func (h *PushTokenHandler) Register(c *fiber.Ctx) error {
	userID, ok := currentUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "unauthorized"})
	}
	var req dto.RegisterPushTokenRequest
	if !parseBody(c, &req) {
		return nil
	}
	if err := h.tokens.Register(c.UserContext(), userID, req); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *PushTokenHandler) Unregister(c *fiber.Ctx) error {
	userID, ok := currentUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "unauthorized"})
	}
	token, err := url.PathUnescape(c.Params("token"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid token"})
	}
	if err := h.tokens.Unregister(c.UserContext(), userID, token); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
