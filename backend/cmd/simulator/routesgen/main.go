// One-off tool that downloads the demo route loops from OSRM into cmd/simulator/routes.json.
// The public OSRM server allows at most 1 request/s; coordinates come as lng,lat and speeds in m/s.

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"time"
)

var places = []struct {
	name     string
	from, to [2]float64
}{
	{"Aeropuerto El Dorado ↔ Plaza de Bolívar", [2]float64{4.7016, -74.1469}, [2]float64{4.5981, -74.0760}},
	{"Portal Norte ↔ Corferias", [2]float64{4.7546, -74.0461}, [2]float64{4.6295, -74.0905}},
	{"Usaquén ↔ Parque Simón Bolívar", [2]float64{4.6950, -74.0306}, [2]float64{4.6584, -74.0937}},
	{"Portal Sur ↔ Universidad Nacional", [2]float64{4.5925, -74.1563}, [2]float64{4.6381, -74.0840}},
	{"Suba ↔ C.C. Andino", [2]float64{4.7410, -74.0840}, [2]float64{4.6668, -74.0526}},
}

type Route struct {
	Name      string       `json:"name"`
	Points    [][2]float64 `json:"points"`
	SpeedsKmh []float64    `json:"speedsKmh"`
}

type osrmResponse struct {
	Routes []struct {
		Geometry struct {
			Coordinates [][2]float64 `json:"coordinates"`
		} `json:"geometry"`
		Legs []struct {
			Annotation struct {
				Speed []float64 `json:"speed"`
			} `json:"annotation"`
		} `json:"legs"`
	} `json:"routes"`
}

func main() {
	client := &http.Client{Timeout: 30 * time.Second}
	var out []Route
	for _, p := range places {
		there, err := fetch(client, p.from, p.to)
		if err != nil {
			log.Fatalf("%s (ida): %v", p.name, err)
		}
		time.Sleep(time.Second)
		back, err := fetch(client, p.to, p.from)
		if err != nil {
			log.Fatalf("%s (vuelta): %v", p.name, err)
		}
		time.Sleep(time.Second)
		r := Route{Name: p.name, Points: append(there.Points, back.Points...)}
		r.SpeedsKmh = append(append(there.SpeedsKmh, 25), back.SpeedsKmh...)
		r.SpeedsKmh = append(r.SpeedsKmh, 25)
		out = append(out, r)
		log.Printf("%s: %d points", p.name, len(r.Points))
	}
	raw, err := json.Marshal(out)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("cmd/simulator/routes.json", raw, 0o644); err != nil {
		log.Fatal(err)
	}
	log.Println("wrote cmd/simulator/routes.json")
}

func fetch(client *http.Client, from, to [2]float64) (Route, error) {
	url := fmt.Sprintf("https://router.project-osrm.org/route/v1/driving/%f,%f;%f,%f?overview=full&geometries=geojson&annotations=speed",
		from[1], from[0], to[1], to[0])
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return Route{}, err
	}
	req.Header.Set("User-Agent", "fleet-demo-simulator/1.0")
	res, err := client.Do(req)
	if err != nil {
		return Route{}, err
	}
	defer res.Body.Close()
	var body osrmResponse
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return Route{}, err
	}
	if len(body.Routes) == 0 {
		return Route{}, fmt.Errorf("no route")
	}
	var r Route
	for _, c := range body.Routes[0].Geometry.Coordinates {
		r.Points = append(r.Points, [2]float64{round6(c[1]), round6(c[0])})
	}
	for _, leg := range body.Routes[0].Legs {
		for _, s := range leg.Annotation.Speed {
			r.SpeedsKmh = append(r.SpeedsKmh, math.Round(s*3.6))
		}
	}
	return r, nil
}

func round6(x float64) float64 { return math.Round(x*1e6) / 1e6 }
