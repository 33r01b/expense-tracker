package http

import (
	"33r01b/expense-tracker/internal/domain"
	"33r01b/expense-tracker/internal/service"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

type accountRepoMock struct {
	saveFn func(ctx context.Context, a *domain.Account) error
	getFn  func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error)
}

func (m *accountRepoMock) Save(ctx context.Context, a *domain.Account) error {
	if m.saveFn != nil {
		return m.saveFn(ctx, a)
	}
	return nil
}

func (m *accountRepoMock) Get(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
	if m.getFn != nil {
		return m.getFn(ctx, accountUuid)
	}

	return nil, nil
}

func TestAccountHandler_Create(t *testing.T) {
	t.Run("returns 201 and account response", func(t *testing.T) {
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
		handler := NewAccountHandler(service.NewAccountManager(repo))

		req := httptest.NewRequest(http.MethodPost, "/accounts/", strings.NewReader(`{
			"FirstName":"John",
			"LastName":"Doe",
			"Email":"john.doe@test.com",
			"Password":"securePassword123!"
		}`))
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
		}
		if got := rec.Header().Get("Content-Type"); got != "application/json" {
			t.Fatalf("Content-Type = %q, want %q", got, "application/json")
		}

		var resp AccountResponse
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("failed to decode response JSON: %v", err)
		}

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

	t.Run("returns 400 for invalid JSON", func(t *testing.T) {
		repo := &accountRepoMock{}
		handler := NewAccountHandler(service.NewAccountManager(repo))

		req := httptest.NewRequest(http.MethodPost, "/accounts/", strings.NewReader(`{"FirstName":"John"`))
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
		if body := rec.Body.String(); !strings.Contains(body, "invalid json body") {
			t.Fatalf("body = %q, want to contain %q", body, "invalid json body")
		}
	})

	t.Run("returns 500 when account manager fails", func(t *testing.T) {
		repo := &accountRepoMock{
			saveFn: func(ctx context.Context, a *domain.Account) error {
				return errors.New("db error")
			},
		}
		handler := NewAccountHandler(service.NewAccountManager(repo))

		req := httptest.NewRequest(http.MethodPost, "/accounts/", strings.NewReader(`{
			"FirstName":"John",
			"LastName":"Doe",
			"Email":"john.doe@test.com",
			"Password":"securePassword123!"
		}`))
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
		if body := rec.Body.String(); !strings.Contains(body, http.StatusText(http.StatusInternalServerError)) {
			t.Fatalf("body = %q, want to contain %q", body, http.StatusText(http.StatusInternalServerError))
		}
	})
}

func TestAccountHandler_Get(t *testing.T) {
	t.Run("returns 200 and account response", func(t *testing.T) {
		now := time.Date(2026, time.February, 23, 11, 0, 0, 0, time.UTC)
		uid := uuid.New()

		repo := &accountRepoMock{
			getFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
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
		handler := NewAccountHandler(service.NewAccountManager(repo))

		req := httptest.NewRequest(http.MethodGet, "/accounts/"+uid.String(), nil)
		req = withURLParam(req, "accountUuid", uid.String())
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if got := rec.Header().Get("Content-Type"); got != "application/json" {
			t.Fatalf("Content-Type = %q, want %q", got, "application/json")
		}

		var resp AccountResponse
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("failed to decode response JSON: %v", err)
		}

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

	t.Run("returns 400 for invalid uuid", func(t *testing.T) {
		repo := &accountRepoMock{}
		handler := NewAccountHandler(service.NewAccountManager(repo))

		req := httptest.NewRequest(http.MethodGet, "/accounts/not-a-uuid", nil)
		req = withURLParam(req, "accountUuid", "not-a-uuid")
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
		if body := rec.Body.String(); !strings.Contains(body, "invalid uuid") {
			t.Fatalf("body = %q, want to contain %q", body, "invalid uuid")
		}
	})

	t.Run("returns 404 when account not found", func(t *testing.T) {
		uid := uuid.New()

		repo := &accountRepoMock{
			getFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
				return nil, domain.NewAccountNotFoundErrorByUuid(accountUuid)
			},
		}
		handler := NewAccountHandler(service.NewAccountManager(repo))

		req := httptest.NewRequest(http.MethodGet, "/accounts/"+uid.String(), nil)
		req = withURLParam(req, "accountUuid", uid.String())
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("returns 500 when account manager fails", func(t *testing.T) {
		uid := uuid.New()

		repo := &accountRepoMock{
			getFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
				return nil, errors.New("db error")
			},
		}
		handler := NewAccountHandler(service.NewAccountManager(repo))

		req := httptest.NewRequest(http.MethodGet, "/accounts/"+uid.String(), nil)
		req = withURLParam(req, "accountUuid", uid.String())
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
		if body := rec.Body.String(); !strings.Contains(body, http.StatusText(http.StatusInternalServerError)) {
			t.Fatalf("body = %q, want to contain %q", body, http.StatusText(http.StatusInternalServerError))
		}
	})
}
