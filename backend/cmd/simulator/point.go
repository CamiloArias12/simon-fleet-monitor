// WGS84 geometry helpers for the simulator (haversine distance, bearing in [0, 360), interpolation).

package main

import "math"

type point struct{ lat, lng float64 }

const earthRadiusKm = 6371.0

func distanceKm(a, b point) float64 {
	dLat := rad(b.lat - a.lat)
	dLng := rad(b.lng - a.lng)
	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(rad(a.lat))*math.Cos(rad(b.lat))*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * earthRadiusKm * math.Asin(math.Sqrt(h))
}

func bearingDeg(a, b point) float64 {
	y := math.Sin(rad(b.lng-a.lng)) * math.Cos(rad(b.lat))
	x := math.Cos(rad(a.lat))*math.Sin(rad(b.lat)) - math.Sin(rad(a.lat))*math.Cos(rad(b.lat))*math.Cos(rad(b.lng-a.lng))
	return math.Mod(deg(math.Atan2(y, x))+360, 360)
}

func lerp(a, b point, t float64) point {
	return point{a.lat + (b.lat-a.lat)*t, a.lng + (b.lng-a.lng)*t}
}

func rad(d float64) float64 { return d * math.Pi / 180 }
func deg(r float64) float64 { return r * 180 / math.Pi }
