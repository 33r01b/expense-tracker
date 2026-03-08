package httpx

import (
	"33r01b/expense-tracker/internal/domain"
	"33r01b/expense-tracker/internal/security"
	"33r01b/expense-tracker/internal/service"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

type AccountHandler struct {
	accountManager  *service.AccountManager
	securityManager *security.Manager
	validator       *validator.Validate
}

func NewAccountHandler(
	accountManager *service.AccountManager,
	securityManager *security.Manager,
	validator *validator.Validate,
) *AccountHandler {
	return &AccountHandler{
		accountManager:  accountManager,
		securityManager: securityManager,
		validator:       validator,
	}
}

func (ah *AccountHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req CreateAccountRequest
	if !DecodeJSON(w, r, &req) {
		return
	}

	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Email = strings.TrimSpace(req.Email)

	if err := ah.validator.Struct(req); err != nil {
		WriteValidationErrors(w, err)
		return
	}

	passwordHash, err := ah.securityManager.HashPassword(req.Password)
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to hash account password: %v", err))
		WriteError(w, InternalError())
		return
	}

	a, err := ah.accountManager.Create(ctx, service.CreateAccountInput{
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Email:        req.Email,
		PasswordHash: passwordHash,
	})
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to create account: %v", err))
		WriteError(w, InternalError())
		return
	}

	token, err := ah.securityManager.GenerateToken(a.Uuid)
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to generate token, after account was created: %v", err))
		WriteError(w, InternalError())
		return
	}

	WriteSuccess(w, http.StatusCreated, CreateAccountResponse{
		Account: NewAccountResponse(a),
		Token:   NewAuthTokenResponse(token),
	})
}

func (ah *AccountHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	currentAccountUuid, ok := ParseAccountUuidFromContext(ctx)
	if !ok {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	accountUuid, ok := ParseUUIDFromURLParam(w, r, "accountUuid")
	if !ok {
		return
	}

	if currentAccountUuid != accountUuid {
		WriteError(w, ForbiddenError(http.StatusText(http.StatusForbidden), nil))
		return
	}

	a, err := ah.accountManager.GetByUuid(ctx, accountUuid)
	if err != nil {
		var notFoundErr domain.AccountNotFoundError
		if errors.As(err, &notFoundErr) {
			WriteError(w, NotFoundError("account not found"))
			return
		}

		slog.ErrorContext(ctx, fmt.Sprintf("failed to get account, error: %v", err))
		WriteError(w, InternalError())
		return
	}

	WriteSuccess(w, http.StatusOK, NewAccountResponse(a))
}
