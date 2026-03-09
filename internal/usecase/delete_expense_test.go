package usecase

import (
	"context"
	"errors"
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/security"
	"testing"

	"github.com/google/uuid"
)

type deleteExpenseReaderMock struct {
	getByUuidFn func(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error)
}

func (m *deleteExpenseReaderMock) GetByUuid(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, expenseUuid)
	}
	return nil, nil
}

type deleteExpenseWriterMock struct {
	deleteFn func(ctx context.Context, expenseUuid uuid.UUID) error
}

func (m *deleteExpenseWriterMock) Save(ctx context.Context, expense *domain.Expense) error {
	return nil
}

func (m *deleteExpenseWriterMock) Update(ctx context.Context, expense *domain.Expense) error {
	return nil
}

func (m *deleteExpenseWriterMock) Delete(ctx context.Context, expenseUuid uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, expenseUuid)
	}
	return nil
}

func TestDeleteExpense_Execute_Success(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	expenseUuid := uuid.New()
	expense := &domain.Expense{
		Uuid:        expenseUuid,
		AccountUuid: accountUuid,
	}

	var gotCtx context.Context
	var gotExpenseUuid uuid.UUID
	deleteCalled := false

	reader := &deleteExpenseReaderMock{
		getByUuidFn: func(ctx context.Context, inExpenseUuid uuid.UUID) (*domain.Expense, error) {
			return expense, nil
		},
	}
	writer := &deleteExpenseWriterMock{
		deleteFn: func(ctx context.Context, inExpenseUuid uuid.UUID) error {
			deleteCalled = true
			gotCtx = ctx
			gotExpenseUuid = inExpenseUuid
			return nil
		},
	}

	uc := NewDeleteExpense(reader, writer)

	err := uc.Execute(ctx, accountUuid, expenseUuid)
	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}
	if !deleteCalled {
		t.Fatal("expenseWriter.Delete was not called")
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to Delete differs from input ctx")
	}
	if gotExpenseUuid != expenseUuid {
		t.Errorf("expense uuid passed to Delete = %v, want %v", gotExpenseUuid, expenseUuid)
	}
}

func TestDeleteExpense_Execute_RepoError(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	expenseUuid := uuid.New()
	expense := &domain.Expense{
		Uuid:        expenseUuid,
		AccountUuid: accountUuid,
	}
	wantErr := errors.New("delete failed")

	reader := &deleteExpenseReaderMock{
		getByUuidFn: func(ctx context.Context, inExpenseUuid uuid.UUID) (*domain.Expense, error) {
			return expense, nil
		},
	}
	writer := &deleteExpenseWriterMock{
		deleteFn: func(ctx context.Context, inExpenseUuid uuid.UUID) error {
			return wantErr
		},
	}

	uc := NewDeleteExpense(reader, writer)

	err := uc.Execute(ctx, accountUuid, expenseUuid)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
}

func TestDeleteExpense_Execute_Forbidden(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	otherAccountUuid := uuid.New()
	expenseUuid := uuid.New()

	deleteCalled := false
	reader := &deleteExpenseReaderMock{
		getByUuidFn: func(ctx context.Context, inExpenseUuid uuid.UUID) (*domain.Expense, error) {
			return &domain.Expense{Uuid: expenseUuid, AccountUuid: otherAccountUuid}, nil
		},
	}
	writer := &deleteExpenseWriterMock{
		deleteFn: func(ctx context.Context, inExpenseUuid uuid.UUID) error {
			deleteCalled = true
			return nil
		},
	}

	uc := NewDeleteExpense(reader, writer)

	err := uc.Execute(ctx, accountUuid, expenseUuid)
	if !errors.Is(err, security.ErrForbidden) {
		t.Fatalf("Execute() error = %v, want %v", err, security.ErrForbidden)
	}
	if deleteCalled {
		t.Fatal("expenseWriter.Delete should not be called when account is forbidden")
	}
}
