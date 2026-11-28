// Validation of incoming readings (pure). A reading is one device snapshot stored as one row, so it needs every
// sensor: a missing or invalid sensor rejects the whole reading, reporting each problem.

package service

import (
	"time"

	"simon-fleet-api/pkg/dto"
)

const (
	maxClockSkew          = 5 * time.Minute
	maxReadingAge         = 7 * 24 * time.Hour
	fuelOverfillTolerance = 1.05
)

func ValidateReading(index int, r dto.ReadingInput, tankCapacity float64, now time.Time) (clean dto.ReadingInput, rejections []dto.Rejection, ok bool) {
	reject := func(sensor, msg string) {
		rejections = append(rejections, dto.Rejection{Index: index, Sensor: sensor, Error: msg})
	}

	switch {
	case r.RecordedAt.After(now.Add(maxClockSkew)):
		reject("", "recordedAt is in the future")
		return dto.ReadingInput{}, rejections, false
	case r.RecordedAt.Before(now.Add(-maxReadingAge)):
		reject("", "recordedAt is older than 7 days")
		return dto.ReadingInput{}, rejections, false
	}

	switch {
	case r.GPS == nil:
		reject("gps", "gps is required")
	default:
		if msg := validateGPS(*r.GPS); msg != "" {
			reject("gps", msg)
		}
	}
	switch {
	case r.Fuel == nil:
		reject("fuel", "fuel is required")
	case r.Fuel.Liters < 0:
		reject("fuel", "liters must be >= 0")
	case r.Fuel.Liters > tankCapacity*fuelOverfillTolerance:
		reject("fuel", "liters exceed the tank capacity")
	}
	switch {
	case r.Temperature == nil:
		reject("temperature", "temperature is required")
	case r.Temperature.Celsius < -50 || r.Temperature.Celsius > 200:
		reject("temperature", "celsius must be between -50 and 200")
	}

	if len(rejections) > 0 {
		return dto.ReadingInput{}, rejections, false
	}
	gps, fuel, temp := *r.GPS, *r.Fuel, *r.Temperature
	return dto.ReadingInput{RecordedAt: r.RecordedAt.UTC(), GPS: &gps, Fuel: &fuel, Temperature: &temp}, nil, true
}

func validateGPS(g dto.GPSInput) string {
	switch {
	case g.Latitude < -90 || g.Latitude > 90:
		return "latitude must be between -90 and 90"
	case g.Longitude < -180 || g.Longitude > 180:
		return "longitude must be between -180 and 180"
	case g.Latitude == 0 && g.Longitude == 0:
		return "position (0, 0) means the GPS has no fix"
	case g.SpeedKmh < 0 || g.SpeedKmh > 300:
		return "speedKmh must be between 0 and 300"
	case g.HeadingDeg != nil && (*g.HeadingDeg < 0 || *g.HeadingDeg >= 360):
		return "headingDeg must be between 0 and 360"
	case g.AccuracyM != nil && *g.AccuracyM < 0:
		return "accuracyM must be >= 0"
	}
	return ""
}
