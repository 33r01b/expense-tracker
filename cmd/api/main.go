package main

import (
	"33r01b/expense-tracker/internal/config"
	"fmt"
	"log"
	"time"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	setAppTimezone(&cfg.App)

	fmt.Println(cfg.App.Env)
}

func setAppTimezone(cfg *config.AppConfig) {
	loc, err := time.LoadLocation(cfg.TZ)
	if err != nil {
		log.Fatalf("failed to set timezone: %v", err)
	}
	time.Local = loc
}
