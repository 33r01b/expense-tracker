package httpx

import (
	"33r01b/expense-tracker/internal/types"
	"time"

	"github.com/google/uuid"
)

type CreateAccountRequest struct {
	FirstName string `json:"first_name" validate:"required"`
	LastName  string `json:"last_name" validate:"required"`
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type CreateExpenseCategoryRequest struct {
	Name        string `json:"name" validate:"required"`
	Description *string `json:"description"`
}

type UpdateExpenseCategoryRequest struct {
	Name        *string                        `json:"name" validate:"omitempty,min=1"`
	Description types.OptionalNullable[string] `json:"description"`
}

type CreateExpenseRequest struct {
	Amount       int64      `json:"amount" validate:"gt=0"`
	Name         string     `json:"name" validate:"required"`
	Description  *string    `json:"description" validate:"omitempty"`
	CategoryUuid *uuid.UUID `json:"category_uuid" validate:"omitempty,uuid"`
	SpentAt      time.Time  `json:"spent_at" validate:"required"`
}

type UpdateExpenseRequest struct {
	Amount       *int64                            `json:"amount" validate:"omitempty,gt=0"`
	Name         *string                           `json:"name" validate:"omitempty,min=1"`
	Description  types.OptionalNullable[string]    `json:"description"`
	CategoryUuid types.OptionalNullable[uuid.UUID] `json:"category_uuid"`
	SpentAt      *time.Time                        `json:"spent_at" validate:"omitempty"`
}

type FilterExpenseRequest struct {
	CategoryUuid *uuid.UUID `json:"category_uuid" validate:"omitempty,uuid"`
	From         *time.Time `json:"from" validate:"omitempty"`
	To           *time.Time `json:"to" validate:"omitempty,gtefield=From"`
	Limit        int        `json:"limit" validate:"gte=0"`
	Offset       int        `json:"offset" validate:"gte=0"`
}
