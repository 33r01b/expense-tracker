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

type AuthHandler struct {
	accountManager  *service.AccountManager
	securityManager *security.Manager
}

func NewAuthHandler(accountManager *service.AccountManager, securityManager *security.Manager) *AuthHandler {
	return &AuthHandler{securityManager: securityManager, accountManager: accountManager}
}

func (ah *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req LoginRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	a, err := ah.accountManager.GetByEmail(ctx, req.Email)
	if err != nil {
		var notFoundErr domain.AccountNotFoundError
		if errors.As(err, &notFoundErr) {
			http.NotFound(w, r)
			return
		}

		slog.ErrorContext(ctx, fmt.Sprintf("failed to login, error: %v", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	isSamePassword, err := ah.securityManager.ComparePassword(a.PasswordHash, req.Password)
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to compare password for login, error: %v", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if !isSamePassword {
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	token, err := ah.securityManager.GenerateToken(a.Uuid)
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to generate token for login, error: %v", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, NewAuthTokenResponse(token))
}
