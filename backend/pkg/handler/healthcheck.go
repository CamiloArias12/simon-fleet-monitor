// Liveness (/ping: process up) and readiness (/health: every dependency answers) probes.

package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type HealthCheckHandler struct {
	db     *gorm.DB
	rdb    *redis.Client
	broker Pinger
}

func NewHealthCheckHandler(db *gorm.DB, rdb *redis.Client, broker Pinger) *HealthCheckHandler {
	return &HealthCheckHandler{db: db, rdb: rdb, broker: broker}
}

func (h *HealthCheckHandler) Ping(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"message": "pong"})
}

func (h *HealthCheckHandler) Health(c *fiber.Ctx) error {
	ctx := c.UserContext()

	database := "up"
	if sqlDB, err := h.db.DB(); err != nil || sqlDB.PingContext(ctx) != nil {
		database = "down"
	}

	cache := "up"
	if h.rdb.Ping(ctx).Err() != nil {
		cache = "down"
	}

	rabbit := "up"
	if h.broker.Ping() != nil {
		rabbit = "down"
	}

	status, code := "ok", fiber.StatusOK
	if database != "up" || cache != "up" || rabbit != "up" {
		status, code = "down", fiber.StatusServiceUnavailable
	}
	return c.Status(code).JSON(fiber.Map{"status": status, "database": database, "redis": cache, "rabbitmq": rabbit})
}
