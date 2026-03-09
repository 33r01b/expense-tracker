package usecase

import (
	"context"
	"github.com/33r01b/expense-tracker/internal/domain"

	"github.com/google/uuid"
)

type CreateExpenseCategory struct {
	categoryWriter ExpenseCategoryWriter
	accountReader  AccountReader
}

type CreateExpenseCategoryInput struct {
	AccountUuid uuid.UUID
	Name        string
	Description *string
}

func NewCreateExpenseCategory(
	categoryWriter ExpenseCategoryWriter,
	accountReader AccountReader,
) *CreateExpenseCategory {
	return &CreateExpenseCategory{
		categoryWriter: categoryWriter,
		accountReader:  accountReader,
	}
}

func (u *CreateExpenseCategory) Execute(
	ctx context.Context,
	in CreateExpenseCategoryInput,
) (*domain.ExpenseCategory, error) {
	a, err := u.accountReader.GetByUuid(ctx, in.AccountUuid)
	if err != nil {
		return nil, err
	}

	c, err := domain.NewExpenseCategory(in.Name, in.Description, a.Uuid)
	if err != nil {
		return nil, err
	}

	err = u.categoryWriter.Save(ctx, c)
	if err != nil {
		return nil, err
	}

	return c, nil
}
