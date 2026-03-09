package usecase

import (
	"context"
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/security"
	"time"

	"github.com/google/uuid"
)

type CreateExpense struct {
	expenseWriter  ExpenseWriter
	categoryReader ExpenseCategoryReader
	accountReader  AccountReader
}

type CreateExpenseInput struct {
	AccountUuid  uuid.UUID
	Amount       int64 // in cents
	Name         string
	Description  *string
	CategoryUuid *uuid.UUID
	SpentAt      time.Time // day
}

func NewCreateExpense(
	expenseWriter ExpenseWriter,
	categoryReader ExpenseCategoryReader,
	accountReader AccountReader,
) *CreateExpense {
	return &CreateExpense{
		expenseWriter:  expenseWriter,
		categoryReader: categoryReader,
		accountReader:  accountReader,
	}
}

func (u *CreateExpense) Execute(ctx context.Context, in CreateExpenseInput) (*domain.Expense, error) {
	a, err := u.accountReader.GetByUuid(ctx, in.AccountUuid)
	if err != nil {
		return nil, err
	}

	if in.CategoryUuid != nil {
		c, err := u.categoryReader.GetByUuid(ctx, *in.CategoryUuid)
		if err != nil {
			return nil, err
		}

		if a.Uuid != c.AccountUuid {
			return nil, security.ErrForbidden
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

	err = u.expenseWriter.Save(ctx, e)
	if err != nil {
		return nil, err
	}

	return e, nil
}
