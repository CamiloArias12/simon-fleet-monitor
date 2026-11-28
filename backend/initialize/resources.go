// Dependency wiring for the API (repositories, caches, services, handlers) and the logger.

package initialize

import (
	"fmt"
	"io"
	"os"

	"simon-fleet-api/config"
	"simon-fleet-api/database"
	"simon-fleet-api/pkg/cache"
	"simon-fleet-api/pkg/handler"
	"simon-fleet-api/pkg/queue"
	"simon-fleet-api/pkg/realtime"
	"simon-fleet-api/pkg/repository"
	"simon-fleet-api/pkg/security"
	"simon-fleet-api/pkg/service"

	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

type Resources struct {
	Config             *config.Config
	Logger             *logrus.Logger
	Redis              *redis.Client
	Publisher          *queue.Publisher
	Hub                *realtime.Hub
	Middleware         *Middleware
	HealthCheckHandler *handler.HealthCheckHandler
	AuthHandler        *handler.AuthHandler
	TelemetryHandler   *handler.TelemetryHandler
	VehicleHandler     *handler.VehicleHandler
	AlertHandler       *handler.AlertHandler
	PushTokenHandler   *handler.PushTokenHandler
}

func InitResources(cfg *config.Config) Resources {
	logger := InitLogger(cfg)

	db, err := InitDatabase(cfg.Database, logger)
	if err != nil {
		logger.WithError(err).Fatal("Error initializing database")
	}
	database.RunMigrations(db, logger)

	redisClient, err := InitRedis(cfg.Redis, logger)
	if err != nil {
		logger.WithError(err).Fatal("Error initializing redis")
	}

	publisher, err := queue.NewPublisher(cfg.RabbitMQ.URL())
	if err != nil {
		logger.WithError(err).Fatal("Error connecting to RabbitMQ")
	}
	logger.Info("Successfully connected to RabbitMQ")

	signer, err := security.NewSigner([]byte(cfg.JWT.SecretKey), cfg.JWT.Issuer, cfg.JWT.TTL)
	if err != nil {
		logger.WithError(err).Fatal("Error initializing JWT signer")
	}

	userRepository := repository.NewUserRepository(db)
	vehicleRepository := repository.NewVehicleRepository(db)
	deviceRepository := repository.NewDeviceRepository(db)
	telemetryRepository := repository.NewTelemetryRepository(db)
	alertRepository := repository.NewAlertRepository(db)

	rateLimiter := cache.NewRateLimiter(redisClient)
	deviceKeys := cache.NewDeviceKeys(redisClient, deviceRepository)

	authService, err := service.NewAuthService(userRepository, signer)
	if err != nil {
		logger.WithError(err).Fatal("Error initializing auth service")
	}
	deviceAuthService := service.NewDeviceAuthService(deviceKeys)
	telemetryService := service.NewTelemetryService(publisher)
	vehicleService := service.NewVehicleService(vehicleRepository, cache.NewVehicleStates(redisClient), telemetryRepository)
	alertService := service.NewAlertService(alertRepository, realtime.NewPublisher(redisClient))

	return Resources{
		Config:             cfg,
		Logger:             logger,
		Redis:              redisClient,
		Publisher:          publisher,
		Hub:                realtime.NewHub(redisClient, logger),
		Middleware:         NewMiddleware(signer, rateLimiter, deviceAuthService),
		HealthCheckHandler: handler.NewHealthCheckHandler(db, redisClient, publisher),
		AuthHandler:        handler.NewAuthHandler(authService),
		TelemetryHandler:   handler.NewTelemetryHandler(telemetryService),
		VehicleHandler:     handler.NewVehicleHandler(vehicleService),
		AlertHandler:       handler.NewAlertHandler(alertService),
		PushTokenHandler:   handler.NewPushTokenHandler(service.NewPushTokenService(repository.NewPushTokenRepository(db))),
	}
}

func InitLogger(cfg *config.Config) *logrus.Logger {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.SetLevel(logrus.InfoLevel)
	logger.Out = os.Stdout

	if cfg.LogsFileName != "" {
		logPath := fmt.Sprintf("/var/log/app/%s", cfg.LogsFileName)
		logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			logger.WithError(err).Warnf("Failed to open log file %s, logging to stdout only", logPath)
		} else {
			logger.Out = io.MultiWriter(os.Stdout, logFile)
		}
	}
	return logger
}
