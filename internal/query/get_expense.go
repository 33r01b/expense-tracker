package query

import (
	"33r01b/expense-tracker/internal/domain"
	"context"

	"github.com/google/uuid"
)

type GetExpenseByUuid struct {
	expenseReader ExpenseReader
}

func NewGetExpenseByUuid(expenseReader ExpenseReader) *GetExpenseByUuid {
	return &GetExpenseByUuid{expenseReader: expenseReader}
}

func (q *GetExpenseByUuid) Execute(
	ctx context.Context,
	accountUuid uuid.UUID,
	expenseUuid uuid.UUID,
) (*domain.Expense, error) {
	e, err := q.expenseReader.GetByUuid(ctx, expenseUuid)
	if err != nil {
		return nil, err
	}

	if accountUuid != e.AccountUuid {
		return nil, domain.ErrForbidden
	}

	return e, nil
}
