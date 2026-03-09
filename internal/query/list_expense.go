package query

import (
	"context"
	"github.com/33r01b/expense-tracker/internal/domain"
)

type FindExpenseByFilter struct {
	expenseReader ExpenseReader
}

func NewFindExpenseByFilter(expenseReader ExpenseReader) *FindExpenseByFilter {
	return &FindExpenseByFilter{expenseReader: expenseReader}
}

func (q *FindExpenseByFilter) Execute(
	ctx context.Context,
	filter ExpenseFilter,
	page Pagination,
) ([]domain.Expense, error) {
	return q.expenseReader.FindByFilter(ctx, filter, page)
}
