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
	validator       *validator.Validate
}

func NewExpenseCategoryHandler(
	categoryManager *service.ExpenseCategoryManager,
	validator *validator.Validate,
) *ExpenseCategoryHandler {
	return &ExpenseCategoryHandler{
		categoryManager: categoryManager,
		validator:       validator,
	}
}

func (eh *ExpenseCategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	accountUuid, ok := ParseAccountUuidFromContext(ctx)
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

	c, err := eh.categoryManager.Create(ctx, accountUuid, service.CreateExpenseCategoryInput{
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		var accountNotFoundErr domain.AccountNotFoundError
		switch {
		case errors.As(err, &accountNotFoundErr):
			WriteError(w, BadRequestError("account not found", nil))
			return
		default:
			slog.ErrorContext(ctx, fmt.Sprintf("failed to create expense category: %v", err))
			WriteError(w, InternalError())
			return
		}
	}

	WriteSuccess(w, http.StatusCreated, NewExpenseCategoryResponse(c))
}

func (eh *ExpenseCategoryHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	accountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	categoryUuid, ok := ParseUuidFromURLParam(w, r, "categoryUuid")
	if !ok {
		return
	}

	c, err := eh.categoryManager.GetByUuid(ctx, accountUuid, categoryUuid)
	if err != nil {
		var notFoundErr domain.ExpenseCategoryNotFoundError
		switch {
		case errors.As(err, &notFoundErr):
			WriteError(w, NotFoundError("expense category not found"))
			return
		case errors.Is(err, domain.ErrForbidden):
			WriteError(w, ForbiddenError(http.StatusText(http.StatusForbidden), nil))
			return
		default:
			slog.ErrorContext(ctx, fmt.Sprintf("failed to get expense category: %v", err))
			WriteError(w, InternalError())
			return
		}
	}

	WriteSuccess(w, http.StatusCreated, NewExpenseCategoryResponse(c))
}

func (eh *ExpenseCategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	accountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	categoryUuid, ok := ParseUuidFromURLParam(w, r, "categoryUuid")
	if !ok {
		return
	}

	var req UpdateExpenseCategoryRequest
	if !DecodeJSON(w, r, &req) {
		return
	}

	if req.Name != nil {
		trimmedName := strings.TrimSpace(*req.Name)
		req.Name = &trimmedName
	}

	if err := eh.validator.Struct(req); err != nil {
		WriteValidationErrors(w, err)
		return
	}

	c, err := eh.categoryManager.Update(ctx, accountUuid, categoryUuid, service.UpdateExpenseCategoryInput{
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		var notFoundErr domain.ExpenseCategoryNotFoundError
		switch {
		case errors.As(err, &notFoundErr):
			WriteError(w, NotFoundError("expense category not found"))
			return
		case errors.Is(err, domain.ErrForbidden):
			WriteError(w, ForbiddenError(http.StatusText(http.StatusForbidden), nil))
			return
		default:
			slog.ErrorContext(ctx, fmt.Sprintf("failed to update expense category: %v", err))
			WriteError(w, InternalError())
			return
		}
	}

	WriteSuccess(w, http.StatusOK, NewExpenseCategoryResponse(c))
}

func (eh *ExpenseCategoryHandler) FindByAccount(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	accountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	cs, err := eh.categoryManager.FindByAccount(ctx, accountUuid)
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to get list of expense category by account: %v", err))
		WriteError(w, InternalError())
		return
	}

	WriteSuccess(w, http.StatusOK, NewExpenseCategoryResponseList(cs))
}

func (eh *ExpenseCategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	accountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	categoryUuid, ok := ParseUuidFromURLParam(w, r, "categoryUuid")
	if !ok {
		return
	}

	err := eh.categoryManager.Delete(ctx, accountUuid, categoryUuid)
	if err != nil {
		var notFoundErr domain.ExpenseCategoryNotFoundError
		switch {
		case errors.As(err, &notFoundErr):
			WriteError(w, NotFoundError("expense category not found"))
			return
		case errors.Is(err, domain.ErrForbidden):
			WriteError(w, ForbiddenError(http.StatusText(http.StatusForbidden), nil))
			return
		default:
			slog.ErrorContext(ctx, fmt.Sprintf("failed to delete expense category: %v", err))
			WriteError(w, InternalError())
			return
		}
	}

	WriteSuccess(w, http.StatusOK, "OK")
}
