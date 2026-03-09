package query

import (
	"context"
	"errors"
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/security"
	"testing"

	"github.com/google/uuid"
)

type getExpenseReaderMock struct {
	getByUuidFn func(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error)
}

func (m *getExpenseReaderMock) GetByUuid(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, expenseUuid)
	}
	return nil, nil
}

func (m *getExpenseReaderMock) FindByFilter(ctx context.Context, filter ExpenseFilter, page Pagination) ([]domain.Expense, error) {
	return nil, nil
}

func TestGetExpenseByUuid_Execute_Success(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	expenseUuid := uuid.New()
	wantExpense := &domain.Expense{
		Uuid:        expenseUuid,
		Amount:      499,
		Name:        "Coffee",
		AccountUuid: accountUuid,
	}

	var gotCtx context.Context
	var gotExpenseUuid uuid.UUID

	reader := &getExpenseReaderMock{
		getByUuidFn: func(ctx context.Context, inExpenseUuid uuid.UUID) (*domain.Expense, error) {
			gotCtx = ctx
			gotExpenseUuid = inExpenseUuid
			return wantExpense, nil
		},
	}

	q := NewGetExpenseByUuid(reader)

	gotExpense, err := q.Execute(ctx, accountUuid, expenseUuid)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if gotExpense == nil {
		t.Fatal("Execute() returned nil expense")
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to GetByUuid differs from input ctx")
	}
	if gotExpenseUuid != expenseUuid {
		t.Errorf("uuid passed to GetByUuid = %v, want %v", gotExpenseUuid, expenseUuid)
	}
	if gotExpense != wantExpense {
		t.Errorf("Execute() returned different expense pointer")
	}
}

func TestGetExpenseByUuid_Execute_RepoError(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	expenseUuid := uuid.New()
	wantErr := domain.NewExpenseNotFoundErrorByUuid(expenseUuid)

	reader := &getExpenseReaderMock{
		getByUuidFn: func(ctx context.Context, inExpenseUuid uuid.UUID) (*domain.Expense, error) {
			return nil, wantErr
		},
	}

	q := NewGetExpenseByUuid(reader)

	gotExpense, err := q.Execute(ctx, accountUuid, expenseUuid)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
	if gotExpense != nil {
		t.Fatalf("Execute() expense = %+v, want nil", gotExpense)
	}
}

func TestGetExpenseByUuid_Execute_Forbidden(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	otherAccountUuid := uuid.New()
	expenseUuid := uuid.New()

	reader := &getExpenseReaderMock{
		getByUuidFn: func(ctx context.Context, inExpenseUuid uuid.UUID) (*domain.Expense, error) {
			return &domain.Expense{Uuid: inExpenseUuid, AccountUuid: otherAccountUuid}, nil
		},
	}

	q := NewGetExpenseByUuid(reader)

	gotExpense, err := q.Execute(ctx, accountUuid, expenseUuid)
	if !errors.Is(err, security.ErrForbidden) {
		t.Fatalf("Execute() error = %v, want %v", err, security.ErrForbidden)
	}
	if gotExpense != nil {
		t.Fatalf("Execute() expense = %+v, want nil", gotExpense)
	}
}
