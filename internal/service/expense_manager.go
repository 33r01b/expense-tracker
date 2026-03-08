package service

import (
	"33r01b/expense-tracker/internal/domain"
	"context"
	"time"

	"github.com/google/uuid"
)

type ExpenseManager struct {
	expenseRepo  ExpenseRepository
	categoryRepo ExpenseCategoryRepository
	accountRepo  AccountRepository
}

type ExpenseRepository interface {
	Save(ctx context.Context, expense *domain.Expense) error
	GetByUuid(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error)
	FindByFilter(ctx context.Context, filter ExpenseFilter, page Pagination) ([]domain.Expense, error)
	Delete(ctx context.Context, expenseUuid uuid.UUID) error
}

type CreateExpenseInput struct {
	Amount       int64 // in cents
	Name         string
	Description  string
	CategoryUuid *uuid.UUID
	SpentAt      time.Time // day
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

func NewExpenseManager(
	expenseRepo ExpenseRepository,
	categoryRepo ExpenseCategoryRepository,
	accountRepo AccountRepository,
) *ExpenseManager {
	return &ExpenseManager{
		expenseRepo:  expenseRepo,
		categoryRepo: categoryRepo,
		accountRepo:  accountRepo,
	}
}

func (em *ExpenseManager) Create(
	ctx context.Context,
	accountUuid uuid.UUID,
	in CreateExpenseInput,
) (*domain.Expense, error) {
	a, err := em.accountRepo.GetByUuid(ctx, accountUuid)
	if err != nil {
		return nil, err
	}

	if in.CategoryUuid != nil {
		c, err := em.categoryRepo.GetByUuid(ctx, *in.CategoryUuid)
		if err != nil {
			return nil, err
		}

		if a.Uuid != c.AccountUuid {
			return nil, domain.ErrForbidden
		}
	}

	e, err := domain.NewExpense(
		in.Amount,
		in.Name,
		in.Description,
		a.Uuid,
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

func (em *ExpenseManager) GetByUuid(
	ctx context.Context,
	accountUuid uuid.UUID,
	expenseUuid uuid.UUID,
) (*domain.Expense, error) {
	e, err := em.expenseRepo.GetByUuid(ctx, expenseUuid)
	if err != nil {
		return nil, err
	}

	if accountUuid != e.AccountUuid {
		return nil, domain.ErrForbidden
	}

	return e, nil
}

func (em *ExpenseManager) FindByFilter(
	ctx context.Context,
	filter ExpenseFilter,
	page Pagination,
) ([]domain.Expense, error) {
	return em.expenseRepo.FindByFilter(ctx, filter, page)
}

func (em *ExpenseManager) Delete(ctx context.Context, accountUuid uuid.UUID, expenseUuid uuid.UUID) error {
	e, err := em.expenseRepo.GetByUuid(ctx, expenseUuid)
	if err != nil {
		return err
	}

	if accountUuid != e.AccountUuid {
		return domain.ErrForbidden
	}

	return em.expenseRepo.Delete(ctx, e.Uuid)
}
