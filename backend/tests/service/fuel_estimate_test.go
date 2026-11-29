// Tests for the fuel autonomy estimate, with deterministic noise, refuels and gaps between trips.

package service

import (
	"math"
	"math/rand/v2"
	"testing"
	"time"

	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var t0 = time.Date(2026, 11, 27, 20, 0, 0, 0, time.UTC)

func series(minutes int, startLiters, lph, noise float64) []dto.FuelSample {
	r := rand.New(rand.NewPCG(1, 2))
	out := make([]dto.FuelSample, 0, minutes+1)
	for m := 0; m <= minutes; m++ {
		liters := startLiters - lph*float64(m)/60
		if noise > 0 {
			liters += (r.Float64()*2 - 1) * noise
		}
		out = append(out, dto.FuelSample{At: t0.Add(time.Duration(m) * time.Minute), Liters: liters})
	}
	return out
}

func TestEstimateConstantConsumption(t *testing.T) {
	est := service.EstimateFuel(series(30, 20, 12, 0))

	require.True(t, est.Confident)
	assert.InDelta(t, 12, est.ConsumptionLph, 0.01)
	assert.InDelta(t, 14, est.CurrentLiters, 0.01)
	require.NotNil(t, est.AutonomyMinutes)
	assert.InDelta(t, 70, *est.AutonomyMinutes, 0.1)
	assert.Equal(t, t0.Add(30*time.Minute), est.EstimatedAt)
}

func TestEstimateSmoothsSensorNoise(t *testing.T) {
	est := service.EstimateFuel(series(30, 20, 12, 1.5))

	require.True(t, est.Confident)
	assert.InDelta(t, 12, est.ConsumptionLph, 1.5)
}

func TestEstimateIgnoresDataBeforeRefuel(t *testing.T) {
	before := series(10, 8, 12, 0)
	var after []dto.FuelSample
	for _, s := range series(10, 50, 12, 0) {
		after = append(after, dto.FuelSample{At: s.At.Add(11 * time.Minute), Liters: s.Liters})
	}

	est := service.EstimateFuel(append(before, after...))

	require.NotNil(t, est.RefueledAt)
	assert.Equal(t, t0.Add(11*time.Minute), *est.RefueledAt)
	assert.InDelta(t, 12, est.ConsumptionLph, 0.01, "consumption only from post-refuel samples")
	assert.InDelta(t, 48, est.CurrentLiters, 0.01)
}

func TestEstimateDetectsGradualRefuel(t *testing.T) {
	var s []dto.FuelSample
	at, liters := t0, 20.0
	add := func(step time.Duration, delta float64) {
		at, liters = at.Add(step), liters+delta
		s = append(s, dto.FuelSample{At: at, Liters: liters})
	}
	for range 300 {
		add(2*time.Second, -12.0/1800)
	}
	for range 30 {
		add(2*time.Second, 1.2)
	}
	refueledTop := liters
	for range 300 {
		add(2*time.Second, -12.0/1800)
	}

	est := service.EstimateFuel(s)

	require.NotNil(t, est.RefueledAt, "a refuel arriving in small steps every 2 s is still a refuel")
	require.True(t, est.Confident)
	assert.InDelta(t, 12, est.ConsumptionLph, 0.5, "consumption only from after the refuel")
	assert.InDelta(t, refueledTop-2, est.CurrentLiters, 0.5)
}

func TestEstimateNotConfidentWithLittleData(t *testing.T) {
	cases := map[string][]dto.FuelSample{
		"empty":           nil,
		"too few samples": series(2, 20, 12, 0),
		"too short span":  series(30, 20, 12, 0)[:4],
	}
	for name, samples := range cases {
		t.Run(name, func(t *testing.T) {
			est := service.EstimateFuel(samples)
			assert.False(t, est.Confident)
			assert.Nil(t, est.AutonomyMinutes)
		})
	}
}

func TestEstimateStoppedVehicleHasUnboundedAutonomy(t *testing.T) {
	est := service.EstimateFuel(series(30, 6, 0, 0))

	assert.True(t, est.Confident)
	assert.Nil(t, est.AutonomyMinutes, "not consuming → no autonomy limit")
}

func TestEstimateDoesNotReorderInput(t *testing.T) {
	s := series(10, 20, 12, 0)
	reversed := make([]dto.FuelSample, len(s))
	for i := range s {
		reversed[len(s)-1-i] = s[i]
	}
	first := reversed[0]

	est := service.EstimateFuel(reversed)

	assert.True(t, est.Confident, "out-of-order samples (offline batches) are sorted internally")
	assert.Equal(t, first, reversed[0], "caller's slice must not be modified")
}

func TestEstimateNeverNegative(t *testing.T) {
	est := service.EstimateFuel(series(30, 2, 12, 0))

	assert.GreaterOrEqual(t, est.CurrentLiters, 0.0)
	if est.AutonomyMinutes != nil {
		assert.False(t, math.Signbit(*est.AutonomyMinutes))
	}
}

func TestEstimateIgnoresDataBeforeLongGap(t *testing.T) {
	old := series(20, 12, 12, 0)
	var recent []dto.FuelSample
	for _, s := range series(10, 9, 12, 0) {
		recent = append(recent, dto.FuelSample{At: s.At.Add(50 * time.Minute), Liters: s.Liters})
	}

	est := service.EstimateFuel(append(old, recent...))

	require.True(t, est.Confident)
	assert.Nil(t, est.RefueledAt, "a gap is not a refuel")
	assert.InDelta(t, 12, est.ConsumptionLph, 0.01, "slope only from the trip after the gap")
}
