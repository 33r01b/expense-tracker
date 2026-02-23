package http

import (
	"33r01b/expense-tracker/internal/service"
	"fmt"
	"log/slog"
	"net/http"
)

type AccountHandler struct {
	accountManager *service.AccountManager
}

func NewAccountHandler(accountManager *service.AccountManager) *AccountHandler {
	return &AccountHandler{accountManager: accountManager}
}

func (ah *AccountHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req CreateAccountRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	a, err := ah.accountManager.CreateAccount(ctx, service.CreateAccountInput{
		FirstName:     req.FirstName,
		LastName:      req.LastName,
		Email:         req.Email,
		PlainPassword: req.Password,
	})
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to create account, error: %v", err))

		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, NewAccountResponse(a))
}
