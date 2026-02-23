package bootstrap

import (
	"33r01b/expense-tracker/internal/config"
	"log"
	"time"
)

func Bootstrap() (*config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	err = setAppTimezone(cfg.App.TZ)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

func setAppTimezone(tz string) error {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return err
	}

	time.Local = loc

	return nil
}
