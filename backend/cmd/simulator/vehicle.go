// Vehicle physics for the simulator. Constant units are in their names (Kmh, KmhPerS, LitersPerS, Km);
// limits follow Bogotá (50 km/h city, 60 on corridors, which OSRM rates at 70+ free-flow).
// timescale only fast-forwards the position on the map: speed, fuel and time stay real so alerts keep their pace.

package main

import (
	"math"
	"math/rand/v2"
	"time"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"
)

const fuelNoiseLiters = 0.2

const (
	cityLimitKmh     = 50
	corridorLimitKmh = 60
	corridorOSRMKmh  = 70
	accelKmhPerS     = 4.0
	brakeKmhPerS     = 9.0
	turnSpeedKmh     = 22
	turnLookaheadKm  = 0.08
	stopsPerKm       = 0.5
	refuelLitersPerS = 0.6
	refuelStopTime   = 90 * time.Second
	minBurnSample    = 3 * time.Minute
	engineTempTarget = 90.0
)

type vehicle struct {
	key       database.DeviceKey
	scenario  scenario
	tank      float64
	route     *route
	speedup   float64
	timescale float64
	rng       *rand.Rand

	distance  float64
	speedKmh  float64
	liters    float64
	celsius   float64
	accuracyM float64
	started   time.Time
	stopUntil time.Time

	refueling   bool
	refuelStart time.Time
	refuelTo    float64
	burned      float64
	burnSince   time.Time
}

func newVehicle(key database.DeviceKey, sc scenario, tank float64, r *route, speedup, timescale float64, seed uint64) *vehicle {
	rng := rand.New(rand.NewPCG(seed, seed*7+1))
	return &vehicle{
		key: key, scenario: sc, tank: tank, route: r, speedup: speedup, timescale: timescale, rng: rng,
		distance: rng.Float64() * r.length(),
		liters:   sc.startLiters, celsius: 45, accuracyM: 5,
	}
}

func (v *vehicle) tick(now time.Time, dt time.Duration) dto.ReadingInput {
	if v.started.IsZero() {
		v.started, v.burnSince = now, now
	}
	secs := dt.Seconds()

	v.updateRefuel(now, secs)
	before := v.speedKmh
	v.speedKmh = v.nextSpeed(now, secs)
	km := (before + v.speedKmh) / 2 / 3600 * secs
	v.distance += km * v.timescale
	pos, heading := v.route.at(v.distance)

	burn := km * v.scenario.litersPer100Km / 100
	if v.speedKmh < 3 {
		burn += idleLitersPerHour * dt.Hours()
	}
	if !v.refueling {
		used := min(v.liters, burn*v.speedup)
		v.liters -= used
		v.burned += used
	}

	v.updateEngineTemp(secs)
	v.accuracyM = clamp(v.accuracyM+v.rng.NormFloat64()*0.6, 3, 9)

	r := dto.ReadingInput{
		RecordedAt: now.UTC().Truncate(time.Millisecond),
		GPS: &dto.GPSInput{
			Latitude: round(pos.lat, 6), Longitude: round(pos.lng, 6),
			SpeedKmh: round(v.speedKmh, 1), HeadingDeg: ptr(round(heading, 1)), AccuracyM: ptr(round(v.accuracyM, 1)),
		},
	}
	noisy := v.liters + v.rng.NormFloat64()*fuelNoiseLiters
	r.Fuel = &dto.FuelInput{Liters: round(clamp(noisy, 0, v.tank), 2)}
	r.Temperature = &dto.TemperatureInput{Celsius: round(v.celsius, 1)}
	return r
}

func (v *vehicle) nextSpeed(now time.Time, secs float64) float64 {
	target := legalLimit(v.route.speedLimit(v.distance)) * v.scenario.speedFactor
	switch {
	case v.refueling, now.Before(v.stopUntil):
		target = 0
	case v.route.sharpTurnAhead(v.distance, turnLookaheadKm*v.timescale):
		target = min(target, turnSpeedKmh)
	case v.speedKmh > 15 && v.rng.Float64() < stopsPerKm*v.speedKmh/3600*secs:
		v.stopUntil = now.Add(time.Duration(8+v.rng.IntN(12)) * time.Second)
		target = 0
	}

	speed := v.speedKmh
	if target > speed {
		speed = min(target, speed+accelKmhPerS*secs)
	} else {
		speed = max(target, speed-brakeKmhPerS*secs)
	}
	if speed > 10 {
		speed += v.rng.NormFloat64() * 0.4
	}
	return clamp(speed, 0, corridorLimitKmh)
}

func legalLimit(osrmKmh float64) float64 {
	if osrmKmh >= corridorOSRMKmh {
		return corridorLimitKmh
	}
	return min(osrmKmh, cityLimitKmh)
}

func (v *vehicle) updateRefuel(now time.Time, secs float64) {
	lph, measured := v.consumptionLph(now)
	switch {
	case !v.refueling && (v.liters <= 1 || measured && v.liters <= lph*v.scenario.refuelBelowMinutes/60):
		v.refueling, v.refuelStart = true, now
		v.refuelTo = v.tank * 0.95
		if measured {
			v.refuelTo = clamp(lph*v.scenario.refuelToMinutes/60, v.liters+1, v.refuelTo)
		}
	case v.refueling && v.speedKmh == 0 && v.liters < v.refuelTo:
		v.liters = min(v.refuelTo, v.liters+refuelLitersPerS*secs)
	case v.refueling && v.liters >= v.refuelTo && now.Sub(v.refuelStart) >= refuelStopTime:
		v.refueling = false
		v.burned, v.burnSince = 0, now
	}
}

func (v *vehicle) consumptionLph(now time.Time) (float64, bool) {
	elapsed := now.Sub(v.burnSince)
	if elapsed < minBurnSample || v.burned <= 0 {
		return 0, false
	}
	return v.burned / elapsed.Hours(), true
}

func (v *vehicle) updateEngineTemp(secs float64) {
	target := engineTempTarget
	if v.speedKmh < 3 {
		target += 4
	}
	const tau = 240.0
	v.celsius += (target-v.celsius)*(1-math.Exp(-secs/tau)) + v.rng.NormFloat64()*0.15
	v.celsius = clamp(v.celsius, 20, 110)
}

func (v *vehicle) offline(now time.Time) bool {
	if v.scenario.offlineEvery == 0 || v.started.IsZero() {
		return false
	}
	elapsed := now.Sub(v.started) % v.scenario.offlineEvery
	return elapsed >= v.scenario.offlineEvery-v.scenario.offlineFor
}

func clamp(x, lo, hi float64) float64 { return max(lo, min(hi, x)) }
func ptr(f float64) *float64          { return &f }
func round(x float64, decimals int) float64 {
	p := math.Pow10(decimals)
	return math.Round(x*p) / p
}
