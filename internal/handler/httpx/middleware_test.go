package httpx

import (
	"33r01b/expense-tracker/internal/config"
	"33r01b/expense-tracker/internal/security"
	"33r01b/expense-tracker/internal/security/auth"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
)

func newTestSecurityManager(t *testing.T) *security.Manager {
	t.Helper()

	return security.NewManager(&config.SecurityConfig{
		JWTSecretKey: "test-secret",
		JWTLifetime:  15 * time.Minute,
	})
}

func TestAuthMiddleware(t *testing.T) {
	t.Run("returns 401 when authorization header is missing", func(t *testing.T) {
		sm := newTestSecurityManager(t)
		nextCalled := false

		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			nextCalled = true
			w.WriteHeader(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/accounts/1", nil)
		rec := httptest.NewRecorder()

		AuthMiddleware(sm)(next).ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
		if nextCalled {
			t.Fatal("next handler should not be called")
		}
		var errResp ErrorResponse
		if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
			t.Fatalf("failed to decode error response JSON: %v", err)
		}
		if errResp.Error.Message != "Authorization header not provided" {
			t.Fatalf("error.message = %q, want %q", errResp.Error.Message, "Authorization header not provided")
		}
	})

	t.Run("returns 401 when token is invalid", func(t *testing.T) {
		sm := newTestSecurityManager(t)
		nextCalled := false

		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			nextCalled = true
			w.WriteHeader(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/accounts/1", nil)
		req.Header.Set("Authorization", "Bearer invalid.token")
		rec := httptest.NewRecorder()

		AuthMiddleware(sm)(next).ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
		if nextCalled {
			t.Fatal("next handler should not be called")
		}
		var errResp ErrorResponse
		if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
			t.Fatalf("failed to decode error response JSON: %v", err)
		}
		if errResp.Error.Message != "Invalid token" {
			t.Fatalf("error.message = %q, want %q", errResp.Error.Message, "Invalid token")
		}
	})

	t.Run("adds account uuid to context and calls next handler", func(t *testing.T) {
		sm := newTestSecurityManager(t)
		accountUUID := uuid.New()

		token, err := sm.GenerateToken(accountUUID)
		if err != nil {
			t.Fatalf("GenerateToken() error = %v", err)
		}

		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotUUID, ok := r.Context().Value(auth.AccountUuidContextKey).(uuid.UUID)
			if !ok {
				t.Fatal("account uuid is not set in request context")
			}
			if gotUUID != accountUUID {
				t.Fatalf("context account uuid = %v, want %v", gotUUID, accountUUID)
			}

			w.WriteHeader(http.StatusNoContent)
		})

		req := httptest.NewRequest(http.MethodGet, "/accounts/"+accountUUID.String(), nil)
		req.Header.Set("Authorization", token.TokenType+" "+token.AccessToken)
		rec := httptest.NewRecorder()

		AuthMiddleware(sm)(next).ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
		}
	})
}
