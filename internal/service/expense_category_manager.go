package service

import (
	"33r01b/expense-tracker/internal/domain"
	"context"

	"github.com/google/uuid"
)

type ExpenseCategoryRepository interface {
	Save(ctx context.Context, category *domain.ExpenseCategory) error
	GetByUuid(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error)
	FindByAccount(ctx context.Context, accountUuid uuid.UUID) ([]domain.ExpenseCategory, error)
	Delete(ctx context.Context, accountUuid uuid.UUID, categoryUuid uuid.UUID) error
}

type ExpenseCategoryManager struct {
	categoryRepo ExpenseCategoryRepository
}

func NewExpenseCategoryManager(categoryRepo ExpenseCategoryRepository) *ExpenseCategoryManager {
	return &ExpenseCategoryManager{categoryRepo: categoryRepo}
}

type CreateExpenseCategoryInput struct {
	Name        string
	Description string
	AccountUuid uuid.UUID
}

func (cm *ExpenseCategoryManager) Create(
	ctx context.Context,
	in CreateExpenseCategoryInput,
) (*domain.ExpenseCategory, error) {
	c, err := domain.NewExpenseCategory(in.Name, in.Description, in.AccountUuid)
	if err != nil {
		return nil, err
	}

	err = cm.categoryRepo.Save(ctx, c)
	if err != nil {
		return nil, err
	}

	return c, nil
}

func (cm *ExpenseCategoryManager) GetByUuid(
	ctx context.Context,
	categoryUuid uuid.UUID,
) (*domain.ExpenseCategory, error) {
	return cm.categoryRepo.GetByUuid(ctx, categoryUuid)
}

func (cm *ExpenseCategoryManager) FindByAccount(
	ctx context.Context,
	accountUuid uuid.UUID,
) ([]domain.ExpenseCategory, error) {
	return cm.categoryRepo.FindByAccount(ctx, accountUuid)
}

func (cm *ExpenseCategoryManager) Delete(ctx context.Context, c *domain.ExpenseCategory) error {
	return cm.categoryRepo.Delete(ctx, c.AccountUuid, c.Uuid)
}
