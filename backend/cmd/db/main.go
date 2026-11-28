// Schema tool: go run ./cmd/db --drop --migrations --seed

package main

import (
	"os"
	"slices"

	"simon-fleet-api/config"
	"simon-fleet-api/database"
	"simon-fleet-api/initialize"

	"github.com/sirupsen/logrus"
)

func main() {
	logger := logrus.New()
	logger.Out = os.Stdout
	logger.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})

	cfg, err := config.LoadConfig()
	if err != nil {
		logger.Fatalf("Error loading config: %v", err)
	}

	db, err := initialize.InitDatabase(cfg.Database, logger)
	if err != nil {
		logger.Fatalf("Error initializing database: %v", err)
	}

	args := os.Args[1:]
	if len(args) == 0 {
		logger.Info("Usage: go run ./cmd/db [--drop] [--migrations] [--seed]")
		return
	}
	if slices.Contains(args, "--drop") {
		database.DropAllTables(db, logger)
	}
	if slices.Contains(args, "--migrations") {
		database.RunMigrations(db, logger)
	}
	if slices.Contains(args, "--seed") {
		database.RunSeeders(db, logger)
	}
}
