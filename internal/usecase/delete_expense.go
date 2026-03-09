package usecase

import (
	"context"
	"github.com/33r01b/expense-tracker/internal/security"

	"github.com/google/uuid"
)

type DeleteExpense struct {
	expenseReader ExpenseReader
	expenseWriter ExpenseWriter
}

func NewDeleteExpense(expenseReader ExpenseReader, expenseWriter ExpenseWriter) *DeleteExpense {
	return &DeleteExpense{expenseReader: expenseReader, expenseWriter: expenseWriter}
}

func (u *DeleteExpense) Execute(ctx context.Context, accountUuid uuid.UUID, expenseUuid uuid.UUID) error {
	e, err := u.expenseReader.GetByUuid(ctx, expenseUuid)
	if err != nil {
		return err
	}

	if accountUuid != e.AccountUuid {
		return security.ErrForbidden
	}

	return u.expenseWriter.Delete(ctx, e.Uuid)
}
