// Demo fleet simulator: drives vehicles along real Bogotá roads and posts their readings with each device's key.
//
//	go run ./cmd/simulator [-api http://localhost:8080] [-keys device-keys.json] [-interval 2s] [-speedup 1] [-timescale 8]

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"simon-fleet-api/database"
)

func main() {
	api := flag.String("api", "http://localhost:8080", "API base URL")
	keysFile := flag.String("keys", database.DeviceKeysFile, "device keys file written by the seeder")
	interval := flag.Duration("interval", 2*time.Second, "GPS reporting interval")
	speedup := flag.Float64("speedup", 1, "fuel consumption multiplier, to cycle alerts and refuels sooner")
	timescale := flag.Float64("timescale", 8, "how many times faster vehicles advance on the map than their reported speed")
	flag.Parse()

	keys, err := loadKeys(*keysFile)
	if err != nil {
		log.Fatalf("loading device keys: %v (run ./run.sh migrate first)", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	routes := loadRoutes()
	log.Printf("simulating %d vehicles against %s (GPS every %s, speedup x%.0f, map x%.0f)", len(keys), *api, *interval, *speedup, *timescale)
	var wg sync.WaitGroup
	for i, key := range keys {
		sc := scenarios[i%len(scenarios)]
		v := newVehicle(key, sc, key.TankCapacityLiters, routes[i%len(routes)], *speedup, *timescale, uint64(i+1))
		wg.Add(1)
		go func() {
			defer wg.Done()
			run(ctx, v, newSender(*api, key.APIKey), *interval)
		}()
	}
	wg.Wait()
	log.Println("simulator stopped")
}

func run(ctx context.Context, v *vehicle, s *sender, interval time.Duration) {
	log.Printf("[%s] %s · %s: %.0f L, %.0f L/100 km", v.key.Name, v.route.name, v.scenario.name, v.liters, v.scenario.litersPer100Km)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	wasOffline, wasRefueling := false, false
	lastLog := time.Now()

	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			s.add(v.tick(now, interval))
			if v.refueling != wasRefueling {
				if v.refueling {
					log.Printf("[%s] low fuel (%.1f L): stopping to refuel", v.key.Name, v.liters)
				} else {
					log.Printf("[%s] refueled: %.0f L", v.key.Name, v.liters)
				}
				wasRefueling = v.refueling
			}

			offline := v.offline(now)
			switch {
			case offline && !wasOffline:
				log.Printf("[%s] signal lost: buffering readings", v.key.Name)
			case !offline && wasOffline:
				log.Printf("[%s] signal back: sending %d buffered readings", v.key.Name, len(s.buffer))
			}
			wasOffline = offline
			if offline {
				continue
			}

			if _, err := s.flush(ctx); err != nil && ctx.Err() == nil {
				log.Printf("[%s] send failed, keeping %d readings: %v", v.key.Name, len(s.buffer), err)
			}
			if now.Sub(lastLog) >= 30*time.Second {
				log.Printf("[%s] fuel %.1f L, speed %.0f km/h, buffered %d", v.key.Name, v.liters, v.speedKmh, len(s.buffer))
				lastLog = now
			}
		}
	}
}

func loadKeys(path string) ([]database.DeviceKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var keys []database.DeviceKey
	if err := json.Unmarshal(raw, &keys); err != nil {
		return nil, err
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("%s has no devices", path)
	}
	return keys, nil
}
