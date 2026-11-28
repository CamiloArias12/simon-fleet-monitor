// API entry point: loads config, wires resources and serves HTTP.

package main

import (
	"fmt"
	"log"

	"simon-fleet-api/config"
	"simon-fleet-api/initialize"
)

func main() {
	fmt.Println("Start Application")

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Error load config: ", err)
	}
	fmt.Println("Init config success")

	resources := initialize.InitResources(&cfg)
	fmt.Println("Init resources success")

	if err := initialize.InitRouter(resources); err != nil {
		log.Fatal("Error init router: ", err)
	}
	fmt.Println("Server stopped")
}
