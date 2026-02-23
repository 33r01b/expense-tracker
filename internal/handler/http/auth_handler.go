package http

import (
	"33r01b/expense-tracker/internal/config"
	"33r01b/expense-tracker/internal/domain"
	"33r01b/expense-tracker/internal/security/auth"
	"33r01b/expense-tracker/internal/security/password"
	"33r01b/expense-tracker/internal/service"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
)

type AuthHandler struct {
	cfg            *config.SecurityConfig
	accountManager *service.AccountManager
}

func NewAuthHandler(cfg *config.SecurityConfig, accountManager *service.AccountManager) *AuthHandler {
	return &AuthHandler{cfg: cfg, accountManager: accountManager}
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

	isSamePassword, err := password.Compare(a.PasswordHash, req.Password)
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to compare password for login, error: %v", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if !isSamePassword {
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	j := auth.NewJWT(ah.cfg)
	token, exp, err := j.GenerateToken(a.Uuid)
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to generate token for login, error: %v", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, TokenResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		Exp:         exp,
	})
}
