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
)

type ExpenseCategoryHandler struct {
	categoryManager *service.ExpenseCategoryManager
	accountManager  *service.AccountManager
	validator       *validator.Validate
}

func NewExpenseCategoryHandler(
	categoryManager *service.ExpenseCategoryManager,
	accountManager *service.AccountManager,
	validator *validator.Validate,
) *ExpenseCategoryHandler {
	return &ExpenseCategoryHandler{
		categoryManager: categoryManager,
		accountManager:  accountManager,
		validator:       validator,
	}
}

func (eh *ExpenseCategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	currentAccountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	var req CreateExpenseCategoryRequest
	if !DecodeJSON(w, r, &req) {
		return
	}

	req.Name = strings.TrimSpace(req.Name)

	if err := eh.validator.Struct(req); err != nil {
		WriteValidationErrors(w, err)
		return
	}

	a, err := eh.accountManager.GetByUuid(ctx, currentAccountUuid)
	if err != nil {
		var notFoundErr domain.AccountNotFoundError
		if errors.As(err, &notFoundErr) {
			slog.ErrorContext(ctx, fmt.Sprintf("failed to get account for create category: %v", err))
			WriteError(w, NotFoundError("account not found"))
			return
		}

		slog.ErrorContext(ctx, fmt.Sprintf("failed to get account for creating expense category: %v", err))
		WriteError(w, InternalError())
		return
	}

	c, err := eh.categoryManager.Create(ctx, service.CreateExpenseCategoryInput{
		Name:        req.Name,
		Description: req.Description,
		AccountUuid: a.Uuid,
	})
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to create expense category: %v", err))
		WriteError(w, InternalError())
		return
	}

	WriteSuccess(w, http.StatusCreated, NewExpenseCategoryResponse(c))
}

func (eh *ExpenseCategoryHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	currentAccountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	categoryUuid, ok := ParseUUIDFromURLParam(w, r, "categoryUuid")
	if !ok {
		return
	}

	c, err := eh.categoryManager.GetByUuid(ctx, categoryUuid)
	if err != nil {
		var notFoundErr domain.ExpenseCategoryNotFoundError
		if errors.As(err, &notFoundErr) {
			WriteError(w, NotFoundError("expense category not found"))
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

	WriteSuccess(w, http.StatusCreated, NewExpenseCategoryResponse(c))
}

func (eh *ExpenseCategoryHandler) FindByAccount(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	currentAccountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	cs, err := eh.categoryManager.FindByAccount(ctx, currentAccountUuid)
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to get list of expense category by account: %v", err))
		WriteError(w, InternalError())
		return
	}

	WriteSuccess(w, http.StatusOK, NewExpenseCategoryResponseList(cs))
}

func (eh *ExpenseCategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	currentAccountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	categoryUuid, ok := ParseUUIDFromURLParam(w, r, "categoryUuid")
	if !ok {
		return
	}

	c, err := eh.categoryManager.GetByUuid(ctx, categoryUuid)
	if err != nil {
		var notFoundErr domain.ExpenseCategoryNotFoundError
		if errors.As(err, &notFoundErr) {
			WriteError(w, NotFoundError("expense category not found"))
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

	err = eh.categoryManager.Delete(ctx, c)
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to delete expense category: %v", err))
		WriteError(w, InternalError())
		return
	}

	WriteSuccess(w, http.StatusOK, "OK")
}
