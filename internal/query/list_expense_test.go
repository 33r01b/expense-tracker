package query

import (
	"context"
	"errors"
	"github.com/33r01b/expense-tracker/internal/domain"
	"testing"
	"time"

	"github.com/google/uuid"
)

type listExpenseReaderMock struct {
	findByFilterFn func(ctx context.Context, filter ExpenseFilter, page Pagination) ([]domain.Expense, error)
}

func (m *listExpenseReaderMock) GetByUuid(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
	return nil, nil
}

func (m *listExpenseReaderMock) FindByFilter(ctx context.Context, filter ExpenseFilter, page Pagination) ([]domain.Expense, error) {
	if m.findByFilterFn != nil {
		return m.findByFilterFn(ctx, filter, page)
	}
	return nil, nil
}

func TestFindExpenseByFilter_Execute_Success(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	categoryUuid := uuid.New()
	from := time.Now().UTC().Add(-24 * time.Hour)
	to := time.Now().UTC()
	filter := ExpenseFilter{
		AccountUuid:  accountUuid,
		CategoryUuid: &categoryUuid,
		From:         &from,
		To:           &to,
	}
	page := Pagination{Limit: 20, Offset: 10}

	wantExpenses := []domain.Expense{
		{Uuid: uuid.New(), Name: "Groceries", AccountUuid: accountUuid},
		{Uuid: uuid.New(), Name: "Metro", AccountUuid: accountUuid},
	}

	var gotCtx context.Context
	var gotFilter ExpenseFilter
	var gotPage Pagination

	reader := &listExpenseReaderMock{
		findByFilterFn: func(ctx context.Context, inFilter ExpenseFilter, inPage Pagination) ([]domain.Expense, error) {
			gotCtx = ctx
			gotFilter = inFilter
			gotPage = inPage
			return wantExpenses, nil
		},
	}

	q := NewFindExpenseByFilter(reader)

	gotExpenses, err := q.Execute(ctx, filter, page)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to FindByFilter differs from input ctx")
	}
	if gotFilter.AccountUuid != filter.AccountUuid {
		t.Errorf("filter.AccountUuid = %v, want %v", gotFilter.AccountUuid, filter.AccountUuid)
	}
	if gotFilter.CategoryUuid == nil || *gotFilter.CategoryUuid != categoryUuid {
		t.Errorf("filter.CategoryUuid = %v, want %v", gotFilter.CategoryUuid, categoryUuid)
	}
	if gotFilter.From == nil || !gotFilter.From.Equal(from) {
		t.Errorf("filter.From = %v, want %v", gotFilter.From, from)
	}
	if gotFilter.To == nil || !gotFilter.To.Equal(to) {
		t.Errorf("filter.To = %v, want %v", gotFilter.To, to)
	}
	if gotPage != page {
		t.Errorf("page = %+v, want %+v", gotPage, page)
	}
	if len(gotExpenses) != len(wantExpenses) {
		t.Fatalf("Execute() len = %d, want %d", len(gotExpenses), len(wantExpenses))
	}
	for i := range wantExpenses {
		if gotExpenses[i] != wantExpenses[i] {
			t.Fatalf("Execute() expense[%d] = %+v, want %+v", i, gotExpenses[i], wantExpenses[i])
		}
	}
}

func TestFindExpenseByFilter_Execute_RepoError(t *testing.T) {
	ctx := context.Background()
	filter := ExpenseFilter{AccountUuid: uuid.New()}
	page := Pagination{Limit: 10, Offset: 0}
	wantErr := errors.New("find failed")

	reader := &listExpenseReaderMock{
		findByFilterFn: func(ctx context.Context, inFilter ExpenseFilter, inPage Pagination) ([]domain.Expense, error) {
			return nil, wantErr
		},
	}

	q := NewFindExpenseByFilter(reader)

	gotExpenses, err := q.Execute(ctx, filter, page)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
	if gotExpenses != nil {
		t.Fatalf("Execute() expenses = %+v, want nil", gotExpenses)
	}
}
