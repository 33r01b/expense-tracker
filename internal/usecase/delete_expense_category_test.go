package usecase

import (
	"context"
	"errors"
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/security"
	"testing"

	"github.com/google/uuid"
)

type deleteExpenseCategoryWriterMock struct {
	deleteFn func(ctx context.Context, categoryUuid uuid.UUID) error
}

func (m *deleteExpenseCategoryWriterMock) Save(ctx context.Context, category *domain.ExpenseCategory) error {
	return nil
}

func (m *deleteExpenseCategoryWriterMock) Update(ctx context.Context, category *domain.ExpenseCategory) error {
	return nil
}

func (m *deleteExpenseCategoryWriterMock) Delete(ctx context.Context, categoryUuid uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, categoryUuid)
	}
	return nil
}

type deleteExpenseCategoryReaderMock struct {
	getByUuidFn func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error)
}

func (m *deleteExpenseCategoryReaderMock) GetByUuid(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, categoryUuid)
	}
	return nil, nil
}

func (m *deleteExpenseCategoryReaderMock) FindByAccount(ctx context.Context, accountUuid uuid.UUID) ([]domain.ExpenseCategory, error) {
	return nil, nil
}

func TestDeleteExpenseCategory_Execute_Success(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	categoryUuid := uuid.New()

	var gotCtx context.Context
	var gotGetByUuid uuid.UUID
	var gotCategoryUUID uuid.UUID
	getByUuidCalled := false
	deleteCalled := false

	reader := &deleteExpenseCategoryReaderMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			getByUuidCalled = true
			gotGetByUuid = inCategoryUuid
			return &domain.ExpenseCategory{
				Uuid:        categoryUuid,
				AccountUuid: accountUuid,
			}, nil
		},
	}
	writer := &deleteExpenseCategoryWriterMock{
		deleteFn: func(ctx context.Context, inCategoryUuid uuid.UUID) error {
			deleteCalled = true
			gotCtx = ctx
			gotCategoryUUID = inCategoryUuid
			return nil
		},
	}

	uc := NewDeleteExpenseCategory(writer, reader)

	if err := uc.Execute(ctx, accountUuid, categoryUuid); err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}
	if !getByUuidCalled {
		t.Fatal("categoryReader.GetByUuid was not called")
	}
	if !deleteCalled {
		t.Fatal("categoryWriter.Delete was not called")
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to Delete differs from input ctx")
	}
	if gotGetByUuid != categoryUuid {
		t.Errorf("category uuid passed to GetByUuid = %v, want %v", gotGetByUuid, categoryUuid)
	}
	if gotCategoryUUID != categoryUuid {
		t.Errorf("category uuid passed to Delete = %v, want %v", gotCategoryUUID, categoryUuid)
	}
}

func TestDeleteExpenseCategory_Execute_Forbidden(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	otherAccountUuid := uuid.New()
	categoryUuid := uuid.New()

	deleteCalled := false
	reader := &deleteExpenseCategoryReaderMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return &domain.ExpenseCategory{
				Uuid:        categoryUuid,
				AccountUuid: otherAccountUuid,
			}, nil
		},
	}
	writer := &deleteExpenseCategoryWriterMock{
		deleteFn: func(ctx context.Context, inCategoryUuid uuid.UUID) error {
			deleteCalled = true
			return nil
		},
	}

	uc := NewDeleteExpenseCategory(writer, reader)

	err := uc.Execute(ctx, accountUuid, categoryUuid)
	if !errors.Is(err, security.ErrForbidden) {
		t.Fatalf("Execute() error = %v, want %v", err, security.ErrForbidden)
	}
	if deleteCalled {
		t.Fatal("categoryWriter.Delete should not be called when account is forbidden")
	}
}

func TestDeleteExpenseCategory_Execute_RepoError(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	categoryUuid := uuid.New()
	wantErr := errors.New("delete failed")

	reader := &deleteExpenseCategoryReaderMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return &domain.ExpenseCategory{
				Uuid:        categoryUuid,
				AccountUuid: accountUuid,
			}, nil
		},
	}
	writer := &deleteExpenseCategoryWriterMock{
		deleteFn: func(ctx context.Context, inCategoryUuid uuid.UUID) error { return wantErr },
	}

	uc := NewDeleteExpenseCategory(writer, reader)

	err := uc.Execute(ctx, accountUuid, categoryUuid)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
}
