package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/33r01b/expense-tracker/internal/config"
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/query"
	"github.com/33r01b/expense-tracker/internal/security"
	"github.com/33r01b/expense-tracker/internal/security/password"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

type authAccountRepoMock struct {
	getByEmailFn func(ctx context.Context, email string) (*domain.Account, error)
}

func (m *authAccountRepoMock) Save(ctx context.Context, a domain.Account) error {
	return nil
}

func (m *authAccountRepoMock) GetByUuid(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
	return nil, nil
}

func (m *authAccountRepoMock) GetByEmail(ctx context.Context, email string) (*domain.Account, error) {
	if m.getByEmailFn != nil {
		return m.getByEmailFn(ctx, email)
	}
	return nil, nil
}

func newTestAuthHandler(repo *authAccountRepoMock) *AuthHandler {
	cfg := &config.SecurityConfig{
		JWTSecretKey: "test-secret",
		JWTLifetime:  15 * time.Minute,
	}
	sm := security.NewManager(cfg)
	return NewAuthHandler(query.NewGetAccountByEmail(repo), sm, NewValidator())
}

func TestAuthHandler_Login(t *testing.T) {
	t.Run("returns 200 and token response", func(t *testing.T) {
		passHash, err := password.Hash("securePassword123!")
		if err != nil {
			t.Fatalf("password.Hash() error = %v", err)
		}

		repo := &authAccountRepoMock{
			getByEmailFn: func(ctx context.Context, email string) (*domain.Account, error) {
				return &domain.Account{
					Uuid:         uuid.New(),
					Email:        email,
					PasswordHash: passHash,
				}, nil
			},
		}
		handler := newTestAuthHandler(repo)

		req := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{
			"email":"john.doe@test.com",
			"password":"securePassword123!"
		}`))
		rec := httptest.NewRecorder()

		handler.Login(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if got := rec.Header().Get("Content-Type"); got != "application/json" {
			t.Fatalf("Content-Type = %q, want %q", got, "application/json")
		}

		var envelope DataResponse[AuthTokenResponse]
		if err := json.NewDecoder(rec.Body).Decode(&envelope); err != nil {
			t.Fatalf("failed to decode response JSON: %v", err)
		}
		resp := envelope.Data
		if resp.AccessToken == "" {
			t.Fatal("access_token is empty")
		}
		if resp.TokenType != "Bearer" {
			t.Fatalf("token_type = %q, want %q", resp.TokenType, "Bearer")
		}
		if resp.Exp <= time.Now().Unix() {
			t.Fatalf("exp = %d, want future timestamp", resp.Exp)
		}
	})

	t.Run("normalizes email to lowercase before lookup", func(t *testing.T) {
		passHash, err := password.Hash("securePassword123!")
		if err != nil {
			t.Fatalf("password.Hash() error = %v", err)
		}

		repo := &authAccountRepoMock{
			getByEmailFn: func(ctx context.Context, email string) (*domain.Account, error) {
				if email != "john.doe@test.com" {
					t.Fatalf("email = %q, want %q", email, "john.doe@test.com")
				}
				return &domain.Account{
					Uuid:         uuid.New(),
					Email:        email,
					PasswordHash: passHash,
				}, nil
			},
		}
		handler := newTestAuthHandler(repo)

		req := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{
			"email":"  John.Doe@TEST.com  ",
			"password":"securePassword123!"
		}`))
		rec := httptest.NewRecorder()

		handler.Login(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("returns 400 for invalid JSON", func(t *testing.T) {
		handler := newTestAuthHandler(&authAccountRepoMock{})

		req := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{"email":"john.doe@test.com"`))
		rec := httptest.NewRecorder()

		handler.Login(rec, req)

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

	t.Run("returns 400 when email is invalid", func(t *testing.T) {
		repoCalled := false
		repo := &authAccountRepoMock{
			getByEmailFn: func(ctx context.Context, email string) (*domain.Account, error) {
				repoCalled = true
				return nil, nil
			},
		}
		handler := newTestAuthHandler(repo)

		req := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{
			"email":"not-an-email",
			"password":"securePassword123!"
		}`))
		rec := httptest.NewRecorder()

		handler.Login(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
		if repoCalled {
			t.Fatal("repo.GetByEmail should not be called for invalid request")
		}

		var errResp ErrorResponse
		if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
			t.Fatalf("failed to decode error response JSON: %v", err)
		}
		if errResp.Error.Message != "email is invalid" {
			t.Fatalf("error.message = %q, want %q", errResp.Error.Message, "email is invalid")
		}
	})

	t.Run("returns 401 when account not found", func(t *testing.T) {
		repo := &authAccountRepoMock{
			getByEmailFn: func(ctx context.Context, email string) (*domain.Account, error) {
				return nil, domain.NewAccountNotFoundErrorByEmail(email)
			},
		}
		handler := newTestAuthHandler(repo)

		req := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{
			"email":"missing@test.com",
			"password":"securePassword123!"
		}`))
		rec := httptest.NewRecorder()

		handler.Login(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns 500 when account manager fails", func(t *testing.T) {
		repo := &authAccountRepoMock{
			getByEmailFn: func(ctx context.Context, email string) (*domain.Account, error) {
				return nil, errors.New("db error")
			},
		}
		handler := newTestAuthHandler(repo)

		req := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{
			"email":"john.doe@test.com",
			"password":"securePassword123!"
		}`))
		rec := httptest.NewRecorder()

		handler.Login(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})

	t.Run("returns 401 for incorrect password", func(t *testing.T) {
		passHash, err := password.Hash("correct-password")
		if err != nil {
			t.Fatalf("password.Hash() error = %v", err)
		}

		repo := &authAccountRepoMock{
			getByEmailFn: func(ctx context.Context, email string) (*domain.Account, error) {
				return &domain.Account{
					Uuid:         uuid.New(),
					Email:        email,
					PasswordHash: passHash,
				}, nil
			},
		}
		handler := newTestAuthHandler(repo)

		req := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{
			"email":"john.doe@test.com",
			"password":"wrong-password"
		}`))
		rec := httptest.NewRecorder()

		handler.Login(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})
}
