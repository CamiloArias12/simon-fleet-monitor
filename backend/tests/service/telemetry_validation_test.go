// Tests for reading validation: a reading is a full device snapshot, so a missing or invalid sensor rejects it.

package service

import (
	"testing"
	"time"

	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var now = time.Date(2026, 11, 27, 20, 0, 0, 0, time.UTC)

const tank = 60.0

func ptr(f float64) *float64 { return &f }

func gps(lat, lng, speed float64) *dto.GPSInput {
	return &dto.GPSInput{Latitude: lat, Longitude: lng, SpeedKmh: speed}
}

func reading(at time.Time, liters float64) dto.ReadingInput {
	return dto.ReadingInput{
		RecordedAt:  at,
		GPS:         gps(4.65, -74.08, 40),
		Fuel:        &dto.FuelInput{Liters: liters},
		Temperature: &dto.TemperatureInput{Celsius: 88},
	}
}

func TestValidateReadingAllValid(t *testing.T) {
	r := dto.ReadingInput{
		RecordedAt:  now.Add(-time.Minute),
		GPS:         &dto.GPSInput{Latitude: 4.65, Longitude: -74.08, SpeedKmh: 42, HeadingDeg: ptr(90), AccuracyM: ptr(5)},
		Fuel:        &dto.FuelInput{Liters: 30},
		Temperature: &dto.TemperatureInput{Celsius: 88},
	}

	clean, rejections, ok := service.ValidateReading(0, r, tank, now)

	assert.True(t, ok)
	assert.Empty(t, rejections)
	assert.Equal(t, r, clean)
}

func TestValidateReadingRejectsBadTime(t *testing.T) {
	for name, at := range map[string]time.Time{
		"future":      now.Add(10 * time.Minute),
		"over a week": now.Add(-8 * 24 * time.Hour),
	} {
		t.Run(name, func(t *testing.T) {
			_, rejections, ok := service.ValidateReading(3, reading(at, 10), tank, now)
			assert.False(t, ok)
			require.Len(t, rejections, 1)
			assert.Equal(t, 3, rejections[0].Index)
		})
	}
}

func TestValidateReadingAcceptsSmallClockSkewAndOfflineBuffer(t *testing.T) {
	for name, at := range map[string]time.Time{
		"4 min ahead":      now.Add(4 * time.Minute),
		"6 days in buffer": now.Add(-6 * 24 * time.Hour),
	} {
		t.Run(name, func(t *testing.T) {
			_, _, ok := service.ValidateReading(0, reading(at, 10), tank, now)
			assert.True(t, ok)
		})
	}
}

func TestValidateReadingRequiresEverySensor(t *testing.T) {
	r := dto.ReadingInput{RecordedAt: now}

	_, rejections, ok := service.ValidateReading(0, r, tank, now)

	assert.False(t, ok)
	sensors := make([]string, len(rejections))
	for i, rej := range rejections {
		sensors[i] = rej.Sensor
	}
	assert.ElementsMatch(t, []string{"gps", "fuel", "temperature"}, sensors)
}

func TestValidateReadingRejectsBadGPS(t *testing.T) {
	cases := map[string]*dto.GPSInput{
		"latitude":    gps(95, -74, 40),
		"longitude":   gps(4, -190, 40),
		"null island": gps(0, 0, 0),
		"speed":       gps(4.6, -74, 350),
		"heading":     {Latitude: 4.6, Longitude: -74, HeadingDeg: ptr(360)},
		"accuracy":    {Latitude: 4.6, Longitude: -74, AccuracyM: ptr(-1)},
	}
	for name, g := range cases {
		t.Run(name, func(t *testing.T) {
			r := reading(now, 20)
			r.GPS = g
			_, rejections, ok := service.ValidateReading(0, r, tank, now)
			assert.False(t, ok)
			require.Len(t, rejections, 1)
			assert.Equal(t, "gps", rejections[0].Sensor)
		})
	}
}

func TestValidateReadingFuel(t *testing.T) {
	_, rej, ok := service.ValidateReading(0, reading(now, -1), tank, now)
	assert.False(t, ok)
	require.NotEmpty(t, rej)
	assert.Equal(t, "fuel", rej[0].Sensor)

	_, _, ok = service.ValidateReading(0, reading(now, 62), tank, now)
	assert.True(t, ok, "up to 5% over the tank capacity is sensor noise")

	_, rej, ok = service.ValidateReading(0, reading(now, 70), tank, now)
	assert.False(t, ok)
	require.NotEmpty(t, rej)
	assert.Contains(t, rej[0].Error, "tank capacity")
}

func TestValidateReadingTemperature(t *testing.T) {
	r := reading(now, 20)
	r.Temperature = &dto.TemperatureInput{Celsius: 250}

	_, rej, ok := service.ValidateReading(0, r, tank, now)

	assert.False(t, ok)
	require.NotEmpty(t, rej)
	assert.Equal(t, "temperature", rej[0].Sensor)
}

func TestValidateReadingOneBadSensorRejectsTheReading(t *testing.T) {
	r := reading(now, 20)
	r.GPS = gps(0, 0, 0)

	clean, rejections, ok := service.ValidateReading(0, r, tank, now)

	assert.False(t, ok, "a row needs every sensor, so valid fuel is not kept alone")
	assert.Equal(t, dto.ReadingInput{}, clean)
	require.Len(t, rejections, 1)
	assert.Equal(t, "gps", rejections[0].Sensor)
}

func TestValidateReadingDoesNotAliasInput(t *testing.T) {
	r := reading(now, 20)

	clean, _, _ := service.ValidateReading(0, r, tank, now)
	r.Fuel.Liters = 99

	assert.Equal(t, 20.0, clean.Fuel.Liters, "clean reading must be an independent copy")
}

func TestValidateReadingNormalizesToUTC(t *testing.T) {
	bogota := time.FixedZone("COT", -5*3600)

	clean, _, _ := service.ValidateReading(0, reading(now.In(bogota), 20), tank, now)

	assert.Equal(t, time.UTC, clean.RecordedAt.Location())
	assert.True(t, clean.RecordedAt.Equal(now))
}
