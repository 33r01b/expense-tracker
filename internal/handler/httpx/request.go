package httpx

import (
	"time"

	"github.com/google/uuid"
)

type CreateAccountRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type CreateExpenseCategoryRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreateExpenseRequest struct {
	Amount       int64      `json:"amount"`
	Name         string     `json:"name"`
	Description  string     `json:"description"`
	CategoryUuid *uuid.UUID `json:"category_uuid"`
	SpentAt      time.Time  `json:"spent_at"`
}

type FilterExpenseRequest struct {
	CategoryUuid *uuid.UUID `json:"category_uuid"`
	From         *time.Time `json:"from"`
	To           *time.Time `json:"to"`
	Limit        int        `json:"limit"`
	Offset       int        `json:"offset"`
}
