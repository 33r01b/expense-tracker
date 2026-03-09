package query

import (
	"context"
	"errors"
	"github.com/33r01b/expense-tracker/internal/domain"
	"testing"

	"github.com/google/uuid"
)

type listExpenseCategoryReaderMock struct {
	findByAccountFn func(ctx context.Context, accountUuid uuid.UUID) ([]domain.ExpenseCategory, error)
}

func (m *listExpenseCategoryReaderMock) GetByUuid(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
	return nil, nil
}

func (m *listExpenseCategoryReaderMock) FindByAccount(ctx context.Context, accountUuid uuid.UUID) ([]domain.ExpenseCategory, error) {
	if m.findByAccountFn != nil {
		return m.findByAccountFn(ctx, accountUuid)
	}
	return nil, nil
}

func TestFindExpenseCategoryByAccount_Execute_Success(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	wantCategories := []domain.ExpenseCategory{
		{Uuid: uuid.New(), Name: "Food", AccountUuid: accountUuid},
		{Uuid: uuid.New(), Name: "Transport", AccountUuid: accountUuid},
	}

	var gotCtx context.Context
	var gotAccountUUID uuid.UUID

	reader := &listExpenseCategoryReaderMock{
		findByAccountFn: func(ctx context.Context, inAccountUuid uuid.UUID) ([]domain.ExpenseCategory, error) {
			gotCtx = ctx
			gotAccountUUID = inAccountUuid
			return wantCategories, nil
		},
	}

	q := NewFindExpenseCategoryByAccount(reader)

	gotCategories, err := q.Execute(ctx, accountUuid)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to FindByAccount differs from input ctx")
	}
	if gotAccountUUID != accountUuid {
		t.Errorf("account uuid passed to FindByAccount = %v, want %v", gotAccountUUID, accountUuid)
	}
	if len(gotCategories) != len(wantCategories) {
		t.Fatalf("Execute() len = %d, want %d", len(gotCategories), len(wantCategories))
	}
	for i := range wantCategories {
		if gotCategories[i] != wantCategories[i] {
			t.Fatalf("Execute() category[%d] = %+v, want %+v", i, gotCategories[i], wantCategories[i])
		}
	}
}

func TestFindExpenseCategoryByAccount_Execute_RepoError(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	wantErr := errors.New("find failed")

	reader := &listExpenseCategoryReaderMock{
		findByAccountFn: func(ctx context.Context, inAccountUuid uuid.UUID) ([]domain.ExpenseCategory, error) {
			return nil, wantErr
		},
	}

	q := NewFindExpenseCategoryByAccount(reader)

	gotCategories, err := q.Execute(ctx, accountUuid)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
	if gotCategories != nil {
		t.Fatalf("Execute() categories = %+v, want nil", gotCategories)
	}
}
