package query

import (
	"context"
	"github.com/33r01b/expense-tracker/internal/domain"
	"time"

	"github.com/google/uuid"
)

type AccountReader interface {
	GetByUuid(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error)
	GetByEmail(ctx context.Context, email string) (*domain.Account, error)
}

type ExpenseCategoryReader interface {
	GetByUuid(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error)
	FindByAccount(ctx context.Context, accountUuid uuid.UUID) ([]domain.ExpenseCategory, error)
}

type ExpenseReader interface {
	GetByUuid(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error)
	FindByFilter(ctx context.Context, filter ExpenseFilter, page Pagination) ([]domain.Expense, error)
}

type ExpenseFilter struct {
	AccountUuid  uuid.UUID
	CategoryUuid *uuid.UUID
	From         *time.Time
	To           *time.Time
}

type Pagination struct {
	Limit  int
	Offset int
}
