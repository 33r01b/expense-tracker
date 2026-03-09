package app

import (
	"context"
	"errors"
	"github.com/33r01b/expense-tracker/internal/config"
	"github.com/33r01b/expense-tracker/internal/logger"
	"github.com/33r01b/expense-tracker/internal/platform/db"
	"github.com/33r01b/expense-tracker/internal/platform/httpserver"
	"github.com/33r01b/expense-tracker/internal/query"
	"github.com/33r01b/expense-tracker/internal/repository/postgres"
	"github.com/33r01b/expense-tracker/internal/security"
	"github.com/33r01b/expense-tracker/internal/transport/httpx"
	"github.com/33r01b/expense-tracker/internal/usecase"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	cfg              *config.Config
	server           server
	pool             *pgxpool.Pool
	cancelOngoingCtx context.CancelFunc
	isShuttingDown   atomic.Bool
}

type server interface {
	Run() error
	Shutdown(ctx context.Context) error
}

func New(cfg *config.Config) (*App, error) {
	ongoingCtx, cancelOngoingCtx := context.WithCancel(context.Background())

	pool, err := db.NewPostgresConnection(ongoingCtx, &cfg.DB)
	if err != nil {
		cancelOngoingCtx()
		return nil, err
	}

	securityManager := security.NewManager(&cfg.Security)
	accountRepo := postgres.NewAccountRepository(pool)
	categoryRepo := postgres.NewExpenseCategoryRepository(pool)
	expenseRepo := postgres.NewExpenseRepository(pool)
	validator := httpx.NewValidator()
	mainLogger := logger.New(cfg.App)

	a := &App{
		cfg:              cfg,
		pool:             pool,
		cancelOngoingCtx: cancelOngoingCtx,
	}

	r := httpx.NewRouter(
		&cfg.Api,
		mainLogger,
		securityManager,
		httpx.NewMonitorHandler(&a.isShuttingDown),
		httpx.NewAuthHandler(
			query.NewGetAccountByEmail(accountRepo),
			securityManager,
			validator,
		),
		httpx.NewAccountHandler(
			usecase.NewCreateAccount(accountRepo, securityManager),
			query.NewGetAccountByUuid(accountRepo),
			securityManager,
			validator,
		),
		httpx.NewExpenseCategoryHandler(
			usecase.NewCreateExpenseCategory(categoryRepo, accountRepo),
			usecase.NewUpdateExpenseCategory(categoryRepo, categoryRepo),
			usecase.NewDeleteExpenseCategory(categoryRepo, categoryRepo),
			query.NewGetExpenseCategoryByUuid(categoryRepo),
			query.NewFindExpenseCategoryByAccount(categoryRepo),
			validator,
		),
		httpx.NewExpenseHandler(
			usecase.NewCreateExpense(expenseRepo, categoryRepo, accountRepo),
			usecase.NewUpdateExpense(expenseRepo, expenseRepo, categoryRepo),
			usecase.NewDeleteExpense(expenseRepo, expenseRepo),
			query.NewGetExpenseByUuid(expenseRepo),
			query.NewFindExpenseByFilter(expenseRepo),
			validator,
		),
	)

	a.server = httpserver.New(ongoingCtx, &cfg.Api, r)

	return a, nil
}

func (a *App) Run() error {
	err := a.server.Run()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}

func (a *App) BeginShutdown() {
	a.isShuttingDown.Store(true)

	log.Println("Waiting for readiness check propagation before graceful shutdown.")
	time.Sleep(a.cfg.App.ReadinessDrainDelay)
	log.Println("Readiness check propagated, now waiting for ongoing requests to finish.")
}

func (a *App) Shutdown() error {
	shutdownCtx, cancelShutdownCtx := context.WithTimeout(context.Background(), a.cfg.App.ShutdownPeriod)
	defer cancelShutdownCtx()

	shutdownErrCh := make(chan error, 1)
	go func() {
		shutdownErrCh <- a.server.Shutdown(shutdownCtx)
	}()

	select {
	case err := <-shutdownErrCh:
		a.cancelOngoingCtx()
		if err != nil {
			log.Printf("Server shutdown finished with error: %v", err)
		}
		return err
	case <-shutdownCtx.Done():
		log.Println("Graceful shutdown timeout reached, forcing ongoing operations cancellation.")
		a.cancelOngoingCtx()

		select {
		case err := <-shutdownErrCh:
			if err != nil {
				log.Printf("Server shutdown finished with error after forced cancellation: %v", err)
			} else {
				log.Println("Server shut down after forced cancellation.")
			}
			return err
		case <-time.After(a.cfg.App.ShutdownHardPeriod):
			log.Printf("Forced shutdown window elapsed (%s). Exiting.", a.cfg.App.ShutdownHardPeriod)
			return nil
		}
	}
}

func (a *App) Close() {
	if a.pool != nil {
		a.pool.Close()
	}
}
