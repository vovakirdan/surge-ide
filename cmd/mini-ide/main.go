package main

import (
	"surge-ide/internal/app"
	"surge-ide/internal/config"
	"surge-ide/internal/logging"
)

func main() {
	// Structured logging with zerolog
	lg := logging.New()

	// load config
	cfg, cfgPath, err := config.LoadOrCreate("")
	if err != nil {
		lg.WithError(err).Fatal("Failed to load config")
	}
	lg.Info("using config: " + cfgPath)

	a, err := app.NewApp(lg, cfg, cfgPath)
	if err != nil {
		lg.WithError(err).Fatal("Failed to initialize app")
	}
	if err := a.Run(); err != nil {
		lg.WithError(err).Fatal("Failed to run app")
	}
}
