// Fuel consumption and autonomy (pure): the average of the first quarter of samples against the average of the last
// quarter, so sensor noise cancels out. Only samples since the last refuel (a rise over the segment's lowest level,
// whatever the sample rate) or data gap count (DESIGN.md §6).

package service

import (
	"sort"
	"time"

	"simon-fleet-api/pkg/dto"
)

const (
	FuelWindow        = 30 * time.Minute
	minFuelSamples    = 4
	minFuelSpan       = 5 * time.Minute
	refuelJumpLiters  = 3.0
	maxSampleGap      = 10 * time.Minute
	minConsumptionLph = 0.2
)

func EstimateFuel(samples []dto.FuelSample) dto.FuelEstimate {
	if len(samples) == 0 {
		return dto.FuelEstimate{}
	}

	s := append([]dto.FuelSample(nil), samples...)
	sort.Slice(s, func(i, j int) bool { return s[i].At.Before(s[j].At) })

	var refueledAt *time.Time
	lowest := s[0].Liters
	for i := 1; i < len(s); i++ {
		lowest = min(lowest, s[i].Liters)
		refuel := s[i].Liters-lowest > refuelJumpLiters
		gap := s[i].At.Sub(s[i-1].At) > maxSampleGap
		if !refuel && !gap {
			continue
		}
		if refuel {
			at := s[i].At
			refueledAt = &at
		}
		s = s[i:]
		lowest = s[0].Liters
		i = 0
	}

	last := s[len(s)-1]
	est := dto.FuelEstimate{CurrentLiters: last.Liters, RefueledAt: refueledAt, EstimatedAt: last.At}
	if len(s) < minFuelSamples || last.At.Sub(s[0].At) < minFuelSpan {
		return est
	}

	quarter := max(1, len(s)/4)
	startAt, startLiters := average(s[:quarter])
	endAt, endLiters := average(s[len(s)-quarter:])
	hours := endAt.Sub(startAt).Hours()

	est.Confident = true
	if hours > 0 {
		est.ConsumptionLph = max(0, (startLiters-endLiters)/hours)
	}
	est.CurrentLiters = max(0, endLiters-est.ConsumptionLph*last.At.Sub(endAt).Hours())

	if est.ConsumptionLph >= minConsumptionLph {
		autonomy := est.CurrentLiters / est.ConsumptionLph * 60
		est.AutonomyMinutes = &autonomy
	}
	return est
}

func average(s []dto.FuelSample) (at time.Time, liters float64) {
	var offset time.Duration
	for _, p := range s {
		offset += p.At.Sub(s[0].At)
		liters += p.Liters
	}
	n := len(s)
	return s[0].At.Add(offset / time.Duration(n)), liters / float64(n)
}
