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
	"github.com/google/uuid"
)

type ExpenseHandler struct {
	create       *usecase.CreateExpense
	update       *usecase.UpdateExpense
	delete       *usecase.DeleteExpense
	getByUuid    *query.GetExpenseByUuid
	findByFilter *query.FindExpenseByFilter
	validator    *validator.Validate
}

func NewExpenseHandler(
	create *usecase.CreateExpense,
	update *usecase.UpdateExpense,
	delete *usecase.DeleteExpense,
	getByUuid *query.GetExpenseByUuid,
	findByFilter *query.FindExpenseByFilter,
	validator *validator.Validate,
) *ExpenseHandler {
	return &ExpenseHandler{
		create:       create,
		update:       update,
		delete:       delete,
		getByUuid:    getByUuid,
		findByFilter: findByFilter,
		validator:    validator,
	}
}

func (h *ExpenseHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	accountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	var req CreateExpenseRequest
	if !DecodeJSON(w, r, &req) {
		return
	}

	req.Name = strings.TrimSpace(req.Name)

	if err := h.validator.Struct(req); err != nil {
		WriteValidationErrors(w, err)
		return
	}

	if req.CategoryUuid != nil && *req.CategoryUuid == uuid.Nil {
		WriteError(w, BadRequestError("category_uuid is invalid", nil))
		return
	}

	e, err := h.create.Execute(ctx, usecase.CreateExpenseInput{
		AccountUuid:  accountUuid,
		Amount:       req.Amount,
		Name:         req.Name,
		Description:  req.Description,
		CategoryUuid: req.CategoryUuid,
		SpentAt:      req.SpentAt,
	})
	if err != nil {
		var accountNotFoundErr domain.AccountNotFoundError
		var categoryNotFoundErr domain.ExpenseCategoryNotFoundError

		switch {
		case errors.As(err, &accountNotFoundErr):
			WriteError(w, BadRequestError("account not found", nil))
			return
		case errors.As(err, &categoryNotFoundErr):
			WriteError(w, BadRequestError("expense category not found", nil))
			return
		case errors.Is(err, security.ErrForbidden):
			WriteError(w, ForbiddenError(http.StatusText(http.StatusForbidden), nil))
			return
		default:
			log.ErrorContext(ctx, "failed to create expense", slog.String("error", err.Error()))
			WriteError(w, InternalError())
			return
		}
	}

	WriteSuccess(w, http.StatusCreated, NewExpenseResponse(e))
}

func (h *ExpenseHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	accountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	expenseUuid, ok := ParseUuidFromURLParam(w, r, "expenseUuid")
	if !ok {
		return
	}

	var req UpdateExpenseRequest
	if !DecodeJSON(w, r, &req) {
		return
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		req.Name = &name
	}

	if err := h.validator.Struct(req); err != nil {
		WriteValidationErrors(w, err)
		return
	}

	e, err := h.update.Execute(ctx, usecase.UpdateExpenseInput{
		AccountUuid:  accountUuid,
		ExpenseUuid:  expenseUuid,
		Amount:       req.Amount,
		Name:         req.Name,
		Description:  req.Description,
		CategoryUuid: req.CategoryUuid,
		SpentAt:      req.SpentAt,
	})
	if err != nil {
		var accountNotFoundErr domain.AccountNotFoundError
		var categoryNotFoundErr domain.ExpenseCategoryNotFoundError

		switch {
		case errors.As(err, &accountNotFoundErr):
			WriteError(w, BadRequestError("account not found", nil))
			return
		case errors.As(err, &categoryNotFoundErr):
			WriteError(w, BadRequestError("expense category not found", nil))
			return
		case errors.Is(err, security.ErrForbidden):
			WriteError(w, ForbiddenError(http.StatusText(http.StatusForbidden), nil))
			return
		default:
			log.ErrorContext(ctx, "failed to update expense", slog.String("error", err.Error()))
			WriteError(w, InternalError())
			return
		}
	}

	WriteSuccess(w, http.StatusOK, NewExpenseResponse(e))
}

func (h *ExpenseHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	accountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	expenseUuid, ok := ParseUuidFromURLParam(w, r, "expenseUuid")
	if !ok {
		return
	}

	e, err := h.getByUuid.Execute(ctx, accountUuid, expenseUuid)
	if err != nil {
		var notFoundErr domain.ExpenseNotFoundError
		switch {
		case errors.As(err, &notFoundErr):
			WriteError(w, NotFoundError("expense not found"))
			return
		case errors.Is(err, security.ErrForbidden):
			WriteError(w, ForbiddenError(http.StatusText(http.StatusForbidden), nil))
			return
		default:
			log.ErrorContext(ctx, "failed to get expense", slog.String("error", err.Error()))
			WriteError(w, InternalError())
			return
		}
	}

	WriteSuccess(w, http.StatusOK, NewExpenseResponse(e))
}

func (h *ExpenseHandler) Filter(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	currentAccountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	var req FilterExpenseRequest
	if !DecodeJSON(w, r, &req) {
		return
	}

	if err := h.validator.Struct(req); err != nil {
		WriteValidationErrors(w, err)
		return
	}

	es, err := h.findByFilter.Execute(
		ctx,
		query.ExpenseFilter{
			AccountUuid:  currentAccountUuid,
			CategoryUuid: req.CategoryUuid,
			From:         req.From,
			To:           req.To,
		},
		query.Pagination{
			Limit:  req.Limit,
			Offset: req.Offset,
		},
	)
	if err != nil {
		log.ErrorContext(ctx, "failed to filter expenses", slog.String("error", err.Error()))
		WriteError(w, InternalError())
		return
	}

	WriteSuccess(w, http.StatusOK, NewExpenseResponseList(es))
}

func (h *ExpenseHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	currentAccountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	expenseUuid, ok := ParseUuidFromURLParam(w, r, "expenseUuid")
	if !ok {
		return
	}

	err := h.delete.Execute(ctx, currentAccountUuid, expenseUuid)
	if err != nil {
		var notFoundErr domain.ExpenseNotFoundError
		switch {
		case errors.As(err, &notFoundErr):
			WriteError(w, NotFoundError("expense not found"))
			return
		case errors.Is(err, security.ErrForbidden):
			WriteError(w, ForbiddenError(http.StatusText(http.StatusForbidden), nil))
			return
		default:
			log.ErrorContext(ctx, "failed to delete expense", slog.String("error", err.Error()))
			WriteError(w, InternalError())
			return
		}
	}

	WriteSuccess(w, http.StatusOK, "OK")
}
