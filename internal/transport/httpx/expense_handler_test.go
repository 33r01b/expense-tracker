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

type expenseHandlerAccountRepoMock struct {
	getByUuidFn func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error)
}

func (m *expenseHandlerAccountRepoMock) Save(ctx context.Context, a domain.Account) error {
	return nil
}

func (m *expenseHandlerAccountRepoMock) GetByUuid(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, accountUuid)
	}
	return nil, nil
}

func (m *expenseHandlerAccountRepoMock) GetByEmail(ctx context.Context, email string) (*domain.Account, error) {
	return nil, nil
}

type expenseHandlerExpenseRepoMock struct {
	saveFn         func(ctx context.Context, expense *domain.Expense) error
	updateFn       func(ctx context.Context, expense *domain.Expense) error
	getByUuidFn    func(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error)
	findByFilterFn func(ctx context.Context, filter query.ExpenseFilter, page query.Pagination) ([]domain.Expense, error)
	deleteFn       func(ctx context.Context, expenseUuid uuid.UUID) error
}

func (m *expenseHandlerExpenseRepoMock) Save(ctx context.Context, expense *domain.Expense) error {
	if m.saveFn != nil {
		return m.saveFn(ctx, expense)
	}
	return nil
}

func (m *expenseHandlerExpenseRepoMock) Update(ctx context.Context, expense *domain.Expense) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, expense)
	}
	return nil
}

func (m *expenseHandlerExpenseRepoMock) GetByUuid(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, expenseUuid)
	}
	return nil, nil
}

func (m *expenseHandlerExpenseRepoMock) FindByFilter(ctx context.Context, filter query.ExpenseFilter, page query.Pagination) ([]domain.Expense, error) {
	if m.findByFilterFn != nil {
		return m.findByFilterFn(ctx, filter, page)
	}
	return nil, nil
}

func (m *expenseHandlerExpenseRepoMock) Delete(ctx context.Context, expenseUuid uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, expenseUuid)
	}
	return nil
}

func newExpenseHandlerForTest(
	accountRepo *expenseHandlerAccountRepoMock,
	expenseRepo *expenseHandlerExpenseRepoMock,
) *ExpenseHandler {
	return newExpenseHandlerWithCategoryRepo(accountRepo, expenseRepo, nil)
}

func newExpenseHandlerWithCategoryRepo(
	accountRepo *expenseHandlerAccountRepoMock,
	expenseRepo *expenseHandlerExpenseRepoMock,
	categoryRepo *expenseCategoryRepoMock,
) *ExpenseHandler {
	if categoryRepo == nil {
		categoryRepo = &expenseCategoryRepoMock{}
	}

	return NewExpenseHandler(
		usecase.NewCreateExpense(expenseRepo, categoryRepo, accountRepo),
		usecase.NewUpdateExpense(expenseRepo, expenseRepo, categoryRepo),
		usecase.NewDeleteExpense(expenseRepo, expenseRepo),
		query.NewGetExpenseByUuid(expenseRepo),
		query.NewFindExpenseByFilter(expenseRepo),
		NewValidator(),
	)
}

func requestWithExpenseAccountUUID(req *http.Request, uid uuid.UUID) *http.Request {
	ctx := context.WithValue(req.Context(), auth.AccountUuidContextKey, uid)
	return req.WithContext(ctx)
}

func requestWithExpenseURLParam(req *http.Request, key, value string) *http.Request {
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add(key, value)
	ctx := context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx)
	return req.WithContext(ctx)
}

func TestExpenseHandler_Create(t *testing.T) {
	t.Run("returns 401 when account uuid missing in context", func(t *testing.T) {
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{},
		)

		req := httptest.NewRequest(http.MethodPost, "/expense", strings.NewReader(`{"name":"Lunch"}`))
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns 400 for invalid json", func(t *testing.T) {
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{},
		)

		req := httptest.NewRequest(http.MethodPost, "/expense", strings.NewReader(`{"name":"Lunch"`))
		req = requestWithExpenseAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 400 when from or to is not YYYY-MM-DD", func(t *testing.T) {
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{},
		)

		req := httptest.NewRequest(http.MethodPost, "/expense/find", strings.NewReader(`{
			"from":"2026-03-10T00:00:00Z",
			"to":"2026-03-31",
			"limit":10,
			"offset":0
		}`))
		req = requestWithExpenseAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Filter(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 400 when amount is zero", func(t *testing.T) {
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{
				getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
					t.Fatal("account manager should not be called for invalid request")
					return nil, nil
				},
			},
			&expenseHandlerExpenseRepoMock{},
		)

		req := httptest.NewRequest(http.MethodPost, "/expense", strings.NewReader(`{
			"amount":0,
			"name":"Lunch",
			"description":"Business lunch",
			"spent_at":"2026-03-01"
		}`))
		req = requestWithExpenseAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}

		var errResp ErrorResponse
		if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
			t.Fatalf("failed to decode error response JSON: %v", err)
		}
		if errResp.Error.Message != "amount is invalid" {
			t.Fatalf("error.message = %q, want %q", errResp.Error.Message, "amount is invalid")
		}
	})

	t.Run("returns 400 when category uuid is nil uuid", func(t *testing.T) {
		nilUUID := uuid.Nil
		reqBody := `{
			"amount":1500,
			"name":"Lunch",
			"description":"Business lunch",
			"category_uuid":"` + nilUUID.String() + `",
			"spent_at":"2026-03-01"
		}`

		handler := newExpenseHandlerWithCategoryRepo(
			&expenseHandlerAccountRepoMock{
				getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
					t.Fatal("account manager should not be called for nil uuid category")
					return nil, nil
				},
			},
			&expenseHandlerExpenseRepoMock{
				saveFn: func(ctx context.Context, expense *domain.Expense) error {
					t.Fatal("expense manager should not create expense with nil uuid category")
					return nil
				},
			},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					t.Fatal("category manager should not be called for nil uuid category")
					return nil, nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodPost, "/expense", strings.NewReader(reqBody))
		req = requestWithExpenseAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}

		var errResp ErrorResponse
		if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
			t.Fatalf("failed to decode error response JSON: %v", err)
		}
		if errResp.Error.Message != "category_uuid is invalid" {
			t.Fatalf("error.message = %q, want %q", errResp.Error.Message, "category_uuid is invalid")
		}
	})

	t.Run("returns 403 when category belongs to another account", func(t *testing.T) {
		accountUID := uuid.New()
		otherAccountUID := uuid.New()
		categoryUID := uuid.New()

		handler := newExpenseHandlerWithCategoryRepo(
			&expenseHandlerAccountRepoMock{
				getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
					return &domain.Account{Uuid: accountUID}, nil
				},
			},
			&expenseHandlerExpenseRepoMock{
				saveFn: func(ctx context.Context, expense *domain.Expense) error {
					t.Fatal("expense manager should not create expense with foreign category")
					return nil
				},
			},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					return &domain.ExpenseCategory{
						Uuid:        categoryUID,
						AccountUuid: otherAccountUID,
					}, nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodPost, "/expense", strings.NewReader(`{
			"amount":1500,
			"name":"Lunch",
			"description":"Business lunch",
			"category_uuid":"`+categoryUID.String()+`",
			"spent_at":"2026-03-01"
		}`))
		req = requestWithExpenseAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
		}
	})

	t.Run("returns 400 when category not found", func(t *testing.T) {
		accountUID := uuid.New()
		categoryUID := uuid.New()

		handler := newExpenseHandlerWithCategoryRepo(
			&expenseHandlerAccountRepoMock{
				getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
					return &domain.Account{Uuid: accountUID}, nil
				},
			},
			&expenseHandlerExpenseRepoMock{
				saveFn: func(ctx context.Context, expense *domain.Expense) error {
					t.Fatal("expense manager should not create expense when category is missing")
					return nil
				},
			},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					return nil, domain.NewExpenseCategoryNotFoundErrorByUuid(categoryUuid)
				},
			},
		)

		req := httptest.NewRequest(http.MethodPost, "/expense", strings.NewReader(`{
			"amount":1500,
			"name":"Lunch",
			"description":"Business lunch",
			"category_uuid":"`+categoryUID.String()+`",
			"spent_at":"2026-03-01"
		}`))
		req = requestWithExpenseAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}

		var errResp ErrorResponse
		if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
			t.Fatalf("failed to decode error response JSON: %v", err)
		}
		if errResp.Error.Message != "expense category not found" {
			t.Fatalf("error.message = %q, want %q", errResp.Error.Message, "expense category not found")
		}
	})

	t.Run("returns 400 when account not found", func(t *testing.T) {
		accountUID := uuid.New()
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{
				getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
					return nil, domain.NewAccountNotFoundErrorByUuid(accountUuid)
				},
			},
			&expenseHandlerExpenseRepoMock{},
		)

		req := httptest.NewRequest(http.MethodPost, "/expense", strings.NewReader(`{
			"amount":1500,
			"name":"Lunch",
			"description":"Business lunch",
			"spent_at":"2026-03-01"
		}`))
		req = requestWithExpenseAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 500 when expense manager returns error", func(t *testing.T) {
		accountUID := uuid.New()
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{
				getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
					return &domain.Account{Uuid: accountUID}, nil
				},
			},
			&expenseHandlerExpenseRepoMock{
				saveFn: func(ctx context.Context, expense *domain.Expense) error {
					return errors.New("db error")
				},
			},
		)

		req := httptest.NewRequest(http.MethodPost, "/expense", strings.NewReader(`{
			"amount":1500,
			"name":"Lunch",
			"description":"Business lunch",
			"spent_at":"2026-03-01"
		}`))
		req = requestWithExpenseAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})

	t.Run("returns 201 and expense response", func(t *testing.T) {
		accountUID := uuid.New()
		categoryUID := uuid.New()
		spentAt := "2026-03-01"

		handler := newExpenseHandlerWithCategoryRepo(
			&expenseHandlerAccountRepoMock{
				getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
					return &domain.Account{Uuid: accountUID}, nil
				},
			},
			&expenseHandlerExpenseRepoMock{
				saveFn: func(ctx context.Context, expense *domain.Expense) error {
					return nil
				},
			},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					return &domain.ExpenseCategory{
						Uuid:        categoryUID,
						AccountUuid: accountUID,
					}, nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodPost, "/expense", strings.NewReader(`{
			"amount":1500,
			"name":" Lunch ",
			"description":"Business lunch",
			"category_uuid":"`+categoryUID.String()+`",
			"spent_at":"2026-03-01"
			}`))
		req = requestWithExpenseAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Create(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
		}

		var envelope DataResponse[ExpenseResponse]
		if err := json.NewDecoder(rec.Body).Decode(&envelope); err != nil {
			t.Fatalf("failed to decode response JSON: %v", err)
		}
		if envelope.Data.AccountUuid != accountUID {
			t.Errorf("account_uuid = %v, want %v", envelope.Data.AccountUuid, accountUID)
		}
		if envelope.Data.Amount != 1500 {
			t.Errorf("amount = %d, want %d", envelope.Data.Amount, 1500)
		}
		if envelope.Data.Name != "Lunch" {
			t.Errorf("name = %q, want %q", envelope.Data.Name, "Lunch")
		}
		if envelope.Data.CategoryUuid == nil || *envelope.Data.CategoryUuid != categoryUID {
			t.Errorf("category_uuid = %v, want %v", envelope.Data.CategoryUuid, categoryUID)
		}
		if envelope.Data.SpentAt != spentAt {
			t.Errorf("spent_at = %v, want %v", envelope.Data.SpentAt, spentAt)
		}
	})
}

func TestExpenseHandler_Update(t *testing.T) {
	t.Run("returns 401 when account uuid missing in context", func(t *testing.T) {
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{},
		)

		req := httptest.NewRequest(http.MethodPatch, "/expense/"+uuid.NewString(), strings.NewReader(`{"name":"Lunch","spent_at":"2026-03-01"}`))
		req = requestWithExpenseURLParam(req, "expenseUuid", uuid.NewString())
		rec := httptest.NewRecorder()

		handler.Update(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns 400 for invalid expense uuid", func(t *testing.T) {
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{},
		)

		req := httptest.NewRequest(http.MethodPatch, "/expense/not-a-uuid", strings.NewReader(`{"name":"Lunch","spent_at":"2026-03-01"}`))
		req = requestWithExpenseURLParam(req, "expenseUuid", "not-a-uuid")
		req = requestWithExpenseAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Update(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 400 for invalid json", func(t *testing.T) {
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{},
		)

		req := httptest.NewRequest(http.MethodPatch, "/expense/"+uuid.NewString(), strings.NewReader(`{"name":"Lunch"`))
		req = requestWithExpenseURLParam(req, "expenseUuid", uuid.NewString())
		req = requestWithExpenseAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Update(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 400 when name is empty", func(t *testing.T) {
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{
				getByUuidFn: func(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
					t.Fatal("update usecase should not be called for invalid request")
					return nil, nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodPatch, "/expense/"+uuid.NewString(), strings.NewReader(`{"name":"   ","spent_at":"2026-03-01"}`))
		req = requestWithExpenseURLParam(req, "expenseUuid", uuid.NewString())
		req = requestWithExpenseAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Update(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 400 when category not found", func(t *testing.T) {
		accountUID := uuid.New()
		expenseUID := uuid.New()
		categoryUID := uuid.New()

		handler := newExpenseHandlerWithCategoryRepo(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{
				getByUuidFn: func(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
					return &domain.Expense{Uuid: expenseUID, AccountUuid: accountUID}, nil
				},
			},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					return nil, domain.NewExpenseCategoryNotFoundErrorByUuid(categoryUuid)
				},
			},
		)

		req := httptest.NewRequest(http.MethodPatch, "/expense/"+expenseUID.String(), strings.NewReader(`{
			"name":"Lunch",
			"spent_at":"2026-03-01",
			"category_uuid":"`+categoryUID.String()+`"
		}`))
		req = requestWithExpenseURLParam(req, "expenseUuid", expenseUID.String())
		req = requestWithExpenseAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Update(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 403 when expense belongs to another account", func(t *testing.T) {
		accountUID := uuid.New()
		otherUID := uuid.New()
		expenseUID := uuid.New()

		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{
				getByUuidFn: func(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
					return &domain.Expense{Uuid: expenseUID, AccountUuid: otherUID}, nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodPatch, "/expense/"+expenseUID.String(), strings.NewReader(`{"name":"Lunch","spent_at":"2026-03-01"}`))
		req = requestWithExpenseURLParam(req, "expenseUuid", expenseUID.String())
		req = requestWithExpenseAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Update(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
		}
	})

	t.Run("returns 500 when update fails", func(t *testing.T) {
		accountUID := uuid.New()
		expenseUID := uuid.New()
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{
				getByUuidFn: func(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
					return &domain.Expense{Uuid: expenseUID, AccountUuid: accountUID}, nil
				},
				updateFn: func(ctx context.Context, expense *domain.Expense) error {
					return errors.New("db error")
				},
			},
		)

		req := httptest.NewRequest(http.MethodPatch, "/expense/"+expenseUID.String(), strings.NewReader(`{"name":"Lunch","spent_at":"2026-03-01"}`))
		req = requestWithExpenseURLParam(req, "expenseUuid", expenseUID.String())
		req = requestWithExpenseAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Update(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})

	t.Run("returns 200 and updated expense response", func(t *testing.T) {
		accountUID := uuid.New()
		expenseUID := uuid.New()
		categoryUID := uuid.New()
		spentAt := "2026-03-02"
		description := "Updated description"

		var updated *domain.Expense

		handler := newExpenseHandlerWithCategoryRepo(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{
				getByUuidFn: func(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
					return &domain.Expense{
						Uuid:        expenseUID,
						Amount:      1000,
						Name:        "Old name",
						AccountUuid: accountUID,
						SpentAt:     time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC),
					}, nil
				},
				updateFn: func(ctx context.Context, expense *domain.Expense) error {
					updated = expense
					return nil
				},
			},
			&expenseCategoryRepoMock{
				getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
					return &domain.ExpenseCategory{Uuid: categoryUuid, AccountUuid: accountUID}, nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodPatch, "/expense/"+expenseUID.String(), strings.NewReader(`{
			"amount":2500,
			"name":" Updated name ",
			"description":"`+description+`",
			"category_uuid":"`+categoryUID.String()+`",
			"spent_at":"2026-03-02"
		}`))
		req = requestWithExpenseURLParam(req, "expenseUuid", expenseUID.String())
		req = requestWithExpenseAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Update(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if updated == nil {
			t.Fatal("expenseWriter.Update was not called")
		}

		var envelope DataResponse[ExpenseResponse]
		if err := json.NewDecoder(rec.Body).Decode(&envelope); err != nil {
			t.Fatalf("failed to decode response JSON: %v", err)
		}
		if envelope.Data.Uuid != expenseUID {
			t.Errorf("uuid = %v, want %v", envelope.Data.Uuid, expenseUID)
		}
		if envelope.Data.Amount != 2500 {
			t.Errorf("amount = %d, want %d", envelope.Data.Amount, 2500)
		}
		if envelope.Data.Name != "Updated name" {
			t.Errorf("name = %q, want %q", envelope.Data.Name, "Updated name")
		}
		if envelope.Data.Description == nil || *envelope.Data.Description != description {
			t.Errorf("description = %v, want %q", envelope.Data.Description, description)
		}
		if envelope.Data.CategoryUuid == nil || *envelope.Data.CategoryUuid != categoryUID {
			t.Errorf("category_uuid = %v, want %v", envelope.Data.CategoryUuid, categoryUID)
		}
		if envelope.Data.SpentAt != spentAt {
			t.Errorf("spent_at = %v, want %v", envelope.Data.SpentAt, spentAt)
		}
	})

	t.Run("returns 200 and clears nullable fields when null passed", func(t *testing.T) {
		accountUID := uuid.New()
		expenseUID := uuid.New()
		oldCategoryUID := uuid.New()
		oldDescription := "has description"
		spentAt := time.Date(2026, time.March, 3, 0, 0, 0, 0, time.UTC)

		var updated *domain.Expense

		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{
				getByUuidFn: func(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
					return &domain.Expense{
						Uuid:         expenseUID,
						Amount:       1000,
						Name:         "Old name",
						Description:  &oldDescription,
						AccountUuid:  accountUID,
						CategoryUuid: &oldCategoryUID,
						SpentAt:      time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC),
					}, nil
				},
				updateFn: func(ctx context.Context, expense *domain.Expense) error {
					updated = expense
					return nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodPatch, "/expense/"+expenseUID.String(), strings.NewReader(`{
			"name":"Updated name",
			"description":null,
			"category_uuid":null,
			"spent_at":"2026-03-03"
		}`))
		req = requestWithExpenseURLParam(req, "expenseUuid", expenseUID.String())
		req = requestWithExpenseAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Update(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if updated == nil {
			t.Fatal("expenseWriter.Update was not called")
		}
		if updated.Description != nil {
			t.Errorf("updated.Description = %v, want nil", updated.Description)
		}
		if updated.CategoryUuid != nil {
			t.Errorf("updated.CategoryUuid = %v, want nil", updated.CategoryUuid)
		}
		if !updated.SpentAt.Equal(spentAt) {
			t.Errorf("updated.SpentAt = %v, want %v", updated.SpentAt, spentAt)
		}
	})
}

func TestExpenseHandler_Get(t *testing.T) {
	t.Run("returns 401 when account uuid missing in context", func(t *testing.T) {
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{},
		)

		req := httptest.NewRequest(http.MethodGet, "/expense/"+uuid.NewString(), nil)
		req = requestWithExpenseURLParam(req, "expenseUuid", uuid.NewString())
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns 400 for invalid expense uuid", func(t *testing.T) {
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{},
		)

		req := httptest.NewRequest(http.MethodGet, "/expense/not-a-uuid", nil)
		req = requestWithExpenseURLParam(req, "expenseUuid", "not-a-uuid")
		req = requestWithExpenseAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 404 when expense not found", func(t *testing.T) {
		accountUID := uuid.New()
		expenseUID := uuid.New()
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{
				getByUuidFn: func(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
					return nil, domain.NewExpenseNotFoundErrorByUuid(expenseUuid)
				},
			},
		)

		req := httptest.NewRequest(http.MethodGet, "/expense/"+expenseUID.String(), nil)
		req = requestWithExpenseURLParam(req, "expenseUuid", expenseUID.String())
		req = requestWithExpenseAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("returns 403 when expense belongs to another account", func(t *testing.T) {
		accountUID := uuid.New()
		otherUID := uuid.New()
		expenseUID := uuid.New()
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{
				getByUuidFn: func(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
					return &domain.Expense{
						Uuid:        expenseUID,
						AccountUuid: otherUID,
					}, nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodGet, "/expense/"+expenseUID.String(), nil)
		req = requestWithExpenseURLParam(req, "expenseUuid", expenseUID.String())
		req = requestWithExpenseAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
		}
	})

	t.Run("returns 200 and expense response", func(t *testing.T) {
		accountUID := uuid.New()
		expenseUID := uuid.New()
		now := time.Date(2026, time.March, 1, 15, 0, 0, 0, time.UTC)
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{
				getByUuidFn: func(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
					return &domain.Expense{
						Uuid:        expenseUID,
						Amount:      999,
						Name:        "Coffee",
						Description: strPtr("Team sync"),
						AccountUuid: accountUID,
						SpentAt:     now,
						CreatedAt:   now,
						UpdatedAt:   now,
					}, nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodGet, "/expense/"+expenseUID.String(), nil)
		req = requestWithExpenseURLParam(req, "expenseUuid", expenseUID.String())
		req = requestWithExpenseAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Get(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}

		var envelope DataResponse[ExpenseResponse]
		if err := json.NewDecoder(rec.Body).Decode(&envelope); err != nil {
			t.Fatalf("failed to decode response JSON: %v", err)
		}
		if envelope.Data.Uuid != expenseUID {
			t.Errorf("uuid = %v, want %v", envelope.Data.Uuid, expenseUID)
		}
		if envelope.Data.AccountUuid != accountUID {
			t.Errorf("account_uuid = %v, want %v", envelope.Data.AccountUuid, accountUID)
		}
	})
}

func TestExpenseHandler_Find(t *testing.T) {
	t.Run("returns 401 when account uuid missing in context", func(t *testing.T) {
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{},
		)

		req := httptest.NewRequest(http.MethodPost, "/expense/find", strings.NewReader(`{}`))
		rec := httptest.NewRecorder()

		handler.Filter(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns 400 for invalid json", func(t *testing.T) {
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{},
		)

		req := httptest.NewRequest(http.MethodPost, "/expense/find", strings.NewReader(`{"limit":10`))
		req = requestWithExpenseAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Filter(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 400 when to is before from", func(t *testing.T) {
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{
				findByFilterFn: func(ctx context.Context, filter query.ExpenseFilter, page query.Pagination) ([]domain.Expense, error) {
					t.Fatal("expense manager should not be called for invalid request")
					return nil, nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodPost, "/expense/find", strings.NewReader(`{
			"from":"2026-03-10",
			"to":"2026-03-01",
			"limit":10,
			"offset":0
		}`))
		req = requestWithExpenseAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Filter(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}

		var errResp ErrorResponse
		if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
			t.Fatalf("failed to decode error response JSON: %v", err)
		}
		if errResp.Error.Message != "to is invalid" {
			t.Fatalf("error.message = %q, want %q", errResp.Error.Message, "to is invalid")
		}
	})

	t.Run("returns 500 when expense manager returns error", func(t *testing.T) {
		accountUID := uuid.New()
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{
				findByFilterFn: func(ctx context.Context, filter query.ExpenseFilter, page query.Pagination) ([]domain.Expense, error) {
					return nil, errors.New("db error")
				},
			},
		)

		req := httptest.NewRequest(http.MethodPost, "/expense/find", strings.NewReader(`{"limit":10,"offset":0}`))
		req = requestWithExpenseAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Filter(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})

	t.Run("returns 200 and expense list", func(t *testing.T) {
		accountUID := uuid.New()
		categoryUID := uuid.New()
		from := time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2026, time.March, 31, 0, 0, 0, 0, time.UTC)
		now := time.Date(2026, time.March, 5, 10, 0, 0, 0, time.UTC)

		var gotFilter query.ExpenseFilter
		var gotPage query.Pagination

		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{
				findByFilterFn: func(ctx context.Context, filter query.ExpenseFilter, page query.Pagination) ([]domain.Expense, error) {
					gotFilter = filter
					gotPage = page
					return []domain.Expense{
						{
							Uuid:         uuid.New(),
							Amount:       4000,
							Name:         "Groceries",
							AccountUuid:  accountUID,
							CategoryUuid: &categoryUID,
							SpentAt:      now,
							CreatedAt:    now,
							UpdatedAt:    now,
						},
					}, nil
				},
			},
		)

		reqBody := `{
			"category_uuid":"` + categoryUID.String() + `",
			"from":"2026-03-01",
			"to":"2026-03-31",
			"limit":25,
			"offset":5
		}`

		req := httptest.NewRequest(http.MethodPost, "/expense/find", strings.NewReader(reqBody))
		req = requestWithExpenseAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Filter(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}

		if gotFilter.AccountUuid != accountUID {
			t.Errorf("filter.AccountUuid = %v, want %v", gotFilter.AccountUuid, accountUID)
		}
		if gotFilter.CategoryUuid == nil || *gotFilter.CategoryUuid != categoryUID {
			t.Errorf("filter.CategoryUuid = %v, want %v", gotFilter.CategoryUuid, categoryUID)
		}
		if gotFilter.From == nil || !gotFilter.From.Equal(from) {
			t.Errorf("filter.From = %v, want %v", gotFilter.From, from)
		}
		if gotFilter.To == nil || !gotFilter.To.Equal(to) {
			t.Errorf("filter.To = %v, want %v", gotFilter.To, to)
		}
		if gotPage != (query.Pagination{Limit: 25, Offset: 5}) {
			t.Errorf("page = %+v, want %+v", gotPage, query.Pagination{Limit: 25, Offset: 5})
		}

		var envelope DataResponse[[]ExpenseResponse]
		if err := json.NewDecoder(rec.Body).Decode(&envelope); err != nil {
			t.Fatalf("failed to decode response JSON: %v", err)
		}
		if len(envelope.Data) != 1 {
			t.Fatalf("len(data) = %d, want 1", len(envelope.Data))
		}
		if envelope.Data[0].AccountUuid != accountUID {
			t.Errorf("data[0].account_uuid = %v, want %v", envelope.Data[0].AccountUuid, accountUID)
		}
	})
}

func TestExpenseHandler_Delete(t *testing.T) {
	t.Run("returns 401 when account uuid missing in context", func(t *testing.T) {
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{},
		)

		req := httptest.NewRequest(http.MethodDelete, "/expense/"+uuid.NewString(), nil)
		req = requestWithExpenseURLParam(req, "expenseUuid", uuid.NewString())
		rec := httptest.NewRecorder()

		handler.Delete(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns 400 for invalid expense uuid", func(t *testing.T) {
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{},
		)

		req := httptest.NewRequest(http.MethodDelete, "/expense/not-a-uuid", nil)
		req = requestWithExpenseURLParam(req, "expenseUuid", "not-a-uuid")
		req = requestWithExpenseAccountUUID(req, uuid.New())
		rec := httptest.NewRecorder()

		handler.Delete(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 404 when expense not found", func(t *testing.T) {
		accountUID := uuid.New()
		expenseUID := uuid.New()
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{
				getByUuidFn: func(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
					return nil, domain.NewExpenseNotFoundErrorByUuid(expenseUuid)
				},
			},
		)

		req := httptest.NewRequest(http.MethodDelete, "/expense/"+expenseUID.String(), nil)
		req = requestWithExpenseURLParam(req, "expenseUuid", expenseUID.String())
		req = requestWithExpenseAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Delete(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("returns 403 when expense belongs to another account", func(t *testing.T) {
		accountUID := uuid.New()
		otherUID := uuid.New()
		expenseUID := uuid.New()
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{
				getByUuidFn: func(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
					return &domain.Expense{
						Uuid:        expenseUID,
						AccountUuid: otherUID,
					}, nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodDelete, "/expense/"+expenseUID.String(), nil)
		req = requestWithExpenseURLParam(req, "expenseUuid", expenseUID.String())
		req = requestWithExpenseAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Delete(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
		}
	})

	t.Run("returns 500 when expense delete fails", func(t *testing.T) {
		accountUID := uuid.New()
		expenseUID := uuid.New()
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{
				getByUuidFn: func(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
					return &domain.Expense{
						Uuid:        expenseUID,
						AccountUuid: accountUID,
					}, nil
				},
				deleteFn: func(ctx context.Context, expenseUuid uuid.UUID) error {
					return errors.New("db error")
				},
			},
		)

		req := httptest.NewRequest(http.MethodDelete, "/expense/"+expenseUID.String(), nil)
		req = requestWithExpenseURLParam(req, "expenseUuid", expenseUID.String())
		req = requestWithExpenseAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Delete(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})

	t.Run("returns 200 when expense deleted", func(t *testing.T) {
		accountUID := uuid.New()
		expenseUID := uuid.New()
		handler := newExpenseHandlerForTest(
			&expenseHandlerAccountRepoMock{},
			&expenseHandlerExpenseRepoMock{
				getByUuidFn: func(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
					return &domain.Expense{
						Uuid:        expenseUID,
						AccountUuid: accountUID,
					}, nil
				},
				deleteFn: func(ctx context.Context, expenseUuid uuid.UUID) error {
					return nil
				},
			},
		)

		req := httptest.NewRequest(http.MethodDelete, "/expense/"+expenseUID.String(), nil)
		req = requestWithExpenseURLParam(req, "expenseUuid", expenseUID.String())
		req = requestWithExpenseAccountUUID(req, accountUID)
		rec := httptest.NewRecorder()

		handler.Delete(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}

		var envelope DataResponse[string]
		if err := json.NewDecoder(rec.Body).Decode(&envelope); err != nil {
			t.Fatalf("failed to decode response JSON: %v", err)
		}
		if envelope.Data != "OK" {
			t.Errorf("data = %q, want %q", envelope.Data, "OK")
		}
	})
}
