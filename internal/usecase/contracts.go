package usecase

import (
	"context"
	"github.com/33r01b/expense-tracker/internal/domain"

	"github.com/google/uuid"
)

type AccountReader interface {
	GetByUuid(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error)
}

type AccountWriter interface {
	Save(ctx context.Context, a domain.Account) error
}

type ExpenseCategoryReader interface {
	GetByUuid(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error)
}

type ExpenseCategoryWriter interface {
	Save(ctx context.Context, category *domain.ExpenseCategory) error
	Update(ctx context.Context, category *domain.ExpenseCategory) error
	Delete(ctx context.Context, categoryUuid uuid.UUID) error
}

type ExpenseReader interface {
	GetByUuid(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error)
}

type ExpenseWriter interface {
	Save(ctx context.Context, expense *domain.Expense) error
	Update(ctx context.Context, expense *domain.Expense) error
	Delete(ctx context.Context, expenseUuid uuid.UUID) error
}
