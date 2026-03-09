package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrExpenseCategoryNameRequired        = errors.New("expense category name is required")
	ErrExpenseCategoryAccountUUIDRequired = errors.New("expense category account uuid is required")
)

type ExpenseCategory struct {
	Uuid        uuid.UUID
	Name        string
	Description *string
	AccountUuid uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (c *ExpenseCategory) SetDescription(description *string) {
	c.Description = normalizeOptionalString(description)
}

func NewExpenseCategory(
	name string,
	description *string,
	accountUuid uuid.UUID,
) (*ExpenseCategory, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrExpenseCategoryNameRequired
	}

	if accountUuid == uuid.Nil {
		return nil, ErrExpenseCategoryAccountUUIDRequired
	}

	now := time.Now().UTC().Truncate(time.Microsecond)

	return &ExpenseCategory{
		Uuid:        uuid.New(),
		Name:        name,
		Description: normalizeOptionalString(description),
		AccountUuid: accountUuid,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

type ExpenseCategoryNotFoundError struct {
	Message string
}

func (e ExpenseCategoryNotFoundError) Error() string {
	return e.Message
}

type ExpenseCategoryAlreadyExistsError struct {
	Message string
}

func (e ExpenseCategoryAlreadyExistsError) Error() string {
	return e.Message
}

func NewExpenseCategoryNotFoundErrorByUuid(uid uuid.UUID) ExpenseCategoryNotFoundError {
	return ExpenseCategoryNotFoundError{Message: fmt.Sprintf(
		"expense category with uuid: %s not found",
		uid.String(),
	)}
}

func NewExpenseCategoryAlreadyExistsErrorByName(name string) ExpenseCategoryAlreadyExistsError {
	return ExpenseCategoryAlreadyExistsError{Message: fmt.Sprintf(
		"expense category with name: %s already exists",
		name,
	)}
}
