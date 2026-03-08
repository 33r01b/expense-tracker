package service

import (
	"33r01b/expense-tracker/internal/domain"
	"33r01b/expense-tracker/internal/types"
	"context"

	"github.com/google/uuid"
)

type ExpenseCategoryManager struct {
	categoryRepo ExpenseCategoryRepository
	accountRepo  AccountRepository
}

type ExpenseCategoryRepository interface {
	Save(ctx context.Context, category *domain.ExpenseCategory) error
	Update(ctx context.Context, category *domain.ExpenseCategory) error
	GetByUuid(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error)
	FindByAccount(ctx context.Context, accountUuid uuid.UUID) ([]domain.ExpenseCategory, error)
	Delete(ctx context.Context, categoryUuid uuid.UUID) error
}

type CreateExpenseCategoryInput struct {
	Name        string
	Description string
}

type UpdateExpenseCategoryInput struct {
	Name        types.OptionalNullable[string]
	Description types.OptionalNullable[string]
}

func NewExpenseCategoryManager(
	categoryRepo ExpenseCategoryRepository,
	accountRepo AccountRepository,
) *ExpenseCategoryManager {
	return &ExpenseCategoryManager{categoryRepo: categoryRepo, accountRepo: accountRepo}
}

func (cm *ExpenseCategoryManager) Create(
	ctx context.Context,
	accountUuid uuid.UUID,
	in CreateExpenseCategoryInput,
) (*domain.ExpenseCategory, error) {
	a, err := cm.accountRepo.GetByUuid(ctx, accountUuid)
	if err != nil {
		return nil, err
	}

	c, err := domain.NewExpenseCategory(in.Name, in.Description, a.Uuid)
	if err != nil {
		return nil, err
	}

	err = cm.categoryRepo.Save(ctx, c)
	if err != nil {
		return nil, err
	}

	return c, nil
}

// TODO add partial update method

func (cm *ExpenseCategoryManager) GetByUuid(
	ctx context.Context,
	accountUuid uuid.UUID,
	categoryUuid uuid.UUID,
) (*domain.ExpenseCategory, error) {
	c, err := cm.categoryRepo.GetByUuid(ctx, categoryUuid)
	if err != nil {
		return nil, err
	}

	if accountUuid != c.AccountUuid {
		return nil, domain.ErrForbidden
	}

	return c, nil
}

func (cm *ExpenseCategoryManager) FindByAccount(
	ctx context.Context,
	accountUuid uuid.UUID,
) ([]domain.ExpenseCategory, error) {
	return cm.categoryRepo.FindByAccount(ctx, accountUuid)
}

func (cm *ExpenseCategoryManager) Delete(ctx context.Context, accountUuid uuid.UUID, categoryUuid uuid.UUID) error {
	c, err := cm.categoryRepo.GetByUuid(ctx, categoryUuid)
	if err != nil {
		return err
	}

	if accountUuid != c.AccountUuid {
		return domain.ErrForbidden
	}

	return cm.categoryRepo.Delete(ctx, c.Uuid)
}
