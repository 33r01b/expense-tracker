package query

import (
	"33r01b/expense-tracker/internal/domain"
	"context"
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
