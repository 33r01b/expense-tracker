package httpx

import (
	"33r01b/expense-tracker/internal/config"
	"33r01b/expense-tracker/internal/domain"
	"33r01b/expense-tracker/internal/security"
	securityauth "33r01b/expense-tracker/internal/security/auth"
	"33r01b/expense-tracker/internal/service"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type accountRepoMock struct {
	saveFn       func(ctx context.Context, a domain.Account) error
	getByUuidFn  func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error)
	getByEmailFn func(ctx context.Context, email string) (*domain.Account, error)
}

func (m *accountRepoMock) Save(ctx context.Context, a domain.Account) error {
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

func newTestAccountHandler(repo *accountRepoMock) *AccountHandler {
	am := service.NewAccountManager(repo)
	sm := security.NewManager(&config.SecurityConfig{
		JWTSecretKey: "test-secret",
		JWTLifetime:  15 * time.Minute,
	})

	return NewAccountHandler(am, sm, NewValidator())
}

func withAccountUUIDCtx(req *http.Request, uid uuid.UUID) *http.Request {
	ctx := context.WithValue(req.Context(), securityauth.AccountUuidContextKey, uid)
	return req.WithContext(ctx)
}

func withInvalidAccountUUIDCtx(req *http.Request) *http.Request {
	ctx := context.WithValue(req.Context(), securityauth.AccountUuidContextKey, "not-a-uuid")
	return req.WithContext(ctx)
}

func withAccountUUIDURLParam(req *http.Request, uid uuid.UUID) *http.Request {
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("accountUuid", uid.String())
	ctx := context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx)
	return req.WithContext(ctx)
}

func withRawAccountUUIDURLParam(req *http.Request, raw string) *http.Request {
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("accountUuid", raw)
	ctx := context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx)
	return req.WithContext(ctx)
}

func TestAccountHandler_Create(t *testing.T) {
	t.Run("returns 200 and create account response", func(t *testing.T) {
		var savedAccount domain.Account
		saveCalled := false

		repo := &accountRepoMock{
			saveFn: func(ctx context.Context, a domain.Account) error {
				savedAccount = a
				saveCalled = true
				return nil
			},
		}
		handler := newTestAccountHandler(repo)

		req := httptest.NewRequest(http.MethodPost, "/account/", strings.NewReader(`{
			"first_name":"John",
			"last_name":"Doe",
			"email":"john.doe@test.com",
			"password":"securePassword123!"
		}`))
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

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
		if !saveCalled {
			t.Fatal("repo.Save was not called")
		}

		if resp.Account.Uuid != savedAccount.Uuid {
			t.Errorf("account.uuid = %v, want %v", resp.Account.Uuid, savedAccount.Uuid)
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
		if !resp.Account.CreatedAt.Equal(savedAccount.CreatedAt) {
			t.Errorf("account.created_at = %v, want %v", resp.Account.CreatedAt, savedAccount.CreatedAt)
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
		handler := newTestAccountHandler(repo)

		req := httptest.NewRequest(http.MethodPost, "/account/", strings.NewReader(`{"first_name":"John"`))
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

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

	t.Run("returns 400 when first name is empty", func(t *testing.T) {
		saveCalled := false
		repo := &accountRepoMock{
			saveFn: func(ctx context.Context, a domain.Account) error {
				saveCalled = true
				return nil
			},
		}
		handler := newTestAccountHandler(repo)

		req := httptest.NewRequest(http.MethodPost, "/account/", strings.NewReader(`{
			"first_name":"  ",
			"last_name":"Doe",
			"email":"john.doe@test.com",
			"password":"securePassword123!"
		}`))
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
		if saveCalled {
			t.Fatal("repo.Save should not be called for invalid request")
		}

		var errResp ErrorResponse
		if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
			t.Fatalf("failed to decode error response JSON: %v", err)
		}
		if errResp.Error.Message != "first_name is required" {
			t.Fatalf("error.message = %q, want %q", errResp.Error.Message, "first_name is required")
		}
	})

	t.Run("returns 400 when email is invalid", func(t *testing.T) {
		saveCalled := false
		repo := &accountRepoMock{
			saveFn: func(ctx context.Context, a domain.Account) error {
				saveCalled = true
				return nil
			},
		}
		handler := newTestAccountHandler(repo)

		req := httptest.NewRequest(http.MethodPost, "/account/", strings.NewReader(`{
			"first_name":"John",
			"last_name":"Doe",
			"email":"john.doe.test.com",
			"password":"securePassword123!"
		}`))
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
		if saveCalled {
			t.Fatal("repo.Save should not be called for invalid request")
		}

		var errResp ErrorResponse
		if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
			t.Fatalf("failed to decode error response JSON: %v", err)
		}
		if errResp.Error.Message != "email is invalid" {
			t.Fatalf("error.message = %q, want %q", errResp.Error.Message, "email is invalid")
		}
	})

	t.Run("returns 400 when password is too short", func(t *testing.T) {
		saveCalled := false
		repo := &accountRepoMock{
			saveFn: func(ctx context.Context, a domain.Account) error {
				saveCalled = true
				return nil
			},
		}
		handler := newTestAccountHandler(repo)

		req := httptest.NewRequest(http.MethodPost, "/account/", strings.NewReader(`{
			"first_name":"John",
			"last_name":"Doe",
			"email":"john.doe@test.com",
			"password":"1234567"
		}`))
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
		if saveCalled {
			t.Fatal("repo.Save should not be called for invalid request")
		}

		var errResp ErrorResponse
		if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
			t.Fatalf("failed to decode error response JSON: %v", err)
		}
		if errResp.Error.Message != "password must be at least 8 characters" {
			t.Fatalf("error.message = %q, want %q", errResp.Error.Message, "password must be at least 8 characters")
		}
	})

	t.Run("returns 500 when account manager fails", func(t *testing.T) {
		repo := &accountRepoMock{
			saveFn: func(ctx context.Context, a domain.Account) error {
				return errors.New("db error")
			},
		}
		handler := newTestAccountHandler(repo)

		req := httptest.NewRequest(http.MethodPost, "/account/", strings.NewReader(`{
			"first_name":"John",
			"last_name":"Doe",
			"email":"john.doe@test.com",
			"password":"securePassword123!"
		}`))
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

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
	t.Run("returns 401 when account uuid missing in context", func(t *testing.T) {
		uid := uuid.New()
		repo := &accountRepoMock{
			getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
				t.Fatal("repo.GetByUuid should not be called without account uuid in context")
				return nil, nil
			},
		}
		handler := newTestAccountHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/account/"+uid.String(), nil)
		req = withAccountUUIDURLParam(req, uid)
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns 401 when account uuid in context has invalid type", func(t *testing.T) {
		uid := uuid.New()
		repo := &accountRepoMock{
			getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
				t.Fatal("repo.GetByUuid should not be called with invalid account uuid context type")
				return nil, nil
			},
		}
		handler := newTestAccountHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/account/"+uid.String(), nil)
		req = withAccountUUIDURLParam(req, uid)
		req = withInvalidAccountUUIDCtx(req)
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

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
		handler := newTestAccountHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/account/"+requestedUID.String(), nil)
		req = withAccountUUIDURLParam(req, requestedUID)
		req = withAccountUUIDCtx(req, tokenUID)
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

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
		handler := newTestAccountHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/account/"+uid.String(), nil)
		req = withAccountUUIDURLParam(req, uid)
		req = withAccountUUIDCtx(req, uid)
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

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

		if resp.Uuid != uid {
			t.Errorf("uuid = %v, want %v", resp.Uuid, uid)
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
		handler := newTestAccountHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/account/not-a-uuid", nil)
		req = withRawAccountUUIDURLParam(req, "not-a-uuid")
		req = withAccountUUIDCtx(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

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
		handler := newTestAccountHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/account/"+uid.String(), nil)
		req = withAccountUUIDURLParam(req, uid)
		req = withAccountUUIDCtx(req, uid)
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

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
		handler := newTestAccountHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/account/"+uid.String(), nil)
		req = withAccountUUIDURLParam(req, uid)
		req = withAccountUUIDCtx(req, uid)
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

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
