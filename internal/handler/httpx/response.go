package httpx

import (
	"33r01b/expense-tracker/internal/domain"
	"33r01b/expense-tracker/internal/security/auth"
	"time"
)

type DataResponse[T any] struct {
	Data T `json:"data"`
}

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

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
	UpdatedAt time.Time `json:"updated_at"`
}

func NewAccountResponse(a *domain.Account) AccountResponse {
	return AccountResponse{
		Uuid:      a.Uuid.String(),
		FirstName: a.FirstName,
		LastName:  a.LastName,
		Email:     a.Email,
		CreatedAt: a.CreatedAt,
		UpdatedAt: a.UpdatedAt,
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

type ExpenseCategoryResponse struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	AccountUuid string    `json:"account_uuid"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func NewExpenseCategoryResponse(c *domain.ExpenseCategory) ExpenseCategoryResponse {
	return ExpenseCategoryResponse{
		Name:        c.Name,
		Description: c.Description,
		AccountUuid: c.AccountUuid.String(),
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}

func NewExpenseCategoryResponseList(cs []domain.ExpenseCategory) []ExpenseCategoryResponse {
	list := make([]ExpenseCategoryResponse, 0, len(cs))

	for _, c := range cs {
		list = append(list, NewExpenseCategoryResponse(&c))
	}

	return list
}
