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
)

type AccountHandler struct {
	accountManager  *service.AccountManager
	securityManager *security.Manager
}

func NewAccountHandler(
	accountManager *service.AccountManager,
	securityManager *security.Manager,
) *AccountHandler {
	return &AccountHandler{accountManager: accountManager, securityManager: securityManager}
}

func (ah *AccountHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req CreateAccountRequest
	if !DecodeJSON(w, r, &req) {
		return
	}

	if err := validateCreateAccountRequest(req); err != nil {
		WriteError(w, err)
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
		if isAccountInputErr(err) {
			WriteError(w, BadRequestError(err.Error(), nil))
			return
		}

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

// TODO refactor
func validateCreateAccountRequest(req CreateAccountRequest) error {
	if strings.TrimSpace(req.FirstName) == "" {
		return BadRequestError("first_name is required", nil)
	}
	if strings.TrimSpace(req.LastName) == "" {
		return BadRequestError("last_name is required", nil)
	}
	email := strings.TrimSpace(req.Email)
	if email == "" {
		return BadRequestError("email is required", nil)
	}
	if !strings.Contains(email, "@") {
		return BadRequestError("email is invalid", nil)
	}
	if strings.TrimSpace(req.Password) == "" {
		return BadRequestError("password is required", nil)
	}

	return nil
}

func isAccountInputErr(err error) bool {
	return errors.Is(err, domain.ErrAccountFirstNameRequired) ||
		errors.Is(err, domain.ErrAccountLastNameRequired) ||
		errors.Is(err, domain.ErrAccountEmailRequired) ||
		errors.Is(err, domain.ErrAccountPasswordHashRequired)
}
