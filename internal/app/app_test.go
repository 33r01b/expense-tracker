package app

import (
	"context"
	"errors"
	"github.com/33r01b/expense-tracker/internal/config"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

type mockServer struct {
	runErr      error
	shutdownFn  func(ctx context.Context) error
	shutdownErr error
}

func (m *mockServer) Run() error {
	return m.runErr
}

func (m *mockServer) Shutdown(ctx context.Context) error {
	if m.shutdownFn != nil {
		return m.shutdownFn(ctx)
	}
	return m.shutdownErr
}

func newTestApp(s server, cancel context.CancelFunc, readiness, shutdown, hard time.Duration) *App {
	return &App{
		cfg: &config.Config{
			App: config.AppConfig{
				ReadinessDrainDelay: readiness,
				ShutdownPeriod:      shutdown,
				ShutdownHardPeriod:  hard,
			},
		},
		server:           s,
		cancelOngoingCtx: cancel,
	}
}

func TestAppRun(t *testing.T) {
	t.Run("returns nil for http err server closed", func(t *testing.T) {
		a := newTestApp(&mockServer{runErr: http.ErrServerClosed}, func() {}, 0, 0, 0)

		if err := a.Run(); err != nil {
			t.Fatalf("Run() error = %v, want nil", err)
		}
	})

	t.Run("returns original error", func(t *testing.T) {
		wantErr := errors.New("listen failed")
		a := newTestApp(&mockServer{runErr: wantErr}, func() {}, 0, 0, 0)

		err := a.Run()
		if !errors.Is(err, wantErr) {
			t.Fatalf("Run() error = %v, want %v", err, wantErr)
		}
	})
}

func TestAppBeginShutdown(t *testing.T) {
	const delay = 20 * time.Millisecond
	a := newTestApp(&mockServer{}, func() {}, delay, 0, 0)

	start := time.Now()
	a.BeginShutdown()
	elapsed := time.Since(start)

	if !a.isShuttingDown.Load() {
		t.Fatal("isShuttingDown must be true after BeginShutdown")
	}
	if elapsed < delay {
		t.Fatalf("BeginShutdown() elapsed = %v, want >= %v", elapsed, delay)
	}
}

func TestAppShutdown(t *testing.T) {
	t.Run("graceful shutdown calls stop and returns nil", func(t *testing.T) {
		var stopCalled atomic.Bool
		a := newTestApp(
			&mockServer{shutdownErr: nil},
			func() { stopCalled.Store(true) },
			0,
			100*time.Millisecond,
			20*time.Millisecond,
		)

		if err := a.Shutdown(); err != nil {
			t.Fatalf("Shutdown() error = %v, want nil", err)
		}
		if !stopCalled.Load() {
			t.Fatal("cancelOngoingCtx must be called")
		}
	})

	t.Run("graceful shutdown returns server error and calls stop", func(t *testing.T) {
		var stopCalled atomic.Bool
		wantErr := errors.New("shutdown failed")
		a := newTestApp(
			&mockServer{shutdownErr: wantErr},
			func() { stopCalled.Store(true) },
			0,
			100*time.Millisecond,
			20*time.Millisecond,
		)

		err := a.Shutdown()
		if !errors.Is(err, wantErr) {
			t.Fatalf("Shutdown() error = %v, want %v", err, wantErr)
		}
		if !stopCalled.Load() {
			t.Fatal("cancelOngoingCtx must be called")
		}
	})

	t.Run("timeout path returns nil after hard period and calls stop", func(t *testing.T) {
		var stopCalled atomic.Bool
		a := newTestApp(
			&mockServer{
				shutdownFn: func(ctx context.Context) error {
					<-ctx.Done()
					time.Sleep(200 * time.Millisecond)
					return ctx.Err()
				},
			},
			func() { stopCalled.Store(true) },
			0,
			15*time.Millisecond,
			20*time.Millisecond,
		)

		start := time.Now()
		if err := a.Shutdown(); err != nil {
			t.Fatalf("Shutdown() error = %v, want nil", err)
		}
		elapsed := time.Since(start)

		if !stopCalled.Load() {
			t.Fatal("cancelOngoingCtx must be called")
		}
		if elapsed < 35*time.Millisecond {
			t.Fatalf("Shutdown() elapsed = %v, want >= %v", elapsed, 35*time.Millisecond)
		}
	})
}
