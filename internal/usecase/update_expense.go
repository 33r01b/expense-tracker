package usecase

import (
	"33r01b/expense-tracker/internal/domain"
	"33r01b/expense-tracker/internal/security"
	"33r01b/expense-tracker/internal/types"
	"context"
	"time"

	"github.com/google/uuid"
)

type UpdateExpense struct {
	expenseReader  ExpenseReader
	expenseWriter  ExpenseWriter
	categoryReader ExpenseCategoryReader
	accountReader  AccountReader
}

func NewUpdateExpense(
	expenseReader ExpenseReader,
	expenseWriter ExpenseWriter,
	categoryReader ExpenseCategoryReader,
	accountReader AccountReader,
) *UpdateExpense {
	return &UpdateExpense{
		expenseReader:  expenseReader,
		expenseWriter:  expenseWriter,
		categoryReader: categoryReader,
		accountReader:  accountReader,
	}
}

type UpdateExpenseInput struct {
	AccountUuid  uuid.UUID
	ExpenseUuid  uuid.UUID
	Amount       *int64 // in cents
	Name         *string
	Description  types.OptionalNullable[string]
	CategoryUuid types.OptionalNullable[uuid.UUID]
	SpentAt      *time.Time // day
}

func (u *UpdateExpense) Execute(ctx context.Context, in UpdateExpenseInput) (*domain.Expense, error) {
	e, err := u.expenseReader.GetByUuid(ctx, in.ExpenseUuid)
	if err != nil {
		return nil, err
	}

	if in.AccountUuid != e.AccountUuid {
		return nil, security.ErrForbidden
	}

	if in.Amount != nil {
		e.Amount = *in.Amount
	}

	if in.Name != nil {
		e.Name = *in.Name
	}

	if in.Description.Set {
		e.SetDescription(in.Description.Value)
	}

	if in.CategoryUuid.Set {
		if in.CategoryUuid.Value != nil {
			c, err := u.categoryReader.GetByUuid(ctx, *in.CategoryUuid.Value)
			if err != nil {
				return nil, err
			}

			if in.AccountUuid != c.AccountUuid {
				return nil, security.ErrForbidden
			}
		}

		e.CategoryUuid = in.CategoryUuid.Value
	}

	if in.SpentAt != nil {
		e.SpentAt = *in.SpentAt
	}

	e.UpdatedAt = time.Now().UTC().Truncate(time.Microsecond)

	err = u.expenseWriter.Update(ctx, e)
	if err != nil {
		return nil, err
	}

	return e, nil
}
