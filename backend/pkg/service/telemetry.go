// Validates incoming telemetry and queues it as one message; it never writes to the database.

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/queue"
)

type TelemetryService struct {
	publisher MessagePublisher
	now       func() time.Time
}

func NewTelemetryService(publisher MessagePublisher) *TelemetryService {
	return &TelemetryService{publisher: publisher, now: time.Now}
}

func (s *TelemetryService) WithClock(now func() time.Time) *TelemetryService {
	clone := *s
	clone.now = now
	return &clone
}

func (s *TelemetryService) Ingest(ctx context.Context, device dto.DeviceIdentity, req dto.TelemetryRequest) (dto.TelemetryResponse, error) {
	now := s.now().UTC()
	res := dto.TelemetryResponse{Rejected: []dto.Rejection{}}
	clean := make([]dto.ReadingInput, 0, len(req.Readings))

	for i, r := range req.Readings {
		valid, rejections, ok := ValidateReading(i, r, device.TankCapacityLiters, now)
		res.Rejected = append(res.Rejected, rejections...)
		if !ok {
			continue
		}
		clean = append(clean, valid)
	}
	res.Accepted = len(clean)

	if len(clean) == 0 {
		return res, ErrNoValidReadings
	}

	body, err := json.Marshal(dto.TelemetryMessage{DeviceID: device.ID, VehicleID: device.VehicleID, ReceivedAt: now, Readings: clean})
	if err != nil {
		return dto.TelemetryResponse{}, fmt.Errorf("encoding telemetry message: %w", err)
	}
	if err := s.publisher.Publish(ctx, queue.Telemetry, body); err != nil {
		return dto.TelemetryResponse{}, fmt.Errorf("%w: %v", ErrQueueUnavailable, err)
	}
	return res, nil
}
