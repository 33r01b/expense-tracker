package service

import (
	"33r01b/expense-tracker/internal/domain"
	"context"
	"time"

	"github.com/google/uuid"
)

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

type ExpenseRepository interface {
	Save(ctx context.Context, expense *domain.Expense) error
	GetByUuid(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error)
	FindByFilter(ctx context.Context, filter ExpenseFilter, page Pagination) ([]domain.Expense, error)
	Delete(ctx context.Context, accountUuid uuid.UUID, expenseUuid uuid.UUID) error
}

type ExpenseManager struct {
	expenseRepo ExpenseRepository
}

func NewExpenseManager(expenseRepo ExpenseRepository) *ExpenseManager {
	return &ExpenseManager{expenseRepo: expenseRepo}
}

type CreateExpenseInput struct {
	Amount       int64 // in cents
	Name         string
	Description  string
	AccountUuid  uuid.UUID
	CategoryUuid *uuid.UUID
	SpentAt      time.Time // day
}

func (em *ExpenseManager) Create(ctx context.Context, in CreateExpenseInput) (*domain.Expense, error) {
	e, err := domain.NewExpense(
		in.Amount,
		in.Name,
		in.Description,
		in.AccountUuid,
		in.CategoryUuid,
		in.SpentAt,
	)
	if err != nil {
		return nil, err
	}

	err = em.expenseRepo.Save(ctx, e)
	if err != nil {
		return nil, err
	}

	return e, nil
}

func (em *ExpenseManager) GetByUuid(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
	return em.expenseRepo.GetByUuid(ctx, expenseUuid)
}

func (em *ExpenseManager) FindByFilter(
	ctx context.Context,
	filter ExpenseFilter,
	page Pagination,
) ([]domain.Expense, error) {
	return em.expenseRepo.FindByFilter(ctx, filter, page)
}

func (em *ExpenseManager) Delete(ctx context.Context, expense *domain.Expense) error {
	return em.expenseRepo.Delete(ctx, expense.AccountUuid, expense.Uuid)
}
