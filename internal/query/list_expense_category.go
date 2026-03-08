package query

import (
	"33r01b/expense-tracker/internal/domain"
	"context"

	"github.com/google/uuid"
)

type FindExpenseCategoryByAccount struct {
	categoryReader ExpenseCategoryReader
}

func NewFindExpenseCategoryByAccount(categoryReader ExpenseCategoryReader) *FindExpenseCategoryByAccount {
	return &FindExpenseCategoryByAccount{categoryReader: categoryReader}
}

func (q *FindExpenseCategoryByAccount) Execute(
	ctx context.Context,
	accountUuid uuid.UUID,
) ([]domain.ExpenseCategory, error) {
	return q.categoryReader.FindByAccount(ctx, accountUuid)
}
