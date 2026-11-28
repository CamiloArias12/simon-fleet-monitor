// HTTP routes and graceful shutdown. Device limit: ~1 batch per 2 s, so 60/min leaves room for retries.

package initialize

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"simon-fleet-api/pkg/handler"
	"simon-fleet-api/pkg/security"
	"syscall"
	"time"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
)

const (
	loginAttempts = 10
	loginWindow   = 15 * time.Minute
)

const (
	deviceRequests = 60
	deviceWindow   = time.Minute
)

func NewApp(resources Resources) *fiber.App {
	app := fiber.New(fiber.Config{
		ProxyHeader: fiber.HeaderXForwardedFor,
		BodyLimit:   4 * 1024 * 1024,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			var fe *fiber.Error
			if errors.As(err, &fe) {
				code = fe.Code
			}
			if code >= 500 {
				resources.Logger.WithError(err).WithField("path", c.Path()).Error("request failed")
			}
			return c.Status(code).JSON(fiber.Map{"error": err.Error()})
		},
	})

	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: resources.Config.CorsOrigins,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization, X-Device-Key",
	}))

	mw := resources.Middleware

	app.Get("/ping", resources.HealthCheckHandler.Ping)
	app.Get("/health", resources.HealthCheckHandler.Health)

	app.Post("/auth/login", mw.RateLimit("login", loginAttempts, loginWindow, ByIP), resources.AuthHandler.Login)
	app.Get("/auth/me", mw.ClientJWT, resources.AuthHandler.Me)

	app.Get("/vehicles", mw.ClientJWT, resources.VehicleHandler.List)
	app.Get("/vehicles/:id", mw.ClientJWT, resources.VehicleHandler.Get)
	app.Get("/vehicles/:id/history", mw.ClientJWT, resources.VehicleHandler.History)

	app.Get("/alerts", mw.AdminJWT, resources.AlertHandler.List)
	app.Post("/alerts/:id/ack", mw.AdminJWT, resources.AlertHandler.Acknowledge)

	app.Post("/push-tokens", mw.ClientJWT, resources.PushTokenHandler.Register)
	app.Delete("/push-tokens/:token", mw.ClientJWT, resources.PushTokenHandler.Unregister)

	app.Get("/ws", mw.WebSocketJWT, websocket.New(func(conn *websocket.Conn) {
		claims, ok := conn.Locals(handler.LocalClaimsKey).(security.Claims)
		if !ok {
			_ = conn.Close()
			return
		}
		resources.Hub.Serve(conn, claims.Role)
	}))

	app.Post("/telemetry", mw.DeviceAuth, mw.RateLimit("vehicle", deviceRequests, deviceWindow, ByDevice), resources.TelemetryHandler.Ingest)

	return app
}

func InitRouter(resources Resources) error {
	app := NewApp(resources)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go resources.Hub.Run(ctx)

	errCh := make(chan error, 1)
	go func() { errCh <- app.Listen(":" + resources.Config.Port) }()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		resources.Logger.Info("Shutting down server")
		resources.Hub.Close()
		err := app.ShutdownWithTimeout(10 * time.Second)
		_ = resources.Publisher.Close()
		_ = resources.Redis.Close()
		return err
	}
}
