package http

import (
	"33r01b/expense-tracker/internal/domain"
	"33r01b/expense-tracker/internal/security"
	"33r01b/expense-tracker/internal/service"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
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
	if !decodeJSON(w, r, &req) {
		return
	}

	passwordHash, err := ah.securityManager.HashPassword(req.Password)
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to hash account password, error: %v", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	a, err := ah.accountManager.CreateAccount(ctx, service.CreateAccountInput{
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Email:        req.Email,
		PasswordHash: passwordHash,
	})
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to create account, error: %v", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	token, err := ah.securityManager.GenerateToken(a.Uuid)
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to generate token, after account was created, error: %v", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, CreateAccountResponse{
		Account: NewAccountResponse(a),
		Token:   NewAuthTokenResponse(token),
	})
}

func (ah *AccountHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	accountUuid, ok := parseUUIDFromURLParam(w, r, "accountUuid")
	if !ok {
		return
	}

	currentAccountUuid, ok := parseAccountUuidFromContext(r)
	if !ok {
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	if currentAccountUuid != accountUuid {
		http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
		return
	}

	a, err := ah.accountManager.GetByUuid(ctx, accountUuid)
	if err != nil {
		var notFoundErr domain.AccountNotFoundError
		if errors.As(err, &notFoundErr) {
			http.NotFound(w, r)
			return
		}

		slog.ErrorContext(ctx, fmt.Sprintf("failed to get account, error: %v", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, NewAccountResponse(a))
}
