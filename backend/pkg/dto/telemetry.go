// HTTP contract of POST /telemetry: each reading is a snapshot with every sensor of the device.
// Duplicates are not reported: the worker discards them later.

package dto

import "time"

const MaxReadingsPerRequest = 500

type TelemetryRequest struct {
	Readings []ReadingInput `json:"readings" validate:"required,min=1,max=500,dive"`
}

type ReadingInput struct {
	RecordedAt  time.Time         `json:"recordedAt" validate:"required"`
	GPS         *GPSInput         `json:"gps"`
	Fuel        *FuelInput        `json:"fuel"`
	Temperature *TemperatureInput `json:"temperature"`
}

type GPSInput struct {
	Latitude   float64  `json:"latitude"`
	Longitude  float64  `json:"longitude"`
	SpeedKmh   float64  `json:"speedKmh"`
	HeadingDeg *float64 `json:"headingDeg,omitempty"`
	AccuracyM  *float64 `json:"accuracyM,omitempty"`
}

type FuelInput struct {
	Liters float64 `json:"liters"`
}

type TemperatureInput struct {
	Celsius float64 `json:"celsius"`
}

type Rejection struct {
	Index  int    `json:"index"`
	Sensor string `json:"sensor,omitempty"`
	Error  string `json:"error"`
}

type TelemetryResponse struct {
	Accepted int         `json:"accepted"`
	Rejected []Rejection `json:"rejected"`
}
