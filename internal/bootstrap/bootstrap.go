package bootstrap

import (
	"github.com/33r01b/expense-tracker/internal/config"
)

func Bootstrap() (*config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	return cfg, nil
}
