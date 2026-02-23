package main

import (
	"33r01b/expense-tracker/internal/bootstrap"
	"33r01b/expense-tracker/internal/handler/http"
	"33r01b/expense-tracker/internal/platform/db"
	"33r01b/expense-tracker/internal/platform/httpserver"
	"33r01b/expense-tracker/internal/repository/postgres"
	"33r01b/expense-tracker/internal/service"
	"context"
	"log"
	"os"
	"os/signal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	cfg, err := bootstrap.Bootstrap()
	if err != nil {
		log.Fatalf("failed to bootstrap app: %v", err)
	}

	pool, err := db.NewPostgresConnection(ctx, &cfg.DB)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer pool.Close()

	accountRepo := postgres.NewAccountRepository(pool)
	accountManager := service.NewAccountManager(accountRepo)

	r := http.NewRouter(
		http.NewAccountHandler(accountManager),
	)

	s := httpserver.New(&cfg.App, r)
	if err = s.Run(ctx); err != nil {
		log.Fatalf("failed to run http server: %v", err)
	}
}
