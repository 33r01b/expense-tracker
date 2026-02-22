package main

import (
	"33r01b/expense-tracker/internal/config"
	"33r01b/expense-tracker/internal/handler/http"
	"33r01b/expense-tracker/internal/platform/httpserver"
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	setupRuntime(cfg)

	conn, err := newDbConnection(context.Background(), &cfg.DB)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer conn.Close(context.Background())

	r := http.NewRouter(context.TODO())

	s := httpserver.New(&cfg.App, r)
	if err = s.Run(); err != nil {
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

func newDbConnection(ctx context.Context, cfg *config.DatabaseConfig) (*pgx.Conn, error) {
	databaseUrl := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Name,
		cfg.SSLMode,
	)

	return pgx.Connect(ctx, databaseUrl)
}
