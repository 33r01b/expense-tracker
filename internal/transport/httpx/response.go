package httpx

import (
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/security/auth"
	"time"

	"github.com/google/uuid"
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
	Uuid      uuid.UUID `json:"uuid"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewAccountResponse(a *domain.Account) AccountResponse {
	return AccountResponse{
		Uuid:      a.Uuid,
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
	Uuid        uuid.UUID `json:"uuid"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	AccountUuid uuid.UUID `json:"account_uuid"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func NewExpenseCategoryResponse(c *domain.ExpenseCategory) ExpenseCategoryResponse {
	return ExpenseCategoryResponse{
		Uuid:        c.Uuid,
		Name:        c.Name,
		Description: c.Description,
		AccountUuid: c.AccountUuid,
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

type ExpenseResponse struct {
	Uuid         uuid.UUID  `json:"uuid"`
	Amount       int64      `json:"amount"`
	Name         string     `json:"name"`
	Description  *string    `json:"description"`
	AccountUuid  uuid.UUID  `json:"account_uuid"`
	CategoryUuid *uuid.UUID `json:"category_uuid"`
	SpentAt      string     `json:"spent_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func NewExpenseResponse(e *domain.Expense) ExpenseResponse {
	return ExpenseResponse{
		Uuid:         e.Uuid,
		Amount:       e.Amount,
		Name:         e.Name,
		Description:  e.Description,
		AccountUuid:  e.AccountUuid,
		CategoryUuid: e.CategoryUuid,
		SpentAt:      e.SpentAt.Format("2006-01-02"),
		CreatedAt:    e.CreatedAt,
		UpdatedAt:    e.UpdatedAt,
	}
}

func NewExpenseResponseList(es []domain.Expense) []ExpenseResponse {
	list := make([]ExpenseResponse, 0, len(es))

	for _, e := range es {
		list = append(list, NewExpenseResponse(&e))
	}

	return list
}
