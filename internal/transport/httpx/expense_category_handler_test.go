package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/query"
	"github.com/33r01b/expense-tracker/internal/security/auth"
	"github.com/33r01b/expense-tracker/internal/usecase"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type expenseCategoryAccountRepoMock struct {
	getByUuidFn func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error)
}

func (m *expenseCategoryAccountRepoMock) Save(ctx context.Context, a domain.Account) error {
	return nil
}

func (m *expenseCategoryAccountRepoMock) GetByUuid(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, accountUuid)
	}
	return nil, nil
}

func (m *expenseCategoryAccountRepoMock) GetByEmail(ctx context.Context, email string) (*domain.Account, error) {
	return nil, nil
}

type expenseCategoryRepoMock struct {
	saveFn          func(ctx context.Context, category *domain.ExpenseCategory) error
	updateFn        func(ctx context.Context, category *domain.ExpenseCategory) error
	getByUuidFn     func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error)
	findByAccountFn func(ctx context.Context, accountUuid uuid.UUID) ([]domain.ExpenseCategory, error)
	deleteFn        func(ctx context.Context, categoryUuid uuid.UUID) error
}

func (m *expenseCategoryRepoMock) Save(ctx context.Context, category *domain.ExpenseCategory) error {
	if m.saveFn != nil {
		return m.saveFn(ctx, category)
	}
	return nil
}

func (m *expenseCategoryRepoMock) Update(ctx context.Context, category *domain.ExpenseCategory) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, category)
	}
	return nil
}

func (m *expenseCategoryRepoMock) GetByUuid(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, categoryUuid)
	}
	return nil, nil
}

func (m *expenseCategoryRepoMock) FindByAccount(ctx context.Context, accountUuid uuid.UUID) ([]domain.ExpenseCategory, error) {
	if m.findByAccountFn != nil {
		return m.findByAccountFn(ctx, accountUuid)
	}
	return nil, nil
}

func (m *expenseCategoryRepoMock) Delete(ctx context.Context, categoryUuid uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, categoryUuid)
	}
	return nil
}

func newExpenseCategoryHandlerForTest(
	accountRepo *expenseCategoryAccountRepoMock,
	categoryRepo *expenseCategoryRepoMock,
) *ExpenseCategoryHandler {
	createUseCase := usecase.NewCreateExpenseCategory(categoryRepo, accountRepo)
	updateUseCase := usecase.NewUpdateExpenseCategory(categoryRepo, categoryRepo)
	deleteUseCase := usecase.NewDeleteExpenseCategory(categoryRepo, categoryRepo)
	getByUuidQuery := query.NewGetExpenseCategoryByUuid(categoryRepo)
	listByAccountQuery := query.NewFindExpenseCategoryByAccount(categoryRepo)

	return NewExpenseCategoryHandler(
		createUseCase,
		updateUseCase,
		deleteUseCase,
		getByUuidQuery,
		listByAccountQuery,
		NewValidator(),
	)
}

func requestWithAccountUUID(req *http.Request, uid uuid.UUID) *http.Request {
	ctx := context.WithValue(req.Context(), auth.AccountUuidContextKey, uid)
	return req.WithContext(ctx)
}

func requestWithURLParam(req *http.Request, key, value string) *http.Request {
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add(key, value)

	ctx := context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx)
	return req.WithContext(ctx)
}

func strPtr(v string) *string {
	return &v
}

func TestExpenseCategoryHandler_Create(t *testing.T) {
	t.Run("returns 401 when account uuid missing in context", func(t *testing.T) {
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{},
		)

		req := httptest.NewRequest(http.MethodPost, "/categories", strings.NewReader(`{"name":"Food"}`))
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns 400 for invalid json", func(t *testing.T) {
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{},
		)

		req := httptest.NewRequest(http.MethodPost, "/categories", strings.NewReader(`{"name":"Food"`))
		req = requestWithAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 400 when name is empty", func(t *testing.T) {
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{
				getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
					t.Fatal("account manager should not be called for invalid request")
					return nil, nil
				},
			},
			&expenseCategoryRepoMock{},
		)

		req := httptest.NewRequest(http.MethodPost, "/categories", strings.NewReader(`{"name":"  ","description":"Meals"}`))
		req = requestWithAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}

		var errResp ErrorResponse
		if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
			t.Fatalf("failed to decode error response JSON: %v", err)
		}
		if errResp.Error.Message != "name is required" {
			t.Fatalf("error.message = %q, want %q", errResp.Error.Message, "name is required")
		}
	})

	t.Run("returns 500 when account manager returns error", func(t *testing.T) {
		accountUID := uuid.New()
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{
				getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
					return nil, errors.New("db error")
				},
			},
			&expenseCategoryRepoMock{},
		)

		req := httptest.NewRequest(http.MethodPost, "/categories", strings.NewReader(`{"name":"Food","description":"Meals"}`))
		req = requestWithAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})

	t.Run("returns 409 when category already exists", func(t *testing.T) {
		accountUID := uuid.New()
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{
				getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
					return &domain.Account{Uuid: accountUID}, nil
				},
			},
			&expenseCategoryRepoMock{
				saveFn: func(ctx context.Context, category *domain.ExpenseCategory) error {
					return domain.NewExpenseCategoryAlreadyExistsErrorByName(category.Name)
				},
			},
		)

		req := httptest.NewRequest(http.MethodPost, "/categories", strings.NewReader(`{"name":"Food","description":"Meals"}`))
		req = requestWithAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusConflict)
		}
	})

	t.Run("returns 201 and category response", func(t *testing.T) {
		accountUID := uuid.New()
		now := time.Date(2026, time.February, 28, 12, 0, 0, 0, time.UTC)

		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{
				getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
					return &domain.Account{Uuid: accountUID}, nil
				},
			},
			&expenseCategoryRepoMock{
				saveFn: func(ctx context.Context, category *domain.ExpenseCategory) error {
					category.Uuid = uuid.New()
					category.CreatedAt = now
					category.UpdatedAt = now
					return nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodPost, "/categories", strings.NewReader(`{"name":"Food","description":"Meals"}`))
		req = requestWithAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
		}

		var envelope DataResponse[ExpenseCategoryResponse]
		if err := json.NewDecoder(rec.Body).Decode(&envelope); err != nil {
			t.Fatalf("failed to decode response JSON: %v", err)
		}
		if envelope.Data.Name != "Food" {
			t.Errorf("name = %q, want %q", envelope.Data.Name, "Food")
		}
		if envelope.Data.Description == nil || *envelope.Data.Description != "Meals" {
			t.Errorf("description = %v, want %q", envelope.Data.Description, "Meals")
		}
		if envelope.Data.AccountUuid != accountUID {
			t.Errorf("account_uuid = %v, want %v", envelope.Data.AccountUuid, accountUID)
		}
		if !envelope.Data.CreatedAt.Equal(now) {
			t.Errorf("created_at = %v, want %v", envelope.Data.CreatedAt, now)
		}
	})
}

func TestExpenseCategoryHandler_Get(t *testing.T) {
	t.Run("returns 401 when account uuid missing in context", func(t *testing.T) {
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{},
		)

		req := httptest.NewRequest(http.MethodGet, "/categories/"+uuid.NewString(), nil)
		req = requestWithURLParam(req, "categoryUuid", uuid.NewString())
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns 400 for invalid category uuid", func(t *testing.T) {
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{},
		)

		req := httptest.NewRequest(http.MethodGet, "/categories/not-a-uuid", nil)
		req = requestWithURLParam(req, "categoryUuid", "not-a-uuid")
		req = requestWithAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 403 when category belongs to another account", func(t *testing.T) {
		accountUID := uuid.New()
		otherUID := uuid.New()
		categoryUID := uuid.New()

		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					return &domain.ExpenseCategory{
						Uuid:        categoryUID,
						Name:        "Food",
						AccountUuid: otherUID,
					}, nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodGet, "/categories/"+categoryUID.String(), nil)
		req = requestWithURLParam(req, "categoryUuid", categoryUID.String())
		req = requestWithAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
		}
	})

	t.Run("returns 500 when category manager returns error", func(t *testing.T) {
		categoryUID := uuid.New()
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					return nil, errors.New("db error")
				},
			},
		)

		req := httptest.NewRequest(http.MethodGet, "/categories/"+categoryUID.String(), nil)
		req = requestWithURLParam(req, "categoryUuid", categoryUID.String())
		req = requestWithAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})

	t.Run("returns 200 and category response", func(t *testing.T) {
		accountUID := uuid.New()
		categoryUID := uuid.New()
		now := time.Date(2026, time.February, 28, 13, 0, 0, 0, time.UTC)

		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					return &domain.ExpenseCategory{
						Uuid:        categoryUID,
						Name:        "Transport",
						Description: strPtr("Taxi and metro"),
						AccountUuid: accountUID,
						CreatedAt:   now,
						UpdatedAt:   now,
					}, nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodGet, "/categories/"+categoryUID.String(), nil)
		req = requestWithURLParam(req, "categoryUuid", categoryUID.String())
		req = requestWithAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}

		var envelope DataResponse[ExpenseCategoryResponse]
		if err := json.NewDecoder(rec.Body).Decode(&envelope); err != nil {
			t.Fatalf("failed to decode response JSON: %v", err)
		}
		if envelope.Data.Name != "Transport" {
			t.Errorf("name = %q, want %q", envelope.Data.Name, "Transport")
		}
		if envelope.Data.AccountUuid != accountUID {
			t.Errorf("account_uuid = %v, want %v", envelope.Data.AccountUuid, accountUID)
		}
	})
}

func TestExpenseCategoryHandler_Update(t *testing.T) {
	t.Run("returns 401 when account uuid missing in context", func(t *testing.T) {
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{},
		)

		req := httptest.NewRequest(http.MethodPatch, "/categories/"+uuid.NewString(), strings.NewReader(`{"name":"Food"}`))
		req = requestWithURLParam(req, "categoryUuid", uuid.NewString())
		rec := httptest.NewRecorder()

		handler.Update(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns 400 for invalid category uuid", func(t *testing.T) {
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{},
		)

		req := httptest.NewRequest(http.MethodPatch, "/categories/not-a-uuid", strings.NewReader(`{"name":"Food"}`))
		req = requestWithURLParam(req, "categoryUuid", "not-a-uuid")
		req = requestWithAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Update(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 400 for invalid json", func(t *testing.T) {
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{},
		)

		req := httptest.NewRequest(http.MethodPatch, "/categories/"+uuid.NewString(), strings.NewReader(`{"name":"Food"`))
		req = requestWithURLParam(req, "categoryUuid", uuid.NewString())
		req = requestWithAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Update(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 400 when name is empty", func(t *testing.T) {
		categoryUID := uuid.New()
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					t.Fatal("category manager should not be called for invalid request")
					return nil, nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodPatch, "/categories/"+categoryUID.String(), strings.NewReader(`{"name":"   "}`))
		req = requestWithURLParam(req, "categoryUuid", categoryUID.String())
		req = requestWithAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Update(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 404 when category not found", func(t *testing.T) {
		categoryUID := uuid.New()
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					return nil, domain.NewExpenseCategoryNotFoundErrorByUuid(categoryUuid)
				},
			},
		)

		req := httptest.NewRequest(http.MethodPatch, "/categories/"+categoryUID.String(), strings.NewReader(`{"name":"Food"}`))
		req = requestWithURLParam(req, "categoryUuid", categoryUID.String())
		req = requestWithAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Update(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("returns 403 when category belongs to another account", func(t *testing.T) {
		accountUID := uuid.New()
		otherUID := uuid.New()
		categoryUID := uuid.New()

		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					return &domain.ExpenseCategory{
						Uuid:        categoryUID,
						AccountUuid: otherUID,
					}, nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodPatch, "/categories/"+categoryUID.String(), strings.NewReader(`{"name":"Food"}`))
		req = requestWithURLParam(req, "categoryUuid", categoryUID.String())
		req = requestWithAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Update(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
		}
	})

	t.Run("returns 500 when update fails", func(t *testing.T) {
		accountUID := uuid.New()
		categoryUID := uuid.New()
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					return &domain.ExpenseCategory{
						Uuid:        categoryUID,
						AccountUuid: accountUID,
					}, nil
				},
				updateFn: func(ctx context.Context, category *domain.ExpenseCategory) error {
					return errors.New("db error")
				},
			},
		)

		req := httptest.NewRequest(http.MethodPatch, "/categories/"+categoryUID.String(), strings.NewReader(`{"name":"Food"}`))
		req = requestWithURLParam(req, "categoryUuid", categoryUID.String())
		req = requestWithAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Update(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})

	t.Run("returns 409 when updated category name already exists", func(t *testing.T) {
		accountUID := uuid.New()
		categoryUID := uuid.New()
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					return &domain.ExpenseCategory{
						Uuid:        categoryUID,
						Name:        "Food",
						AccountUuid: accountUID,
					}, nil
				},
				updateFn: func(ctx context.Context, category *domain.ExpenseCategory) error {
					return domain.NewExpenseCategoryAlreadyExistsErrorByName(category.Name)
				},
			},
		)

		req := httptest.NewRequest(http.MethodPatch, "/categories/"+categoryUID.String(), strings.NewReader(`{"name":"Transport"}`))
		req = requestWithURLParam(req, "categoryUuid", categoryUID.String())
		req = requestWithAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Update(rec, req)

		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusConflict)
		}
	})

	t.Run("returns 200 and updated category response for partial update", func(t *testing.T) {
		accountUID := uuid.New()
		categoryUID := uuid.New()
		now := time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC)

		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					return &domain.ExpenseCategory{
						Uuid:        categoryUID,
						Name:        "Food",
						Description: strPtr("Meals"),
						AccountUuid: accountUID,
						CreatedAt:   now.Add(-1 * time.Hour),
						UpdatedAt:   now.Add(-1 * time.Hour),
					}, nil
				},
				updateFn: func(ctx context.Context, category *domain.ExpenseCategory) error {
					if category.Name != "Updated food" {
						t.Fatalf("name = %q, want %q", category.Name, "Updated food")
					}
					if category.Description == nil || *category.Description != "Meals" {
						t.Fatalf("description = %v, want %q", category.Description, "Meals")
					}
					category.UpdatedAt = now
					return nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodPatch, "/categories/"+categoryUID.String(), strings.NewReader(`{"name":"  Updated food  "}`))
		req = requestWithURLParam(req, "categoryUuid", categoryUID.String())
		req = requestWithAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Update(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}

		var envelope DataResponse[ExpenseCategoryResponse]
		if err := json.NewDecoder(rec.Body).Decode(&envelope); err != nil {
			t.Fatalf("failed to decode response JSON: %v", err)
		}
		if envelope.Data.Name != "Updated food" {
			t.Errorf("name = %q, want %q", envelope.Data.Name, "Updated food")
		}
		if envelope.Data.Description == nil || *envelope.Data.Description != "Meals" {
			t.Errorf("description = %v, want %q", envelope.Data.Description, "Meals")
		}
		if envelope.Data.AccountUuid != accountUID {
			t.Errorf("account_uuid = %v, want %v", envelope.Data.AccountUuid, accountUID)
		}
		if !envelope.Data.UpdatedAt.Equal(now) {
			t.Errorf("updated_at = %v, want %v", envelope.Data.UpdatedAt, now)
		}
	})

	t.Run("returns 200 and updates description only", func(t *testing.T) {
		accountUID := uuid.New()
		categoryUID := uuid.New()

		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					return &domain.ExpenseCategory{
						Uuid:        categoryUID,
						Name:        "Food",
						Description: strPtr("Meals"),
						AccountUuid: accountUID,
					}, nil
				},
				updateFn: func(ctx context.Context, category *domain.ExpenseCategory) error {
					if category.Name != "Food" {
						t.Fatalf("name = %q, want %q", category.Name, "Food")
					}
					if category.Description == nil || *category.Description != "Home meals" {
						t.Fatalf("description = %v, want %q", category.Description, "Home meals")
					}
					return nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodPatch, "/categories/"+categoryUID.String(), strings.NewReader(`{"description":"Home meals"}`))
		req = requestWithURLParam(req, "categoryUuid", categoryUID.String())
		req = requestWithAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Update(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})
}

func TestExpenseCategoryHandler_FindByAccount(t *testing.T) {
	t.Run("returns 401 when account uuid missing in context", func(t *testing.T) {
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{},
		)

		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		rec := httptest.NewRecorder()

		handler.FindByAccount(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns 500 when category manager returns error", func(t *testing.T) {
		accountUID := uuid.New()
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{
				findByAccountFn: func(ctx context.Context, accountUuid uuid.UUID) ([]domain.ExpenseCategory, error) {
					return nil, errors.New("db error")
				},
			},
		)

		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		req = requestWithAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.FindByAccount(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})

	t.Run("returns 200 and category list", func(t *testing.T) {
		accountUID := uuid.New()
		now := time.Date(2026, time.February, 28, 14, 0, 0, 0, time.UTC)
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{
				findByAccountFn: func(ctx context.Context, accountUuid uuid.UUID) ([]domain.ExpenseCategory, error) {
					return []domain.ExpenseCategory{
						{
							Uuid:        uuid.New(),
							Name:        "Food",
							Description: strPtr("Meals"),
							AccountUuid: accountUID,
							CreatedAt:   now,
							UpdatedAt:   now,
						},
						{
							Uuid:        uuid.New(),
							Name:        "Transport",
							Description: strPtr("Taxi"),
							AccountUuid: accountUID,
							CreatedAt:   now,
							UpdatedAt:   now,
						},
					}, nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		req = requestWithAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.FindByAccount(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}

		var envelope DataResponse[[]ExpenseCategoryResponse]
		if err := json.NewDecoder(rec.Body).Decode(&envelope); err != nil {
			t.Fatalf("failed to decode response JSON: %v", err)
		}
		if len(envelope.Data) != 2 {
			t.Fatalf("len(data) = %d, want 2", len(envelope.Data))
		}
		if envelope.Data[0].Name != "Food" {
			t.Errorf("data[0].name = %q, want %q", envelope.Data[0].Name, "Food")
		}
		if envelope.Data[1].Name != "Transport" {
			t.Errorf("data[1].name = %q, want %q", envelope.Data[1].Name, "Transport")
		}
	})
}

func TestExpenseCategoryHandler_Delete(t *testing.T) {
	t.Run("returns 401 when account uuid missing in context", func(t *testing.T) {
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{},
		)

		req := httptest.NewRequest(http.MethodDelete, "/categories/"+uuid.NewString(), nil)
		req = requestWithURLParam(req, "categoryUuid", uuid.NewString())
		rec := httptest.NewRecorder()

		handler.Delete(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns 400 for invalid category uuid", func(t *testing.T) {
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{},
		)

		req := httptest.NewRequest(http.MethodDelete, "/categories/not-a-uuid", nil)
		req = requestWithURLParam(req, "categoryUuid", "not-a-uuid")
		req = requestWithAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Delete(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 404 when category not found", func(t *testing.T) {
		categoryUID := uuid.New()
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					return nil, domain.NewExpenseCategoryNotFoundErrorByUuid(categoryUuid)
				},
			},
		)

		req := httptest.NewRequest(http.MethodDelete, "/categories/"+categoryUID.String(), nil)
		req = requestWithURLParam(req, "categoryUuid", categoryUID.String())
		req = requestWithAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Delete(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("returns 403 when category belongs to another account", func(t *testing.T) {
		accountUID := uuid.New()
		otherUID := uuid.New()
		categoryUID := uuid.New()

		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					return &domain.ExpenseCategory{
						Uuid:        categoryUID,
						AccountUuid: otherUID,
					}, nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodDelete, "/categories/"+categoryUID.String(), nil)
		req = requestWithURLParam(req, "categoryUuid", categoryUID.String())
		req = requestWithAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Delete(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
		}
	})

	t.Run("returns 500 when delete fails", func(t *testing.T) {
		accountUID := uuid.New()
		categoryUID := uuid.New()
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					return &domain.ExpenseCategory{
						Uuid:        categoryUID,
						AccountUuid: accountUID,
					}, nil
				},
				deleteFn: func(ctx context.Context, categoryUuid uuid.UUID) error {
					return errors.New("db error")
				},
			},
		)

		req := httptest.NewRequest(http.MethodDelete, "/categories/"+categoryUID.String(), nil)
		req = requestWithURLParam(req, "categoryUuid", categoryUID.String())
		req = requestWithAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Delete(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})

	t.Run("returns 200 when category deleted", func(t *testing.T) {
		accountUID := uuid.New()
		categoryUID := uuid.New()
		deleteCalled := false
		handler := newExpenseCategoryHandlerForTest(
			&expenseCategoryAccountRepoMock{},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					return &domain.ExpenseCategory{
						Uuid:        categoryUID,
						AccountUuid: accountUID,
					}, nil
				},
				deleteFn: func(ctx context.Context, categoryUuid uuid.UUID) error {
					deleteCalled = true
					if categoryUuid != categoryUID {
						t.Fatalf("categoryUuid = %s, want %s", categoryUuid, categoryUID)
					}
					return nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodDelete, "/categories/"+categoryUID.String(), nil)
		req = requestWithURLParam(req, "categoryUuid", categoryUID.String())
		req = requestWithAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Delete(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if !deleteCalled {
			t.Fatalf("expected delete to be called")
		}

		var envelope DataResponse[string]
		if err := json.NewDecoder(rec.Body).Decode(&envelope); err != nil {
			t.Fatalf("failed to decode response JSON: %v", err)
		}
		if envelope.Data != "OK" {
			t.Fatalf("data = %q, want %q", envelope.Data, "OK")
		}
	})
}
