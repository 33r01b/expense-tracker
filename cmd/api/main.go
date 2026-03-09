package main

import (
	"context"
	"github.com/33r01b/expense-tracker/internal/app"
	"github.com/33r01b/expense-tracker/internal/bootstrap"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	mainCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := bootstrap.Bootstrap()
	if err != nil {
		log.Fatalf("failed to bootstrap app: %v", err)
	}

	a, err := app.New(cfg)
	if err != nil {
		log.Fatalf("failed to initialize app: %v", err)
	}
	defer a.Close()

	go func() {
		if err := a.Run(); err != nil {
			log.Fatalf("failed to run http server: %v", err)
		}
	}()

	<-mainCtx.Done()
	log.Println("Received shutdown signal, shutting down.")

	a.BeginShutdown()
	if err := a.Shutdown(); err != nil {
		log.Printf("failed to shutdown server gracefully: %v", err)
		a.Close()
		os.Exit(1)
	}

	log.Println("Server shut down gracefully.")
}
