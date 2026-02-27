package main

import (
	"33r01b/expense-tracker/internal/bootstrap"
	"33r01b/expense-tracker/internal/handler/httpx"
	"33r01b/expense-tracker/internal/platform/db"
	"33r01b/expense-tracker/internal/platform/httpserver"
	"33r01b/expense-tracker/internal/repository/postgres"
	"33r01b/expense-tracker/internal/security"
	"33r01b/expense-tracker/internal/service"
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"
)

func main() {
	mainCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ongoingCtx, stopOngoingGracefully := context.WithCancel(context.Background())

	cfg, err := bootstrap.Bootstrap()
	if err != nil {
		log.Fatalf("failed to bootstrap app: %v", err)
	}

	pool, err := db.NewPostgresConnection(ongoingCtx, &cfg.DB)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer pool.Close()

	accountRepo := postgres.NewAccountRepository(pool)
	accountManager := service.NewAccountManager(accountRepo)
	securityManager := security.NewManager(&cfg.Security)

	var isShuttingDown atomic.Bool

	r := httpx.NewRouter(
		&cfg.Api,
		securityManager,
		httpx.NewAuthHandler(accountManager, securityManager),
		httpx.NewAccountHandler(accountManager, securityManager),
		httpx.NewMonitorHandler(&isShuttingDown),
	)

	s := httpserver.New(ongoingCtx, &cfg.Api, r)

	go func() {
		if err := s.Run(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("failed to run http server: %v", err)
		}
	}()

	<-mainCtx.Done()

	isShuttingDown.Store(true)
	log.Println("Received shutdown signal, shutting down.")

	// Give time for a readiness check to propagate
	time.Sleep(cfg.App.ReadinessDrainDelay)
	log.Println("Readiness check propagated, now waiting for ongoing requests to finish.")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.App.ShutdownPeriod)
	defer cancel()

	shutdownErrCh := make(chan error, 1)
	go func() {
		shutdownErrCh <- s.Shutdown(shutdownCtx)
	}()

	select {
	case err = <-shutdownErrCh:
		stopOngoingGracefully()
		if err != nil {
			log.Printf("Server shutdown finished with error: %v", err)
			return
		}
		log.Println("Server shut down gracefully.")
	case <-shutdownCtx.Done():
		log.Println("Graceful shutdown timeout reached, forcing ongoing operations cancellation.")
		stopOngoingGracefully()

		select {
		case err = <-shutdownErrCh:
			if err != nil {
				log.Printf("Server shutdown finished with error after forced cancellation: %v", err)
			} else {
				log.Println("Server shut down after forced cancellation.")
			}
		case <-time.After(cfg.App.ShutdownHardPeriod):
			log.Printf("Forced shutdown window elapsed (%s). Exiting.", cfg.App.ShutdownHardPeriod)
		}
	}
}
