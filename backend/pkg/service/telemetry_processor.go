// Worker use case: stores a batch, updates live state, predicts fuel and manages alerts. Safe to reprocess.
// Live state and alerts are per vehicle (from the device identity); last_seen_at is per device.
// Vehicles run in parallel, each in one goroutine, keeping its readings in order and its Redis keys single-writer.

package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/queue"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
)

const MaxVehiclesInParallel = 8

type TelemetryProcessor struct {
	readings      TelemetryStore
	fuel          FuelWindowStore
	states        VehicleStateStore
	alerts        AlertStore
	events        EventPublisher
	notifications MessagePublisher
	lastSeen      LastSeenRecorder
	now           func() time.Time
}

func NewTelemetryProcessor(
	readings TelemetryStore,
	fuel FuelWindowStore,
	states VehicleStateStore,
	alerts AlertStore,
	events EventPublisher,
	notifications MessagePublisher,
	lastSeen LastSeenRecorder,
) *TelemetryProcessor {
	return &TelemetryProcessor{
		readings: readings, fuel: fuel, states: states, alerts: alerts,
		events: events, notifications: notifications, lastSeen: lastSeen, now: time.Now,
	}
}

func (p *TelemetryProcessor) WithClock(now func() time.Time) *TelemetryProcessor {
	clone := *p
	clone.now = now
	return &clone
}

func (p *TelemetryProcessor) ProcessBatch(ctx context.Context, msgs []dto.TelemetryMessage) error {
	if len(msgs) == 0 {
		return nil
	}
	if _, err := p.readings.SaveBatch(ctx, msgs); err != nil {
		return fmt.Errorf("saving telemetry: %w", err)
	}
	for id, at := range newestPerDevice(msgs) {
		p.lastSeen.Touch(id, at)
	}

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(MaxVehiclesInParallel)
	for id, readings := range groupByVehicle(msgs) {
		g.Go(func() error {
			if err := p.processVehicle(gctx, id, readings); err != nil {
				return fmt.Errorf("vehicle %s: %w", id, err)
			}
			return nil
		})
	}
	return g.Wait()
}

func (p *TelemetryProcessor) processVehicle(ctx context.Context, id uuid.UUID, readings []dto.ReadingInput) error {
	update := latestState(id, readings)

	if samples := fuelSamples(readings); len(samples) > 0 {
		if err := p.fuel.Append(ctx, id, samples); err != nil {
			return fmt.Errorf("updating fuel window: %w", err)
		}
		newest := samples[len(samples)-1].At
		window, err := p.fuel.Window(ctx, id, newest.Add(-FuelWindow))
		if err != nil {
			return fmt.Errorf("reading fuel window: %w", err)
		}
		estimate := EstimateFuel(window)
		update.FuelEstimate = &estimate
		if err := p.applyFuelAlert(ctx, id, estimate); err != nil {
			return err
		}
	}

	state, err := p.states.Merge(ctx, update)
	if err != nil {
		return fmt.Errorf("updating vehicle state: %w", err)
	}
	return p.events.PublishEvent(ctx, dto.Event{Type: dto.EventVehicleUpdated, Data: state})
}

func (p *TelemetryProcessor) applyFuelAlert(ctx context.Context, vehicleID uuid.UUID, est dto.FuelEstimate) error {
	active, err := p.alerts.FindActive(ctx, vehicleID, database.AlertTypeLowFuel)
	if err != nil {
		return fmt.Errorf("finding active alert: %w", err)
	}

	action, severity := DecideFuelAlert(active, est)
	now := p.now().UTC()

	switch {
	case action == AlertKeep:
		return nil

	case action == AlertOpen:
		alert := &database.Alert{
			VehicleID: vehicleID,
			Type:      database.AlertTypeLowFuel,
			Severity:  severity,
			Status:    database.AlertStatusOpen,
		}
		setEstimate(alert, est)
		err := p.alerts.Create(ctx, alert)
		if errors.Is(err, database.ErrAlreadyExists) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("opening alert: %w", err)
		}
		return p.announce(ctx, dto.EventAlertCreated, alert, true)

	case active == nil:
		return nil

	case action == AlertEscalate:
		active.Severity = severity
		setEstimate(active, est)
		if err := p.alerts.Save(ctx, active); err != nil {
			return fmt.Errorf("escalating alert: %w", err)
		}
		return p.announce(ctx, dto.EventAlertUpdated, active, true)

	case action == AlertResolve:
		active.Status = database.AlertStatusResolved
		active.ResolvedAt = &now
		if err := p.alerts.Save(ctx, active); err != nil {
			return fmt.Errorf("resolving alert: %w", err)
		}
		return p.announce(ctx, dto.EventAlertUpdated, active, false)
	}
	return nil
}

func (p *TelemetryProcessor) announce(ctx context.Context, eventType string, alert *database.Alert, notify bool) error {
	if err := p.events.PublishEvent(ctx, dto.Event{Type: eventType, Data: toAlertResponse(alert)}); err != nil {
		return fmt.Errorf("publishing alert event: %w", err)
	}
	if !notify {
		return nil
	}
	body, err := json.Marshal(dto.NotificationMessage{
		AlertID:         alert.ID,
		VehicleID:       alert.VehicleID,
		Severity:        string(alert.Severity),
		AutonomyMinutes: alert.AutonomyMinutes,
		CreatedAt:       alert.CreatedAt,
	})
	if err != nil {
		return fmt.Errorf("encoding notification: %w", err)
	}
	if err := p.notifications.Publish(ctx, queue.Notifications, body); err != nil {
		return fmt.Errorf("queuing notification: %w", err)
	}
	return nil
}

func setEstimate(a *database.Alert, est dto.FuelEstimate) {
	if est.AutonomyMinutes != nil {
		a.AutonomyMinutes = *est.AutonomyMinutes
	}
	a.ConsumptionLph = est.ConsumptionLph
	a.FuelLiters = est.CurrentLiters
	a.Message = fmt.Sprintf("Autonomía estimada de %.0f min (%.1f L restantes, consumo %.1f L/h)",
		a.AutonomyMinutes, a.FuelLiters, a.ConsumptionLph)
}

func groupByVehicle(msgs []dto.TelemetryMessage) map[uuid.UUID][]dto.ReadingInput {
	out := make(map[uuid.UUID][]dto.ReadingInput)
	for _, m := range msgs {
		out[m.VehicleID] = append(out[m.VehicleID], m.Readings...)
	}
	for _, rs := range out {
		sort.SliceStable(rs, func(i, j int) bool { return rs[i].RecordedAt.Before(rs[j].RecordedAt) })
	}
	return out
}

func newestPerDevice(msgs []dto.TelemetryMessage) map[uuid.UUID]time.Time {
	out := make(map[uuid.UUID]time.Time)
	for _, m := range msgs {
		for _, r := range m.Readings {
			if r.RecordedAt.After(out[m.DeviceID]) {
				out[m.DeviceID] = r.RecordedAt
			}
		}
	}
	return out
}

func latestState(id uuid.UUID, readings []dto.ReadingInput) dto.VehicleState {
	s := dto.VehicleState{VehicleID: id}
	for _, r := range readings {
		if r.GPS != nil {
			s.GPS = &dto.GPSState{GPSInput: *r.GPS, RecordedAt: r.RecordedAt}
		}
		if r.Fuel != nil {
			s.Fuel = &dto.FuelState{Liters: r.Fuel.Liters, RecordedAt: r.RecordedAt}
		}
		if r.Temperature != nil {
			s.Temperature = &dto.TemperatureState{Celsius: r.Temperature.Celsius, RecordedAt: r.RecordedAt}
		}
		if r.RecordedAt.After(s.LastSeenAt) {
			s.LastSeenAt = r.RecordedAt
		}
	}
	return s
}

func fuelSamples(readings []dto.ReadingInput) []dto.FuelSample {
	var out []dto.FuelSample
	for _, r := range readings {
		if r.Fuel != nil {
			out = append(out, dto.FuelSample{At: r.RecordedAt, Liters: r.Fuel.Liters})
		}
	}
	return out
}
