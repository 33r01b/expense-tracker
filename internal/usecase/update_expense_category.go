package usecase

import (
	"context"
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/security"
	"github.com/33r01b/expense-tracker/internal/types"
	"time"

	"github.com/google/uuid"
)

type UpdateExpenseCategory struct {
	categoryWriter ExpenseCategoryWriter
	categoryReader ExpenseCategoryReader
}

type UpdateExpenseCategoryInput struct {
	AccountUuid  uuid.UUID
	CategoryUuid uuid.UUID
	Name         *string
	Description  types.OptionalNullable[string]
}

func NewUpdateExpenseCategory(
	categoryWriter ExpenseCategoryWriter,
	categoryReader ExpenseCategoryReader,
) *UpdateExpenseCategory {
	return &UpdateExpenseCategory{
		categoryWriter: categoryWriter,
		categoryReader: categoryReader,
	}
}

func (u *UpdateExpenseCategory) Execute(
	ctx context.Context,
	in UpdateExpenseCategoryInput,
) (*domain.ExpenseCategory, error) {
	c, err := u.categoryReader.GetByUuid(ctx, in.CategoryUuid)
	if err != nil {
		return nil, err
	}

	if in.AccountUuid != c.AccountUuid {
		return nil, security.ErrForbidden
	}

	if in.Name != nil {
		c.Name = *in.Name
	}

	if in.Description.Set {
		c.SetDescription(in.Description.Value)
	}

	c.UpdatedAt = time.Now().UTC().Truncate(time.Microsecond)

	err = u.categoryWriter.Update(ctx, c)
	if err != nil {
		return nil, err
	}

	return c, nil
}
