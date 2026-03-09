package usecase

import (
	"context"
	"github.com/33r01b/expense-tracker/internal/security"

	"github.com/google/uuid"
)

type DeleteExpenseCategory struct {
	categoryWriter ExpenseCategoryWriter
	categoryReader ExpenseCategoryReader
}

func NewDeleteExpenseCategory(
	categoryWriter ExpenseCategoryWriter,
	categoryReader ExpenseCategoryReader,
) *DeleteExpenseCategory {
	return &DeleteExpenseCategory{
		categoryWriter: categoryWriter,
		categoryReader: categoryReader,
	}
}

func (u *DeleteExpenseCategory) Execute(ctx context.Context, accountUuid uuid.UUID, categoryUuid uuid.UUID) error {
	c, err := u.categoryReader.GetByUuid(ctx, categoryUuid)
	if err != nil {
		return err
	}

	if accountUuid != c.AccountUuid {
		return security.ErrForbidden
	}

	return u.categoryWriter.Delete(ctx, c.Uuid)
}
