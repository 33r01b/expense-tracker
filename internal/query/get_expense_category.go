package query

import (
	"33r01b/expense-tracker/internal/domain"
	"33r01b/expense-tracker/internal/security"
	"context"

	"github.com/google/uuid"
)

type GetExpenseCategoryByUuid struct {
	categoryReader ExpenseCategoryReader
}

func NewGetExpenseCategoryByUuid(categoryReader ExpenseCategoryReader) *GetExpenseCategoryByUuid {
	return &GetExpenseCategoryByUuid{categoryReader: categoryReader}
}

func (q *GetExpenseCategoryByUuid) Execute(
	ctx context.Context,
	accountUuid uuid.UUID,
	categoryUuid uuid.UUID,
) (*domain.ExpenseCategory, error) {
	c, err := q.categoryReader.GetByUuid(ctx, categoryUuid)
	if err != nil {
		return nil, err
	}

	if accountUuid != c.AccountUuid {
		return nil, security.ErrForbidden
	}

	return c, nil
}
