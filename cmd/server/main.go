package main

import (
	"fmt"
	"os"

	"github.com/srikar298/incident-commander/internal/platform/config"
	"github.com/srikar298/incident-commander/internal/platform/logging"
)

var (
	version   = "dev"
	buildTime = "unknown"
	commitSHA = "unknown"
)

func main() {
	// 1. Load Configuration (Fail fast if missing/invalid)
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "configuration error: %v\n", err)
		os.Exit(1)
	}

	// 2. Initialize Structured Logger
	logger := logging.New(cfg.App.Env, cfg.App.LogLevel)
	logger.Info("starting incident commander (modular monolith)",
		"version", version,
		"env", cfg.App.Env,
		"port", cfg.App.Port,
	)

	// Here we will eventually wire the app: 
	// app := app.New(cfg, logger)

	logger.Info("configuration loaded successfully. ready for business logic modules.")
}
