package httpx

import (
	"context"
	"errors"
	"github.com/33r01b/expense-tracker/internal/config"
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/query"
	"github.com/33r01b/expense-tracker/internal/security"
	"github.com/33r01b/expense-tracker/internal/usecase"
	"io"
	"log/slog"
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
	cau := usecase.NewCreateAccount(repo, sm)
	gae := query.NewGetAccountByEmail(repo)
	gaq := query.NewGetAccountByUuid(repo)
	categoryRepo := &expenseCategoryRepoMock{}
	cec := usecase.NewCreateExpenseCategory(categoryRepo, repo)
	uec := usecase.NewUpdateExpenseCategory(categoryRepo, categoryRepo)
	dec := usecase.NewDeleteExpenseCategory(categoryRepo, categoryRepo)
	gecq := query.NewGetExpenseCategoryByUuid(categoryRepo)
	lecaq := query.NewFindExpenseCategoryByAccount(categoryRepo)
	expenseRepo := &routerExpenseRepoMock{}
	ce := usecase.NewCreateExpense(expenseRepo, categoryRepo, repo)
	ue := usecase.NewUpdateExpense(expenseRepo, expenseRepo, categoryRepo)
	de := usecase.NewDeleteExpense(expenseRepo, expenseRepo)
	ge := query.NewGetExpenseByUuid(expenseRepo)
	lfe := query.NewFindExpenseByFilter(expenseRepo)
	validator := NewValidator()
	testLogger := slog.New(slog.NewTextHandler(io.Discard, nil))

	return NewRouter(
		&cfg.Api,
		testLogger,
		sm,
		NewMonitorHandler(isShuttingDown),
		NewAuthHandler(gae, sm, validator),
		NewAccountHandler(cau, gaq, sm, validator),
		NewExpenseCategoryHandler(
			cec,
			uec,
			dec,
			gecq,
			lecaq,
			validator,
		),
		NewExpenseHandler(ce, ue, de, ge, lfe, validator),
	)
}

type routerExpenseRepoMock struct{}

func (m *routerExpenseRepoMock) Save(ctx context.Context, expense *domain.Expense) error {
	return nil
}

func (m *routerExpenseRepoMock) Update(ctx context.Context, expense *domain.Expense) error {
	return nil
}

func (m *routerExpenseRepoMock) GetByUuid(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
	return nil, nil
}

func (m *routerExpenseRepoMock) FindByFilter(ctx context.Context, filter query.ExpenseFilter, page query.Pagination) ([]domain.Expense, error) {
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

func TestNewRouter_ExpenseUpdateRouteRegistered(t *testing.T) {
	var isShuttingDown atomic.Bool
	r := newRouterForTest(t, 50*time.Millisecond, &accountRepoMock{}, &isShuttingDown)

	req := httptest.NewRequest(http.MethodPatch, "/expense/"+uuid.NewString(), strings.NewReader(`{"name":"Lunch"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d (route should be matched and protected by auth middleware)", rec.Code, http.StatusUnauthorized)
	}
}
