package httpx

import (
	"33r01b/expense-tracker/internal/config"
	"33r01b/expense-tracker/internal/domain"
	"33r01b/expense-tracker/internal/security"
	"33r01b/expense-tracker/internal/service"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
)

func newRouterForTest(t *testing.T, handlerTimeout time.Duration, repo *accountRepoMock, isShuttingDown *atomic.Bool) http.Handler {
	t.Helper()

	cfg := &config.Config{
		Security: config.SecurityConfig{
			JWTSecretKey: "test-secret",
			JWTLifetime:  15 * time.Minute,
		},
		Api: config.ApiConfig{
			Port:           3000,
			HandlerTimeout: handlerTimeout,
		},
	}

	sm := security.NewManager(&cfg.Security)
	am := service.NewAccountManager(repo, sm)
	cm := service.NewExpenseCategoryManager(&expenseCategoryRepoMock{}, repo)
	em := service.NewExpenseManager(&routerExpenseRepoMock{}, &expenseCategoryRepoMock{}, repo)
	validator := NewValidator()

	return NewRouter(
		&cfg.Api,
		sm,
		NewMonitorHandler(isShuttingDown),
		NewAuthHandler(am, sm, validator),
		NewAccountHandler(am, sm, validator),
		NewExpenseCategoryHandler(
			cm,
			validator,
		),
		NewExpenseHandler(em, am, cm, validator),
	)
}

type routerExpenseRepoMock struct{}

func (m *routerExpenseRepoMock) Save(ctx context.Context, expense *domain.Expense) error {
	return nil
}

func (m *routerExpenseRepoMock) GetByUuid(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
	return nil, nil
}

func (m *routerExpenseRepoMock) FindByFilter(ctx context.Context, filter service.ExpenseFilter, page service.Pagination) ([]domain.Expense, error) {
	return nil, nil
}

func (m *routerExpenseRepoMock) Delete(ctx context.Context, expenseUuid uuid.UUID) error {
	return nil
}

func TestNewRouter_MonitorHealth(t *testing.T) {
	t.Run("returns 200 when app is ready", func(t *testing.T) {
		var isShuttingDown atomic.Bool
		r := newRouterForTest(t, 50*time.Millisecond, &accountRepoMock{}, &isShuttingDown)

		req := httptest.NewRequest(http.MethodGet, "/monitor/health", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("returns 503 when app is shutting down", func(t *testing.T) {
		var isShuttingDown atomic.Bool
		isShuttingDown.Store(true)
		r := newRouterForTest(t, 50*time.Millisecond, &accountRepoMock{}, &isShuttingDown)

		req := httptest.NewRequest(http.MethodGet, "/monitor/health", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
		}
	})
}

func TestNewRouter_TimeoutMiddleware(t *testing.T) {
	timeout := 10 * time.Millisecond

	repo := &accountRepoMock{
		getByEmailFn: func(ctx context.Context, email string) (*domain.Account, error) {
			deadline, ok := ctx.Deadline()
			if !ok {
				t.Fatal("request context must have deadline from timeout middleware")
			}
			if time.Until(deadline) > 100*time.Millisecond {
				t.Fatalf("deadline is too far in future: %v", deadline)
			}

			select {
			case <-ctx.Done():
				if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
					t.Fatalf("ctx error = %v, want %v", ctx.Err(), context.DeadlineExceeded)
				}
				return nil, ctx.Err()
			case <-time.After(200 * time.Millisecond):
				t.Fatal("context was not canceled by timeout middleware")
				return nil, nil
			}
		},
	}

	var isShuttingDown atomic.Bool
	r := newRouterForTest(t, timeout, repo, &isShuttingDown)

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"john.doe@test.com","password":"secret"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	start := time.Now()
	r.ServeHTTP(rec, req)
	elapsed := time.Since(start)

	if elapsed > 100*time.Millisecond {
		t.Fatalf("request took too long: %v", elapsed)
	}

	if rec.Code != http.StatusInternalServerError && rec.Code != http.StatusGatewayTimeout {
		t.Fatalf("status = %d, want one of [%d, %d]", rec.Code, http.StatusInternalServerError, http.StatusGatewayTimeout)
	}
}
