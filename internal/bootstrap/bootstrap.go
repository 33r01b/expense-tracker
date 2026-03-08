package bootstrap

import (
	"33r01b/expense-tracker/internal/config"
	"log"
)

func Bootstrap() (*config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	return cfg, nil
}
