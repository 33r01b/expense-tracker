package httpx

import (
	"errors"
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/logger"
	"github.com/33r01b/expense-tracker/internal/query"
	"github.com/33r01b/expense-tracker/internal/security"
	"github.com/33r01b/expense-tracker/internal/usecase"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

type ExpenseCategoryHandler struct {
	create        *usecase.CreateExpenseCategory
	update        *usecase.UpdateExpenseCategory
	delete        *usecase.DeleteExpenseCategory
	getByUuid     *query.GetExpenseCategoryByUuid
	findByAccount *query.FindExpenseCategoryByAccount
	validator     *validator.Validate
}

func NewExpenseCategoryHandler(
	create *usecase.CreateExpenseCategory,
	update *usecase.UpdateExpenseCategory,
	delete *usecase.DeleteExpenseCategory,
	getByUuid *query.GetExpenseCategoryByUuid,
	findByAccount *query.FindExpenseCategoryByAccount,
	validator *validator.Validate,
) *ExpenseCategoryHandler {
	return &ExpenseCategoryHandler{
		create:        create,
		update:        update,
		delete:        delete,
		getByUuid:     getByUuid,
		findByAccount: findByAccount,
		validator:     validator,
	}
}

func (h *ExpenseCategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)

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

	if err := h.validator.Struct(req); err != nil {
		WriteValidationErrors(w, err)
		return
	}

	c, err := h.create.Execute(ctx, usecase.CreateExpenseCategoryInput{
		AccountUuid: accountUuid,
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		var accountNotFoundErr domain.AccountNotFoundError
		var alreadyExistsErr domain.ExpenseCategoryAlreadyExistsError
		switch {
		case errors.As(err, &accountNotFoundErr):
			WriteError(w, BadRequestError("account not found", nil))
			return
		case errors.As(err, &alreadyExistsErr):
			WriteError(w, ConflictError("expense category already exists", nil))
			return
		default:
			log.ErrorContext(ctx, "failed to create expense category", slog.String("error", err.Error()))
			WriteError(w, InternalError())
			return
		}
	}

	WriteSuccess(w, http.StatusCreated, NewExpenseCategoryResponse(c))
}

func (h *ExpenseCategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)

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

	if err := h.validator.Struct(req); err != nil {
		WriteValidationErrors(w, err)
		return
	}

	c, err := h.update.Execute(ctx, usecase.UpdateExpenseCategoryInput{
		AccountUuid:  accountUuid,
		CategoryUuid: categoryUuid,
		Name:         req.Name,
		Description:  req.Description,
	})
	if err != nil {
		var notFoundErr domain.ExpenseCategoryNotFoundError
		var alreadyExistsErr domain.ExpenseCategoryAlreadyExistsError
		switch {
		case errors.As(err, &notFoundErr):
			WriteError(w, NotFoundError("expense category not found"))
			return
		case errors.As(err, &alreadyExistsErr):
			WriteError(w, ConflictError("expense category already exists", nil))
			return
		case errors.Is(err, security.ErrForbidden):
			WriteError(w, ForbiddenError(http.StatusText(http.StatusForbidden), nil))
			return
		default:
			log.ErrorContext(ctx, "failed to update expense category", slog.String("error", err.Error()))
			WriteError(w, InternalError())
			return
		}
	}

	WriteSuccess(w, http.StatusOK, NewExpenseCategoryResponse(c))
}

func (h *ExpenseCategoryHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	accountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	categoryUuid, ok := ParseUuidFromURLParam(w, r, "categoryUuid")
	if !ok {
		return
	}

	c, err := h.getByUuid.Execute(ctx, accountUuid, categoryUuid)
	if err != nil {
		var notFoundErr domain.ExpenseCategoryNotFoundError
		switch {
		case errors.As(err, &notFoundErr):
			WriteError(w, NotFoundError("expense category not found"))
			return
		case errors.Is(err, security.ErrForbidden):
			WriteError(w, ForbiddenError(http.StatusText(http.StatusForbidden), nil))
			return
		default:
			log.ErrorContext(ctx, "failed to get expense category", slog.String("error", err.Error()))
			WriteError(w, InternalError())
			return
		}
	}

	WriteSuccess(w, http.StatusOK, NewExpenseCategoryResponse(c))
}

func (h *ExpenseCategoryHandler) FindByAccount(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	accountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	cs, err := h.findByAccount.Execute(ctx, accountUuid)
	if err != nil {
		log.ErrorContext(ctx, "failed to get list of expense category by account", slog.String("error", err.Error()))
		WriteError(w, InternalError())
		return
	}

	WriteSuccess(w, http.StatusOK, NewExpenseCategoryResponseList(cs))
}

func (h *ExpenseCategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	accountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	categoryUuid, ok := ParseUuidFromURLParam(w, r, "categoryUuid")
	if !ok {
		return
	}

	err := h.delete.Execute(ctx, accountUuid, categoryUuid)
	if err != nil {
		var notFoundErr domain.ExpenseCategoryNotFoundError
		switch {
		case errors.As(err, &notFoundErr):
			WriteError(w, NotFoundError("expense category not found"))
			return
		case errors.Is(err, security.ErrForbidden):
			WriteError(w, ForbiddenError(http.StatusText(http.StatusForbidden), nil))
			return
		default:
			log.ErrorContext(ctx, "failed to delete expense category", slog.String("error", err.Error()))
			WriteError(w, InternalError())
			return
		}
	}

	WriteSuccess(w, http.StatusOK, "OK")
}
