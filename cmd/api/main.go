package main

import (
	"33r01b/expense-tracker/internal/config"
	"33r01b/expense-tracker/internal/handler/http"
	"log"
	"time"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	setupRuntime(cfg)

	r := http.NewRouter(&cfg.App)
	if err = r.Run(); err != nil {
		log.Fatalf("failed to run http server: %v", err)
	}
}

func setupRuntime(cfg *config.Config) {
	setAppTimezone(cfg.App.TZ)
}

func setAppTimezone(tz string) {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		log.Fatalf("failed to set timezone: %v", err)
	}
	time.Local = loc
}
