// Worker wiring: batches up to 100 messages or 500 ms; notifications are handled one by one so a
// failure requeues only that message; last-seen is flushed on shutdown; undecodable bodies are dropped.

package initialize

import (
	"context"
	"encoding/json"
	"os"
	"os/signal"
	"syscall"
	"time"

	"simon-fleet-api/config"
	"simon-fleet-api/pkg/cache"
	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/push"
	"simon-fleet-api/pkg/queue"
	"simon-fleet-api/pkg/realtime"
	"simon-fleet-api/pkg/repository"
	"simon-fleet-api/pkg/service"

	"github.com/sirupsen/logrus"
)

var telemetryBatch = queue.BatchOptions{MaxMessages: 100, MaxWait: 500 * time.Millisecond}

var notificationBatch = queue.BatchOptions{MaxMessages: 1, MaxWait: time.Second}

const lastSeenFlushEvery = time.Minute

func RunWorker(cfg *config.Config) error {
	logger := InitLogger(cfg)

	db, err := InitDatabase(cfg.Database, logger)
	if err != nil {
		return err
	}
	redisClient, err := InitRedis(cfg.Redis, logger)
	if err != nil {
		return err
	}
	defer redisClient.Close()

	publisher, err := queue.NewPublisher(cfg.RabbitMQ.URL())
	if err != nil {
		return err
	}
	defer publisher.Close()

	telemetry := repository.NewTelemetryRepository(db)
	vehicles := repository.NewVehicleRepository(db)
	devices := repository.NewDeviceRepository(db)
	alerts := repository.NewAlertRepository(db)

	lastSeen := service.NewLastSeenTracker(devices)
	processor := service.NewTelemetryProcessor(
		telemetry,
		cache.NewFuelWindows(redisClient, telemetry, service.FuelWindow),
		cache.NewVehicleStates(redisClient),
		alerts,
		realtime.NewPublisher(redisClient),
		publisher,
		lastSeen,
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	sender, err := newPushSender(ctx, cfg.Push, logger)
	if err != nil {
		return err
	}
	notifier := service.NewNotificationService(vehicles, repository.NewPushTokenRepository(db), sender)

	go flushPeriodically(ctx, lastSeen, logger)

	consumer := queue.NewConsumer(cfg.RabbitMQ.URL(), logger)
	go func() {
		_ = consumer.Run(ctx, queue.Notifications, notificationBatch, func(ctx context.Context, bodies [][]byte) error {
			return sendNotifications(ctx, notifier, bodies, logger)
		})
	}()
	err = consumer.Run(ctx, queue.Telemetry, telemetryBatch, func(ctx context.Context, bodies [][]byte) error {
		return processor.ProcessBatch(ctx, decodeTelemetry(bodies, logger))
	})

	flushCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if ferr := lastSeen.Flush(flushCtx); ferr != nil {
		logger.WithError(ferr).Warn("final last-seen flush failed")
	}
	logger.Info("Worker stopped")
	return err
}

func decodeTelemetry(bodies [][]byte, logger *logrus.Logger) []dto.TelemetryMessage {
	msgs := make([]dto.TelemetryMessage, 0, len(bodies))
	for _, b := range bodies {
		var m dto.TelemetryMessage
		if err := json.Unmarshal(b, &m); err != nil {
			logger.WithError(err).Error("dropping undecodable telemetry message")
			continue
		}
		msgs = append(msgs, m)
	}
	return msgs
}

func newPushSender(ctx context.Context, cfg config.PushConfig, logger *logrus.Logger) (service.PushSender, error) {
	if !cfg.FCMEnabled {
		logger.Info("FCM disabled: push notifications will only be logged")
		return push.NewLogSender(logger), nil
	}
	return push.NewFCMSender(ctx, cfg.CredentialsFile)
}

func sendNotifications(ctx context.Context, notifier *service.NotificationService, bodies [][]byte, logger *logrus.Logger) error {
	for _, b := range bodies {
		var msg dto.NotificationMessage
		if err := json.Unmarshal(b, &msg); err != nil {
			logger.WithError(err).Error("dropping undecodable notification message")
			continue
		}
		if err := notifier.Send(ctx, msg); err != nil {
			return err
		}
	}
	return nil
}

func flushPeriodically(ctx context.Context, buf *service.LastSeenTracker, logger *logrus.Logger) {
	ticker := time.NewTicker(lastSeenFlushEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := buf.Flush(ctx); err != nil {
				logger.WithError(err).Warn("last-seen flush failed, will retry")
			}
		}
	}
}
