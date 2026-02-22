package bootstrap

import (
	"33r01b/expense-tracker/internal/config"
	"time"
)

func Bootstrap(cfg *config.Config) error {
	err := setAppTimezone(cfg.App.TZ)
	if err != nil {
		return err
	}

	return nil
}

func setAppTimezone(tz string) error {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return err
	}

	time.Local = loc

	return nil
}
