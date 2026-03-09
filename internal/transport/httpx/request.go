package httpx

import (
	"encoding/json"
	"fmt"
	"github.com/33r01b/expense-tracker/internal/types"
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
	Name        string  `json:"name" validate:"required"`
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

func (r *CreateExpenseRequest) UnmarshalJSON(data []byte) error {
	var raw struct {
		Amount       int64      `json:"amount"`
		Name         string     `json:"name"`
		Description  *string    `json:"description"`
		CategoryUuid *uuid.UUID `json:"category_uuid"`
		SpentAt      *string    `json:"spent_at"`
	}

	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	r.Amount = raw.Amount
	r.Name = raw.Name
	r.Description = raw.Description
	r.CategoryUuid = raw.CategoryUuid

	if raw.SpentAt == nil || *raw.SpentAt == "" {
		r.SpentAt = time.Time{}
		return nil
	}

	spentAt, err := parseSpentAt(*raw.SpentAt)
	if err != nil {
		return fmt.Errorf("invalid spent_at: %w", err)
	}

	r.SpentAt = spentAt
	return nil
}

func parseSpentAt(v string) (time.Time, error) {
	return time.Parse("2006-01-02", v)
}

type UpdateExpenseRequest struct {
	Amount       *int64                            `json:"amount" validate:"omitempty,gt=0"`
	Name         *string                           `json:"name" validate:"omitempty,min=1"`
	Description  types.OptionalNullable[string]    `json:"description"`
	CategoryUuid types.OptionalNullable[uuid.UUID] `json:"category_uuid"`
	SpentAt      *time.Time                        `json:"spent_at" validate:"omitempty"`
}

func (r *UpdateExpenseRequest) UnmarshalJSON(data []byte) error {
	var raw struct {
		Amount       *int64                            `json:"amount"`
		Name         *string                           `json:"name"`
		Description  types.OptionalNullable[string]    `json:"description"`
		CategoryUuid types.OptionalNullable[uuid.UUID] `json:"category_uuid"`
		SpentAt      *string                           `json:"spent_at"`
	}

	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	r.Amount = raw.Amount
	r.Name = raw.Name
	r.Description = raw.Description
	r.CategoryUuid = raw.CategoryUuid

	if raw.SpentAt == nil {
		r.SpentAt = nil
		return nil
	}

	spentAt, err := parseSpentAt(*raw.SpentAt)
	if err != nil {
		return fmt.Errorf("invalid spent_at: %w", err)
	}

	r.SpentAt = &spentAt
	return nil
}

type FilterExpenseRequest struct {
	CategoryUuid *uuid.UUID `json:"category_uuid" validate:"omitempty,uuid"`
	From         *time.Time `json:"from" validate:"omitempty"`
	To           *time.Time `json:"to" validate:"omitempty,gtefield=From"`
	Limit        int        `json:"limit" validate:"gte=0"`
	Offset       int        `json:"offset" validate:"gte=0"`
}

func (r *FilterExpenseRequest) UnmarshalJSON(data []byte) error {
	var raw struct {
		CategoryUuid *uuid.UUID `json:"category_uuid"`
		From         *string    `json:"from"`
		To           *string    `json:"to"`
		Limit        int        `json:"limit"`
		Offset       int        `json:"offset"`
	}

	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	r.CategoryUuid = raw.CategoryUuid
	r.Limit = raw.Limit
	r.Offset = raw.Offset

	if raw.From != nil {
		from, err := parseSpentAt(*raw.From)
		if err != nil {
			return fmt.Errorf("invalid from: %w", err)
		}
		r.From = &from
	} else {
		r.From = nil
	}

	if raw.To != nil {
		to, err := parseSpentAt(*raw.To)
		if err != nil {
			return fmt.Errorf("invalid to: %w", err)
		}
		r.To = &to
	} else {
		r.To = nil
	}

	return nil
}
