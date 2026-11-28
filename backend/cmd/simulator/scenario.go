// Per-vehicle demo scenarios, in device-keys.json order. Refuel thresholds are minutes of autonomy, like the alerts:
// a refuel fills just past the 72 min close margin, so each vehicle opens (and escalates or resolves) an alert every cycle.

package main

import "time"

type scenario struct {
	name               string
	startLiters        float64
	litersPer100Km     float64
	refuelBelowMinutes float64
	refuelToMinutes    float64
	speedFactor        float64
	offlineEvery       time.Duration
	offlineFor         time.Duration
}

const idleLitersPerHour = 1.5

var scenarios = []scenario{
	{name: "alerta y luego recarga", startLiters: 10, litersPer100Km: 32, refuelBelowMinutes: 25, refuelToMinutes: 80, speedFactor: 0.85},
	{name: "pasa a crítica", startLiters: 16, litersPer100Km: 42, refuelBelowMinutes: 10, refuelToMinutes: 78, speedFactor: 0.8},
	{name: "recarga temprana", startLiters: 7, litersPer100Km: 16, refuelBelowMinutes: 45, refuelToMinutes: 85, speedFactor: 0.95},
	{name: "pérdida de señal", startLiters: 6, litersPer100Km: 14, refuelBelowMinutes: 30, refuelToMinutes: 82, speedFactor: 0.95,
		offlineEvery: 3 * time.Minute, offlineFor: 30 * time.Second},
	{name: "normal", startLiters: 14, litersPer100Km: 30, refuelBelowMinutes: 20, refuelToMinutes: 90, speedFactor: 0.85},
}
