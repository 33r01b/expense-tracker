package httpx

import (
	"33r01b/expense-tracker/internal/config"
	"33r01b/expense-tracker/internal/domain"
	"33r01b/expense-tracker/internal/security"
	"33r01b/expense-tracker/internal/security/auth"
	"33r01b/expense-tracker/internal/service"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
)

type accountRepoMock struct {
	saveFn       func(ctx context.Context, a *domain.Account) error
	getByUuidFn  func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error)
	getByEmailFn func(ctx context.Context, email string) (*domain.Account, error)
}

func (m *accountRepoMock) Save(ctx context.Context, a *domain.Account) error {
	if m.saveFn != nil {
		return m.saveFn(ctx, a)
	}
	return nil
}

func (m *accountRepoMock) GetByUuid(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, accountUuid)
	}
	return nil, nil
}

func (m *accountRepoMock) GetByEmail(ctx context.Context, email string) (*domain.Account, error) {
	if m.getByEmailFn != nil {
		return m.getByEmailFn(ctx, email)
	}
	return nil, nil
}

func newTestRouter(repo *accountRepoMock) (*config.Config, http.Handler) {
	cfg := &config.Config{
		Security: config.SecurityConfig{
			JWTSecretKey: "test-secret",
			JWTLifetime:  15 * time.Minute,
		},
		Api: config.ApiConfig{
			Port:           3000,
			HandlerTimeout: 30 * time.Second,
		},
	}

	var isShuttingDown atomic.Bool

	am := service.NewAccountManager(repo)
	sm := security.NewManager(&cfg.Security)

	return cfg, NewRouter(
		&cfg.Api,
		sm,
		NewAuthHandler(am, sm),
		NewAccountHandler(am, sm),
		NewMonitorHandler(&isShuttingDown),
	)
}

func makeAuthHeader(t *testing.T, cfg *config.Config, uid uuid.UUID) string {
	t.Helper()

	token, err := auth.NewJWT(&cfg.Security).GenerateToken(uid)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	return token.TokenType + " " + token.AccessToken
}

func TestAccountHandler_Create(t *testing.T) {
	t.Run("returns 200 and create account response", func(t *testing.T) {
		now := time.Date(2026, time.February, 23, 10, 0, 0, 0, time.UTC)
		uid := uuid.New()

		repo := &accountRepoMock{
			saveFn: func(ctx context.Context, a *domain.Account) error {
				a.Uuid = uid
				a.CreatedAt = now
				a.UpdatedAt = now
				return nil
			},
		}
		_, router := newTestRouter(repo)

		req := httptest.NewRequest(http.MethodPost, "/accounts/", strings.NewReader(`{
			"FirstName":"John",
			"LastName":"Doe",
			"Email":"john.doe@test.com",
			"Password":"securePassword123!"
		}`))
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
		}
		if got := rec.Header().Get("Content-Type"); got != "application/json" {
			t.Fatalf("Content-Type = %q, want %q", got, "application/json")
		}

		var envelope DataResponse[CreateAccountResponse]
		if err := json.NewDecoder(rec.Body).Decode(&envelope); err != nil {
			t.Fatalf("failed to decode response JSON: %v", err)
		}
		resp := envelope.Data

		if resp.Account.Uuid != uid.String() {
			t.Errorf("account.uuid = %q, want %q", resp.Account.Uuid, uid.String())
		}
		if resp.Account.FirstName != "John" {
			t.Errorf("account.first_name = %q, want %q", resp.Account.FirstName, "John")
		}
		if resp.Account.LastName != "Doe" {
			t.Errorf("account.last_name = %q, want %q", resp.Account.LastName, "Doe")
		}
		if resp.Account.Email != "john.doe@test.com" {
			t.Errorf("account.email = %q, want %q", resp.Account.Email, "john.doe@test.com")
		}
		if !resp.Account.CreatedAt.Equal(now) {
			t.Errorf("account.created_at = %v, want %v", resp.Account.CreatedAt, now)
		}
		if resp.Token.AccessToken == "" {
			t.Fatal("token.access_token is empty")
		}
		if resp.Token.TokenType != "Bearer" {
			t.Fatalf("token.token_type = %q, want %q", resp.Token.TokenType, "Bearer")
		}
		if resp.Token.Exp <= time.Now().Unix() {
			t.Fatalf("token.exp = %d, want future timestamp", resp.Token.Exp)
		}
	})

	t.Run("returns 400 for invalid JSON", func(t *testing.T) {
		repo := &accountRepoMock{}
		_, router := newTestRouter(repo)

		req := httptest.NewRequest(http.MethodPost, "/accounts/", strings.NewReader(`{"FirstName":"John"`))
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
		var errResp ErrorResponse
		if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
			t.Fatalf("failed to decode error response JSON: %v", err)
		}
		if errResp.Error.Message != "invalid json body" {
			t.Fatalf("error.message = %q, want %q", errResp.Error.Message, "invalid json body")
		}
	})

	t.Run("returns 500 when account manager fails", func(t *testing.T) {
		repo := &accountRepoMock{
			saveFn: func(ctx context.Context, a *domain.Account) error {
				return errors.New("db error")
			},
		}
		_, router := newTestRouter(repo)

		req := httptest.NewRequest(http.MethodPost, "/accounts/", strings.NewReader(`{
			"FirstName":"John",
			"LastName":"Doe",
			"Email":"john.doe@test.com",
			"Password":"securePassword123!"
		}`))
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
		var errResp ErrorResponse
		if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
			t.Fatalf("failed to decode error response JSON: %v", err)
		}
		if errResp.Error.Code != "internal" {
			t.Fatalf("error.code = %q, want %q", errResp.Error.Code, "internal")
		}
	})
}

func TestAccountHandler_Get(t *testing.T) {
	t.Run("returns 401 without authorization header", func(t *testing.T) {
		uid := uuid.New()
		repo := &accountRepoMock{
			getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
				t.Fatal("repo.GetByUuid should not be called without auth header")
				return nil, nil
			},
		}
		_, router := newTestRouter(repo)

		req := httptest.NewRequest(http.MethodGet, "/accounts/"+uid.String(), nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns 401 for invalid token", func(t *testing.T) {
		uid := uuid.New()
		repo := &accountRepoMock{
			getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
				t.Fatal("repo.GetByUuid should not be called with invalid token")
				return nil, nil
			},
		}
		_, router := newTestRouter(repo)

		req := httptest.NewRequest(http.MethodGet, "/accounts/"+uid.String(), nil)
		req.Header.Set("Authorization", "Bearer invalid.token.value")
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns 403 when token account uuid differs from url param", func(t *testing.T) {
		requestedUID := uuid.New()
		tokenUID := uuid.New()
		called := false

		repo := &accountRepoMock{
			getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
				called = true
				return nil, nil
			},
		}
		cfg, router := newTestRouter(repo)

		req := httptest.NewRequest(http.MethodGet, "/accounts/"+requestedUID.String(), nil)
		req.Header.Set("Authorization", makeAuthHeader(t, cfg, tokenUID))
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
		}
		if called {
			t.Fatal("repo.GetByUuid should not be called when token uuid differs from requested uuid")
		}
	})

	t.Run("returns 200 and account response", func(t *testing.T) {
		now := time.Date(2026, time.February, 23, 11, 0, 0, 0, time.UTC)
		uid := uuid.New()

		repo := &accountRepoMock{
			getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
				if accountUuid != uid {
					t.Fatalf("accountUuid = %v, want %v", accountUuid, uid)
				}
				return &domain.Account{
					Uuid:         uid,
					FirstName:    "John",
					LastName:     "Doe",
					Email:        "john.doe@test.com",
					PasswordHash: "hash",
					CreatedAt:    now,
					UpdatedAt:    now,
				}, nil
			},
		}
		cfg, router := newTestRouter(repo)

		req := httptest.NewRequest(http.MethodGet, "/accounts/"+uid.String(), nil)
		req.Header.Set("Authorization", makeAuthHeader(t, cfg, uid))
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if got := rec.Header().Get("Content-Type"); got != "application/json" {
			t.Fatalf("Content-Type = %q, want %q", got, "application/json")
		}

		var envelope DataResponse[AccountResponse]
		if err := json.NewDecoder(rec.Body).Decode(&envelope); err != nil {
			t.Fatalf("failed to decode response JSON: %v", err)
		}
		resp := envelope.Data

		if resp.Uuid != uid.String() {
			t.Errorf("uuid = %q, want %q", resp.Uuid, uid.String())
		}
		if resp.FirstName != "John" {
			t.Errorf("first_name = %q, want %q", resp.FirstName, "John")
		}
		if resp.LastName != "Doe" {
			t.Errorf("last_name = %q, want %q", resp.LastName, "Doe")
		}
		if resp.Email != "john.doe@test.com" {
			t.Errorf("email = %q, want %q", resp.Email, "john.doe@test.com")
		}
		if !resp.CreatedAt.Equal(now) {
			t.Errorf("created_at = %v, want %v", resp.CreatedAt, now)
		}
	})

	t.Run("returns 400 for invalid uuid with valid token", func(t *testing.T) {
		repo := &accountRepoMock{}
		cfg, router := newTestRouter(repo)

		req := httptest.NewRequest(http.MethodGet, "/accounts/not-a-uuid", nil)
		req.Header.Set("Authorization", makeAuthHeader(t, cfg, uuid.New()))
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
		var errResp ErrorResponse
		if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
			t.Fatalf("failed to decode error response JSON: %v", err)
		}
		if errResp.Error.Message != "invalid uuid" {
			t.Fatalf("error.message = %q, want %q", errResp.Error.Message, "invalid uuid")
		}
	})

	t.Run("returns 404 when account not found", func(t *testing.T) {
		uid := uuid.New()

		repo := &accountRepoMock{
			getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
				return nil, domain.NewAccountNotFoundErrorByUuid(accountUuid)
			},
		}
		cfg, router := newTestRouter(repo)

		req := httptest.NewRequest(http.MethodGet, "/accounts/"+uid.String(), nil)
		req.Header.Set("Authorization", makeAuthHeader(t, cfg, uid))
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("returns 500 when account manager fails", func(t *testing.T) {
		uid := uuid.New()

		repo := &accountRepoMock{
			getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
				return nil, errors.New("db error")
			},
		}
		cfg, router := newTestRouter(repo)

		req := httptest.NewRequest(http.MethodGet, "/accounts/"+uid.String(), nil)
		req.Header.Set("Authorization", makeAuthHeader(t, cfg, uid))
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
		var errResp ErrorResponse
		if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
			t.Fatalf("failed to decode error response JSON: %v", err)
		}
		if errResp.Error.Code != "internal" {
			t.Fatalf("error.code = %q, want %q", errResp.Error.Code, "internal")
		}
	})
}
