package main

import (
	"33r01b/expense-tracker/internal/bootstrap"
	"33r01b/expense-tracker/internal/handler/http"
	"33r01b/expense-tracker/internal/platform/db"
	"33r01b/expense-tracker/internal/platform/httpserver"
	"33r01b/expense-tracker/internal/repository/postgres"
	"33r01b/expense-tracker/internal/security"
	"33r01b/expense-tracker/internal/service"
	"context"
	"log"
)

func main() {
	//ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	//defer stop()

	ctx := context.Background()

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
	securityManager := security.NewManager(&cfg.Security)

	r := http.NewRouter(
		&cfg.Api,
		securityManager,
		http.NewAuthHandler(accountManager, securityManager),
		http.NewAccountHandler(accountManager, securityManager),
	)

	s := httpserver.New(&cfg.Api, r)
	if err = s.Run(ctx); err != nil {
		log.Fatalf("failed to run http server: %v", err)
	}
}
