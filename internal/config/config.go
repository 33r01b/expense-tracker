package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	App      AppConfig
	Api      ApiConfig
	DB       DatabaseConfig
	Security SecurityConfig
}

type AppConfig struct {
	Env string `env:"APP_ENV" env-default:"dev"` // dev|prod|test
	TZ  string `env:"APP_TZ" env-default:"UTC"`
}

type ApiConfig struct {
	Port           int           `env:"API_PORT" env-default:"3000"`
	RequestTimeout time.Duration `env:"API_REQUEST_TIMEOUT" env-default:"30s"`
}

type DatabaseConfig struct {
	Port     int    `env:"DB_PORT" env-default:"5432"`
	Host     string `env:"DB_HOST" env-default:"localhost"`
	Name     string `env:"DB_NAME" env-default:"expense_tracker"`
	User     string `env:"DB_USER" env-default:"app"`
	Password string `env:"DB_PASSWORD"`
	SSLMode  string `env:"DB_SSLMODE" env-default:"disable"`
}

type SecurityConfig struct {
	JWTSecretKey string        `env:"SECURITY_JWT_SECRET_KEY"`
	JWTLifetime  time.Duration `env:"SECURITY_JWT_LIFETIME" env-default:"180m"`
}

func Load() (*Config, error) {
	var cfg Config

	path := os.Getenv("CONFIG_PATH")
	if path != "" {
		if err := cleanenv.ReadConfig(path, &cfg); err != nil {
			return nil, fmt.Errorf("read config file %q: %w", path, err)
		}
	} else if fileExists(".env") {
		if err := cleanenv.ReadConfig(".env", &cfg); err != nil {
			return nil, fmt.Errorf("read config file %q: %w", ".env", err)
		}
	} else {
		if err := cleanenv.ReadEnv(&cfg); err != nil {
			return nil, fmt.Errorf("read env: %w", err)
		}
	}

	if err := validate(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
func validate(cfg *Config) error {
	switch cfg.App.Env {
	case "dev", "prod", "test":
	default:
		return fmt.Errorf("APP_ENV must be dev|prod|test, got %q", cfg.App.Env)
	}

	if cfg.DB.Port <= 0 || cfg.DB.Port > 65535 {
		return fmt.Errorf("DB_PORT must be 1..65535, got %d", cfg.DB.Port)
	}

	if cfg.DB.Password == "" {
		return errors.New("DB_PASSWORD is required")
	}

	if cfg.Security.JWTSecretKey == "" {
		return errors.New("SECURITY_JWT_SECRET_KEY is required")
	}

	return nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
