package query

import (
	"context"
	"errors"
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/security"
	"testing"

	"github.com/google/uuid"
)

func strPtr(v string) *string {
	return &v
}

type expenseCategoryReaderMock struct {
	getByUuidFn func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error)
}

func (m *expenseCategoryReaderMock) GetByUuid(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, categoryUuid)
	}
	return nil, nil
}

func (m *expenseCategoryReaderMock) FindByAccount(ctx context.Context, accountUuid uuid.UUID) ([]domain.ExpenseCategory, error) {
	return nil, nil
}

func TestGetExpenseCategoryByUuid_Execute_Success(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	categoryUuid := uuid.New()
	wantCategory := &domain.ExpenseCategory{
		Uuid:        categoryUuid,
		Name:        "Utilities",
		Description: strPtr("Internet and electricity"),
		AccountUuid: accountUuid,
	}

	var gotCtx context.Context
	var gotUUID uuid.UUID

	reader := &expenseCategoryReaderMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			gotCtx = ctx
			gotUUID = inCategoryUuid
			return wantCategory, nil
		},
	}

	q := NewGetExpenseCategoryByUuid(reader)

	category, err := q.Execute(ctx, accountUuid, categoryUuid)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if category == nil {
		t.Fatal("Execute() returned nil category")
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to GetByUuid differs from input ctx")
	}
	if gotUUID != categoryUuid {
		t.Errorf("uuid passed to GetByUuid = %v, want %v", gotUUID, categoryUuid)
	}
	if category != wantCategory {
		t.Errorf("Execute() returned different category pointer")
	}
}

func TestGetExpenseCategoryByUuid_Execute_RepoError(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	categoryUuid := uuid.New()
	wantErr := errors.New("not found")

	reader := &expenseCategoryReaderMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return nil, wantErr
		},
	}

	q := NewGetExpenseCategoryByUuid(reader)

	category, err := q.Execute(ctx, accountUuid, categoryUuid)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
	if category != nil {
		t.Fatalf("Execute() category = %+v, want nil", category)
	}
}

func TestGetExpenseCategoryByUuid_Execute_Forbidden(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	otherAccountUuid := uuid.New()
	categoryUuid := uuid.New()

	reader := &expenseCategoryReaderMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return &domain.ExpenseCategory{
				Uuid:        categoryUuid,
				AccountUuid: otherAccountUuid,
			}, nil
		},
	}

	q := NewGetExpenseCategoryByUuid(reader)

	category, err := q.Execute(ctx, accountUuid, categoryUuid)
	if !errors.Is(err, security.ErrForbidden) {
		t.Fatalf("Execute() error = %v, want %v", err, security.ErrForbidden)
	}
	if category != nil {
		t.Fatalf("Execute() category = %+v, want nil", category)
	}
}
