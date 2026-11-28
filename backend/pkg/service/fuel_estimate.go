// Fuel consumption and autonomy (pure): least-squares trend of liters over time, because the sensor is
// noisy. Only samples since the last refuel or data gap count. See DESIGN.md "Alertas predictivas de combustible".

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
	for i := 1; i < len(s); i++ {
		refuel := s[i].Liters-s[i-1].Liters > refuelJumpLiters
		gap := s[i].At.Sub(s[i-1].At) > maxSampleGap
		if !refuel && !gap {
			continue
		}
		if refuel {
			at := s[i].At
			refueledAt = &at
		}
		s = s[i:]
		i = 0
	}

	last := s[len(s)-1]
	est := dto.FuelEstimate{CurrentLiters: last.Liters, RefueledAt: refueledAt, EstimatedAt: last.At}
	if len(s) < minFuelSamples || last.At.Sub(s[0].At) < minFuelSpan {
		return est
	}

	slope, intercept := linearRegression(s)
	est.Confident = true
	est.CurrentLiters = max(0, intercept+slope*last.At.Sub(s[0].At).Hours())
	est.ConsumptionLph = max(0, -slope)

	if est.ConsumptionLph >= minConsumptionLph {
		autonomy := est.CurrentLiters / est.ConsumptionLph * 60
		est.AutonomyMinutes = &autonomy
	}
	return est
}

func linearRegression(s []dto.FuelSample) (slope, intercept float64) {
	n := float64(len(s))
	var sumX, sumY, sumXY, sumXX float64
	for _, p := range s {
		x := p.At.Sub(s[0].At).Hours()
		sumX += x
		sumY += p.Liters
		sumXY += x * p.Liters
		sumXX += x * x
	}
	denom := n*sumXX - sumX*sumX
	if denom == 0 {
		return 0, sumY / n
	}
	slope = (n*sumXY - sumX*sumY) / denom
	intercept = (sumY - slope*sumX) / n
	return slope, intercept
}
