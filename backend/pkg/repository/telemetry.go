// Telemetry in PostgreSQL: one row per device message with every sensor. Batches go in multi-row INSERTs in one
// transaction; duplicates are skipped with ON CONFLICT DO NOTHING, so reprocessing a batch is a no-op.

package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"simon-fleet-api/pkg/dto"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	rowsPerInsert    = 1000
	telemetryColumns = 11
)

type TelemetryRepository struct {
	db *gorm.DB
}

func NewTelemetryRepository(db *gorm.DB) *TelemetryRepository {
	return &TelemetryRepository{db: db}
}

func (r *TelemetryRepository) SaveBatch(ctx context.Context, msgs []dto.TelemetryMessage) (int, error) {
	rows, err := telemetryRows(msgs)
	if err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, nil
	}

	inserted := 0
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, chunk := range chunks(rows, rowsPerInsert) {
			args := make([]any, 0, len(chunk)*telemetryColumns)
			for _, row := range chunk {
				args = append(args, row...)
			}
			query := `INSERT INTO telemetry (id, device_id, recorded_at, received_at, latitude, longitude,
				speed_kmh, heading_deg, accuracy_m, fuel_liters, temperature_celsius) VALUES ` +
				placeholders(len(chunk), telemetryColumns) + ` ON CONFLICT DO NOTHING RETURNING id`
			var ids []uuid.UUID
			if err := tx.Raw(query, args...).Scan(&ids).Error; err != nil {
				return fmt.Errorf("inserting telemetry: %w", err)
			}
			inserted += len(ids)
		}
		return nil
	})
	return inserted, err
}

func telemetryRows(msgs []dto.TelemetryMessage) ([][]any, error) {
	var rows [][]any
	for _, m := range msgs {
		for _, r := range m.Readings {
			if r.GPS == nil || r.Fuel == nil || r.Temperature == nil {
				return nil, fmt.Errorf("reading at %s of device %s is missing a sensor", r.RecordedAt, m.DeviceID)
			}
			id, err := uuid.NewV7()
			if err != nil {
				return nil, fmt.Errorf("generating telemetry id: %w", err)
			}
			rows = append(rows, []any{
				id, m.DeviceID, r.RecordedAt, m.ReceivedAt,
				r.GPS.Latitude, r.GPS.Longitude, r.GPS.SpeedKmh, r.GPS.HeadingDeg, r.GPS.AccuracyM,
				r.Fuel.Liters, r.Temperature.Celsius,
			})
		}
	}
	return rows, nil
}

func (r *TelemetryRepository) FuelHistory(ctx context.Context, vehicleID uuid.UUID, since time.Time) ([]dto.FuelSample, error) {
	var rows []dto.FuelSample
	err := r.db.WithContext(ctx).Raw(`
		SELECT t.recorded_at AS at, t.fuel_liters AS liters
		FROM telemetry t JOIN devices d ON d.id = t.device_id
		WHERE d.vehicle_id = ? AND t.recorded_at >= ?
		ORDER BY t.recorded_at`, vehicleID, since).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("loading fuel history: %w", err)
	}
	return rows, nil
}

func (r *TelemetryRepository) LatestStates(ctx context.Context, vehicleIDs []uuid.UUID) (map[uuid.UUID]dto.VehicleState, error) {
	var rows []struct {
		VehicleID          uuid.UUID
		RecordedAt         time.Time
		Latitude           float64
		Longitude          float64
		SpeedKmh           float64
		HeadingDeg         *float64
		AccuracyM          *float64
		FuelLiters         float64
		TemperatureCelsius float64
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT d.vehicle_id, t.recorded_at, t.latitude, t.longitude, t.speed_kmh, t.heading_deg, t.accuracy_m,
			t.fuel_liters, t.temperature_celsius
		FROM devices d
		CROSS JOIN LATERAL (
			SELECT * FROM telemetry WHERE device_id = d.id ORDER BY recorded_at DESC LIMIT 1
		) t
		WHERE d.vehicle_id IN ?`, vehicleIDs).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("loading latest telemetry: %w", err)
	}

	states := make(map[uuid.UUID]dto.VehicleState, len(rows))
	for _, row := range rows {
		if current, ok := states[row.VehicleID]; ok && !row.RecordedAt.After(current.LastSeenAt) {
			continue
		}
		states[row.VehicleID] = dto.VehicleState{
			VehicleID: row.VehicleID,
			GPS: &dto.GPSState{GPSInput: dto.GPSInput{Latitude: row.Latitude, Longitude: row.Longitude,
				SpeedKmh: row.SpeedKmh, HeadingDeg: row.HeadingDeg, AccuracyM: row.AccuracyM}, RecordedAt: row.RecordedAt},
			Fuel:        &dto.FuelState{Liters: row.FuelLiters, RecordedAt: row.RecordedAt},
			Temperature: &dto.TemperatureState{Celsius: row.TemperatureCelsius, RecordedAt: row.RecordedAt},
			LastSeenAt:  row.RecordedAt,
		}
	}
	return states, nil
}

func placeholders(rows, cols int) string {
	row := "(" + strings.TrimSuffix(strings.Repeat("?,", cols), ",") + ")"
	return strings.TrimSuffix(strings.Repeat(row+",", rows), ",")
}

func chunks[T any](s []T, size int) [][]T {
	var out [][]T
	for size < len(s) {
		s, out = s[size:], append(out, s[:size])
	}
	return append(out, s)
}
