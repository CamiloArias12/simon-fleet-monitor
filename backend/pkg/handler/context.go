// Claims and device identity stored in the Fiber context by the auth middlewares.

package handler

import (
	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/security"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

const (
	localClaims = "claims"
	localDevice = "device"
)

const LocalClaimsKey = localClaims

func SetClaims(c *fiber.Ctx, claims security.Claims) {
	c.Locals(localClaims, claims)
}

func ClaimsFrom(c *fiber.Ctx) (security.Claims, bool) {
	claims, ok := c.Locals(localClaims).(security.Claims)
	return claims, ok
}

func currentUserID(c *fiber.Ctx) (uuid.UUID, bool) {
	claims, ok := ClaimsFrom(c)
	if !ok {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(claims.Subject)
	return id, err == nil
}

func SetDevice(c *fiber.Ctx, d dto.DeviceIdentity) {
	c.Locals(localDevice, d)
}

func DeviceFrom(c *fiber.Ctx) (dto.DeviceIdentity, bool) {
	d, ok := c.Locals(localDevice).(dto.DeviceIdentity)
	return d, ok
}

func currentRole(c *fiber.Ctx) security.Role {
	claims, _ := ClaimsFrom(c)
	return claims.Role
}
