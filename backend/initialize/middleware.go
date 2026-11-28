// HTTP middleware: device key auth, JWT (WebSocket token in ?token= since browsers cannot send headers
// on upgrade) and rate limiting, which fails open so an unavailable Redis does not lock everyone out.

package initialize

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/handler"
	"simon-fleet-api/pkg/security"
	"simon-fleet-api/pkg/service"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)

type Middleware struct {
	tokens  TokenVerifier
	limiter RateLimiter
	devices DeviceAuthenticator
}

func NewMiddleware(tokens TokenVerifier, limiter RateLimiter, devices DeviceAuthenticator) *Middleware {
	return &Middleware{tokens: tokens, limiter: limiter, devices: devices}
}

const DeviceKeyHeader = "X-Device-Key"

func (m *Middleware) DeviceAuth(c *fiber.Ctx) error {
	device, err := m.devices.Authenticate(c.UserContext(), c.Get(DeviceKeyHeader))
	if errors.Is(err, service.ErrInvalidDeviceKey) {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "invalid device key"})
	}
	if err != nil {
		return err
	}
	handler.SetDevice(c, device)
	return c.Next()
}

func ByIP(c *fiber.Ctx) string { return c.IP() }

func ByDevice(c *fiber.Ctx) string {
	d, _ := handler.DeviceFrom(c)
	return d.ID.String()
}

func (m *Middleware) WebSocketJWT(c *fiber.Ctx) error {
	if !websocket.IsWebSocketUpgrade(c) {
		return fiber.ErrUpgradeRequired
	}
	claims, err := m.tokens.Verify(c.Query("token"))
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "invalid or expired token"})
	}
	handler.SetClaims(c, claims)
	return c.Next()
}

func (m *Middleware) ClientJWT(c *fiber.Ctx) error {
	claims, ok := m.authenticate(c)
	if !ok {
		return nil
	}
	handler.SetClaims(c, claims)
	return c.Next()
}

func (m *Middleware) AdminJWT(c *fiber.Ctx) error {
	claims, ok := m.authenticate(c)
	if !ok {
		return nil
	}
	if claims.Role != security.RoleAdmin {
		return c.Status(fiber.StatusForbidden).JSON(dto.ErrorResponse{Error: "admin role required"})
	}
	handler.SetClaims(c, claims)
	return c.Next()
}

func (m *Middleware) authenticate(c *fiber.Ctx) (security.Claims, bool) {
	scheme, token, found := strings.Cut(c.Get(fiber.HeaderAuthorization), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || token == "" {
		_ = c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "missing or malformed Authorization header"})
		return security.Claims{}, false
	}
	claims, err := m.tokens.Verify(token)
	if err != nil {
		_ = c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "invalid or expired token"})
		return security.Claims{}, false
	}
	return claims, true
}

func (m *Middleware) RateLimit(name string, limit int, window time.Duration, keyOf func(*fiber.Ctx) string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		key := fmt.Sprintf("rl:%s:%s", name, keyOf(c))
		allowed, retryAfter, err := m.limiter.Allow(c.UserContext(), key, limit, window)
		if err != nil {
			return c.Next()
		}
		if !allowed {
			c.Set(fiber.HeaderRetryAfter, strconv.Itoa(int(retryAfter.Seconds())+1))
			return c.Status(fiber.StatusTooManyRequests).JSON(dto.ErrorResponse{Error: "too many requests, try again later"})
		}
		return c.Next()
	}
}
