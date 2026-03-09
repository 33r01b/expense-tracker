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

type AccountHandler struct {
	create          *usecase.CreateAccount
	getByUuid       *query.GetAccountByUuid
	securityManager *security.Manager
	validator       *validator.Validate
}

func NewAccountHandler(
	create *usecase.CreateAccount,
	getByUuid *query.GetAccountByUuid,
	securityManager *security.Manager,
	validator *validator.Validate,
) *AccountHandler {
	return &AccountHandler{
		create:          create,
		getByUuid:       getByUuid,
		securityManager: securityManager,
		validator:       validator,
	}
}

func (h *AccountHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	var req CreateAccountRequest
	if !DecodeJSON(w, r, &req) {
		return
	}

	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Email = strings.TrimSpace(req.Email)

	if err := h.validator.Struct(req); err != nil {
		WriteValidationErrors(w, err)
		return
	}

	a, err := h.create.Execute(ctx, usecase.CreateAccountInput{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Password:  req.Password,
	})
	if err != nil {
		var alreadyExistsErr domain.AccountAlreadyExistsError
		switch {
		case errors.As(err, &alreadyExistsErr):
			WriteError(w, ConflictError("account already exists", nil))
			return
		default:
			log.ErrorContext(ctx, "failed to create account", slog.String("error", err.Error()))
			WriteError(w, InternalError())
			return
		}
	}

	token, err := h.securityManager.GenerateToken(a.Uuid)
	if err != nil {
		log.ErrorContext(ctx, "failed to generate token, after account was created", slog.String("error", err.Error()))
		WriteError(w, InternalError())
		return
	}

	WriteSuccess(w, http.StatusCreated, CreateAccountResponse{
		Account: NewAccountResponse(a),
		Token:   NewAuthTokenResponse(token),
	})
}

func (h *AccountHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	accountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	a, err := h.getByUuid.Execute(ctx, accountUuid)
	if err != nil {
		var notFoundErr domain.AccountNotFoundError
		if errors.As(err, &notFoundErr) {
			WriteError(w, NotFoundError("account not found"))
			return
		}

		log.ErrorContext(ctx, "failed to get account", slog.String("error", err.Error()))
		WriteError(w, InternalError())
		return
	}

	WriteSuccess(w, http.StatusOK, NewAccountResponse(a))
}
