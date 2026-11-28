// Worker entry point: consumes the telemetry queue (batch storage, fuel prediction, alerts).

package main

import (
	"fmt"
	"log"

	"simon-fleet-api/config"
	"simon-fleet-api/initialize"
)

func main() {
	fmt.Println("Start Worker")

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Error load config: ", err)
	}

	if err := initialize.RunWorker(&cfg); err != nil {
		log.Fatal("Worker error: ", err)
	}
}
