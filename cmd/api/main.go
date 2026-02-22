package main

import (
	"33r01b/expense-tracker/internal/bootstrap"
	"33r01b/expense-tracker/internal/config"
	"33r01b/expense-tracker/internal/handler/http"
	"33r01b/expense-tracker/internal/platform/db"
	"33r01b/expense-tracker/internal/platform/httpserver"
	"context"
	"log"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	err = bootstrap.Bootstrap(cfg)
	if err != nil {
		log.Fatalf("failed to bootstrap app: %v", err)
	}

	conn, err := db.NewPostgresConnection(context.Background(), &cfg.DB)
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
