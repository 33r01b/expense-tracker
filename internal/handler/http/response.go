package http

import (
	"33r01b/expense-tracker/internal/domain"
	"33r01b/expense-tracker/internal/security/auth"
	"time"
)

type CreateAccountResponse struct {
	Account AccountResponse
	Token   AuthTokenResponse
}

type AccountResponse struct {
	Uuid      string    `json:"uuid"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func NewAccountResponse(a *domain.Account) AccountResponse {
	return AccountResponse{
		Uuid:      a.Uuid.String(),
		FirstName: a.FirstName,
		LastName:  a.LastName,
		Email:     a.Email,
		CreatedAt: a.CreatedAt,
	}
}

type AuthTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Exp         int64  `json:"exp"`
}

func NewAuthTokenResponse(t *auth.Token) AuthTokenResponse {
	return AuthTokenResponse{
		AccessToken: t.AccessToken,
		TokenType:   t.TokenType,
		Exp:         t.Exp,
	}
}
