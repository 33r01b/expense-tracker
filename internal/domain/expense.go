package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrExpenseNameRequired        = errors.New("expense name is required")
	ErrExpenseAccountUUIDRequired = errors.New("expense account uuid is required")
)

type Expense struct {
	Uuid         uuid.UUID
	Amount       int64 // in cents
	Name         string
	Description  *string
	AccountUuid  uuid.UUID
	CategoryUuid *uuid.UUID
	SpentAt      time.Time // day
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (e *Expense) SetDescription(description *string) {
	e.Description = normalizeOptionalString(description)
}

func NewExpense(
	amount int64,
	name string,
	description *string,
	accountUuid uuid.UUID,
	categoryUuid *uuid.UUID,
	spentAt time.Time,
) (*Expense, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrExpenseNameRequired
	}

	if accountUuid == uuid.Nil {
		return nil, ErrExpenseAccountUUIDRequired
	}

	now := time.Now().UTC().Truncate(time.Microsecond)

	return &Expense{
		Uuid:         uuid.New(),
		Amount:       amount,
		Name:         name,
		Description:  normalizeOptionalString(description),
		AccountUuid:  accountUuid,
		CategoryUuid: categoryUuid,
		SpentAt:      spentAt,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

type ExpenseNotFoundError struct {
	Message string
}

func (e ExpenseNotFoundError) Error() string {
	return e.Message
}

func NewExpenseNotFoundErrorByUuid(uid uuid.UUID) ExpenseNotFoundError {
	return ExpenseNotFoundError{Message: fmt.Sprintf(
		"expense with uuid: %s not found",
		uid.String(),
	)}
}
