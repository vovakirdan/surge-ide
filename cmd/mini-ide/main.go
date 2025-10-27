package main

import (
	"surge-ide/internal/app"
	"surge-ide/internal/logging"
)

func main() {
	// Structured logging with zerolog
	lg := logging.New()

	a, err := app.NewApp(lg)
	if err != nil {
		lg.WithError(err).Fatal("Failed to initialize app")
	}
	if err := a.Run(); err != nil {
		lg.WithError(err).Fatal("Failed to run app")
	}
}
