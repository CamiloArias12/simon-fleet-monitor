// Telemetry history of a vehicle through its devices, newest points first via the (device_id, recorded_at DESC)
// index, then returned in time order. Each sensor is a projection of the same rows.

package repository

import (
	"context"
	"fmt"
	"slices"
	"time"

	"simon-fleet-api/pkg/dto"

	"github.com/google/uuid"
)

type telemetryPoint struct {
	RecordedAt         time.Time
	Latitude           float64
	Longitude          float64
	SpeedKmh           float64
	HeadingDeg         *float64
	AccuracyM          *float64
	FuelLiters         float64
	TemperatureCelsius float64
}

func (r *TelemetryRepository) History(ctx context.Context, vehicleID uuid.UUID, q dto.HistoryQuery) (dto.HistoryResponse, error) {
	var points []telemetryPoint
	err := r.db.WithContext(ctx).Raw(`SELECT * FROM (
		SELECT t.recorded_at, t.latitude, t.longitude, t.speed_kmh, t.heading_deg, t.accuracy_m,
		       t.fuel_liters, t.temperature_celsius
		FROM telemetry t JOIN devices d ON d.id = t.device_id
		WHERE d.vehicle_id = ? AND t.recorded_at BETWEEN ? AND ?
		ORDER BY t.recorded_at DESC LIMIT ?) x ORDER BY recorded_at`,
		vehicleID, q.From, q.To, q.Limit).Scan(&points).Error
	if err != nil {
		return dto.HistoryResponse{}, fmt.Errorf("telemetry history: %w", err)
	}

	var res dto.HistoryResponse
	wantGPS, wantFuel, wantTemp := slices.Contains(q.Sensors, "gps"), slices.Contains(q.Sensors, "fuel"), slices.Contains(q.Sensors, "temperature")
	if wantGPS {
		res.GPS = make([]dto.GPSState, 0, len(points))
	}
	if wantFuel {
		res.Fuel = make([]dto.FuelState, 0, len(points))
	}
	if wantTemp {
		res.Temperature = make([]dto.TemperatureState, 0, len(points))
	}
	for _, p := range points {
		at := p.RecordedAt.UTC()
		if wantGPS {
			res.GPS = append(res.GPS, dto.GPSState{RecordedAt: at, GPSInput: dto.GPSInput{
				Latitude: p.Latitude, Longitude: p.Longitude, SpeedKmh: p.SpeedKmh, HeadingDeg: p.HeadingDeg, AccuracyM: p.AccuracyM,
			}})
		}
		if wantFuel {
			res.Fuel = append(res.Fuel, dto.FuelState{RecordedAt: at, Liters: p.FuelLiters})
		}
		if wantTemp {
			res.Temperature = append(res.Temperature, dto.TemperatureState{RecordedAt: at, Celsius: p.TemperatureCelsius})
		}
	}
	return res, nil
}
