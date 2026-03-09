package httpx

import (
	"errors"
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/logger"
	"github.com/33r01b/expense-tracker/internal/query"
	"github.com/33r01b/expense-tracker/internal/security"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

type AuthHandler struct {
	securityManager   *security.Manager
	getAccountByEmail *query.GetAccountByEmail
	validator         *validator.Validate
}

func NewAuthHandler(
	getAccountByEmail *query.GetAccountByEmail,
	securityManager *security.Manager,
	validator *validator.Validate,
) *AuthHandler {
	return &AuthHandler{
		getAccountByEmail: getAccountByEmail,
		securityManager:   securityManager,
		validator:         validator,
	}
}

func (ah *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	var req LoginRequest
	if !DecodeJSON(w, r, &req) {
		return
	}

	req.Email = strings.TrimSpace(req.Email)
	req.Email = strings.ToLower(req.Email)
	req.Password = strings.TrimSpace(req.Password)

	if err := ah.validator.Struct(req); err != nil {
		WriteValidationErrors(w, err)
		return
	}

	a, err := ah.getAccountByEmail.Execute(ctx, req.Email)
	if err != nil {
		var notFoundErr domain.AccountNotFoundError
		if errors.As(err, &notFoundErr) {
			WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
			return
		}

		log.ErrorContext(ctx, "failed to login", slog.String("error", err.Error()))
		WriteError(w, InternalError())
		return
	}

	isSamePassword, err := ah.securityManager.ComparePassword(a.PasswordHash, req.Password)
	if err != nil {
		log.ErrorContext(ctx, "failed to compare password for login", slog.String("error", err.Error()))
		WriteError(w, InternalError())
		return
	}

	if !isSamePassword {
		WriteError(w, UnauthorizedError(http.StatusText(http.StatusUnauthorized), nil))
		return
	}

	token, err := ah.securityManager.GenerateToken(a.Uuid)
	if err != nil {
		log.ErrorContext(ctx, "failed to generate token for login", slog.String("error", err.Error()))
		WriteError(w, InternalError())
		return
	}

	WriteSuccess(w, http.StatusOK, NewAuthTokenResponse(token))
}
