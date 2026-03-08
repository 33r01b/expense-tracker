package httpx

import (
	"33r01b/expense-tracker/internal/domain"
	"33r01b/expense-tracker/internal/service"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type ExpenseHandler struct {
	expenseManager  *service.ExpenseManager
	accountManager  *service.AccountManager
	categoryManager *service.ExpenseCategoryManager
	validator       *validator.Validate
}

func NewExpenseHandler(
	expenseManager *service.ExpenseManager,
	accountManager *service.AccountManager,
	categoryManager *service.ExpenseCategoryManager,
	validator *validator.Validate,
) *ExpenseHandler {
	return &ExpenseHandler{
		expenseManager:  expenseManager,
		accountManager:  accountManager,
		categoryManager: categoryManager,
		validator:       validator,
	}
}

func (eh *ExpenseHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	currentAccountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	var req CreateExpenseRequest
	if !DecodeJSON(w, r, &req) {
		return
	}

	req.Name = strings.TrimSpace(req.Name)

	if err := eh.validator.Struct(req); err != nil {
		WriteValidationErrors(w, err)
		return
	}

	if req.CategoryUuid != nil && *req.CategoryUuid == uuid.Nil {
		WriteError(w, BadRequestError("category_uuid is invalid", nil))
		return
	}

	if req.CategoryUuid != nil {
		c, err := eh.categoryManager.GetByUuid(ctx, *req.CategoryUuid)
		if err != nil {
			var notFoundErr domain.ExpenseCategoryNotFoundError
			if errors.As(err, &notFoundErr) {
				WriteError(w, BadRequestError("expense category not found", nil))
				return
			}

			slog.ErrorContext(ctx, fmt.Sprintf("failed to get expense category: %v", err))
			WriteError(w, InternalError())
			return
		}

		if c.AccountUuid != currentAccountUuid {
			WriteError(w, ForbiddenError(http.StatusText(http.StatusForbidden), nil))
			return
		}
	}

	a, err := eh.accountManager.GetByUuid(ctx, currentAccountUuid)
	if err != nil {
		var notFoundErr domain.AccountNotFoundError
		if errors.As(err, &notFoundErr) {
			slog.ErrorContext(ctx, fmt.Sprintf("failed to get account for create expense: %v", err))
			WriteError(w, NotFoundError("account not found"))
			return
		}

		slog.ErrorContext(ctx, fmt.Sprintf("failed to get account for creating expense: %v", err))
		WriteError(w, InternalError())
		return
	}

	e, err := eh.expenseManager.Create(ctx, service.CreateExpenseInput{
		Amount:       req.Amount,
		Name:         req.Name,
		Description:  req.Description,
		AccountUuid:  a.Uuid,
		CategoryUuid: req.CategoryUuid,
		SpentAt:      req.SpentAt,
	})
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to create expense: %v", err))
		WriteError(w, InternalError())
		return
	}

	WriteSuccess(w, http.StatusCreated, NewExpenseResponse(e))
}

func (eh *ExpenseHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	currentAccountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	expenseUuid, ok := ParseUUIDFromURLParam(w, r, "expenseUuid")
	if !ok {
		return
	}

	e, err := eh.expenseManager.GetByUuid(ctx, expenseUuid)
	if err != nil {
		var notFoundErr domain.ExpenseNotFoundError
		if errors.As(err, &notFoundErr) {
			WriteError(w, NotFoundError("expense not found"))
			return
		}

		slog.ErrorContext(ctx, fmt.Sprintf("failed to get expense: %v", err))
		WriteError(w, InternalError())
		return
	}

	if e.AccountUuid != currentAccountUuid {
		WriteError(w, ForbiddenError(http.StatusText(http.StatusForbidden), nil))
		return
	}

	WriteSuccess(w, http.StatusCreated, NewExpenseResponse(e))
}

func (eh *ExpenseHandler) Filter(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	currentAccountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	var req FilterExpenseRequest
	if !DecodeJSON(w, r, &req) {
		return
	}

	if err := eh.validator.Struct(req); err != nil {
		WriteValidationErrors(w, err)
		return
	}

	es, err := eh.expenseManager.FindByFilter(
		ctx,
		service.ExpenseFilter{
			AccountUuid:  currentAccountUuid,
			CategoryUuid: req.CategoryUuid,
			From:         req.From,
			To:           req.To,
		},
		service.Pagination{
			Limit:  req.Limit,
			Offset: req.Offset,
		},
	)
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to filter expenses: %v", err))
		WriteError(w, InternalError())
		return
	}

	WriteSuccess(w, http.StatusCreated, NewExpenseResponseList(es))
}

func (eh *ExpenseHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	currentAccountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	expenseUuid, ok := ParseUUIDFromURLParam(w, r, "expenseUuid")
	if !ok {
		return
	}

	e, err := eh.expenseManager.GetByUuid(ctx, expenseUuid)
	if err != nil {
		var notFoundErr domain.ExpenseNotFoundError
		if errors.As(err, &notFoundErr) {
			WriteError(w, NotFoundError("expense not found"))
			return
		}

		slog.ErrorContext(ctx, fmt.Sprintf("failed to get expense: %v", err))
		WriteError(w, InternalError())
		return
	}

	if e.AccountUuid != currentAccountUuid {
		WriteError(w, ForbiddenError(http.StatusText(http.StatusForbidden), nil))
		return
	}

	err = eh.expenseManager.Delete(ctx, e)
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to delete expense: %v", err))
		WriteError(w, InternalError())
		return
	}

	WriteSuccess(w, http.StatusOK, "OK")
}
