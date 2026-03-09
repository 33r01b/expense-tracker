package usecase

import (
	"context"
	"errors"
	"github.com/33r01b/expense-tracker/internal/domain"
	"testing"

	"github.com/google/uuid"
)

type createExpenseCategoryWriterMock struct {
	saveFn func(ctx context.Context, category *domain.ExpenseCategory) error
}

func (m *createExpenseCategoryWriterMock) Save(ctx context.Context, category *domain.ExpenseCategory) error {
	if m.saveFn != nil {
		return m.saveFn(ctx, category)
	}
	return nil
}

func (m *createExpenseCategoryWriterMock) Update(ctx context.Context, category *domain.ExpenseCategory) error {
	return nil
}

func (m *createExpenseCategoryWriterMock) Delete(ctx context.Context, categoryUuid uuid.UUID) error {
	return nil
}

type createExpenseCategoryAccountReaderMock struct {
	getByUuidFn func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error)
}

func (m *createExpenseCategoryAccountReaderMock) GetByUuid(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, accountUuid)
	}
	return nil, nil
}

func TestCreateExpenseCategory_Execute_Success(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	in := CreateExpenseCategoryInput{
		AccountUuid: accountUuid,
		Name:        "Food",
		Description: strPtr("Everyday meals"),
	}

	var gotCtx context.Context
	var gotCategory *domain.ExpenseCategory
	var saveCalled bool

	writer := &createExpenseCategoryWriterMock{
		saveFn: func(ctx context.Context, category *domain.ExpenseCategory) error {
			gotCtx = ctx
			gotCategory = category
			saveCalled = true
			return nil
		},
	}
	accountReader := &createExpenseCategoryAccountReaderMock{
		getByUuidFn: func(ctx context.Context, uid uuid.UUID) (*domain.Account, error) {
			return &domain.Account{Uuid: uid}, nil
		},
	}

	uc := NewCreateExpenseCategory(writer, accountReader)

	category, err := uc.Execute(ctx, in)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if category == nil {
		t.Fatal("Execute() returned nil category")
	}
	if !saveCalled {
		t.Fatal("categoryWriter.Save was not called")
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to Save differs from input ctx")
	}
	if category != gotCategory {
		t.Fatal("Execute() returned different category pointer than passed to Save")
	}
	if category.Name != in.Name {
		t.Errorf("Name = %q, want %q", category.Name, in.Name)
	}
	if category.Description == nil || in.Description == nil || *category.Description != *in.Description {
		t.Errorf("Description = %v, want %v", category.Description, in.Description)
	}
	if category.AccountUuid != accountUuid {
		t.Errorf("AccountUuid = %v, want %v", category.AccountUuid, accountUuid)
	}
}

func TestCreateExpenseCategory_Execute_RepoError(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	in := CreateExpenseCategoryInput{
		AccountUuid: accountUuid,
		Name:        "Transport",
		Description: strPtr("Taxi and metro"),
	}
	wantErr := errors.New("save failed")

	writer := &createExpenseCategoryWriterMock{
		saveFn: func(ctx context.Context, category *domain.ExpenseCategory) error {
			return wantErr
		},
	}
	accountReader := &createExpenseCategoryAccountReaderMock{
		getByUuidFn: func(ctx context.Context, uid uuid.UUID) (*domain.Account, error) {
			return &domain.Account{Uuid: uid}, nil
		},
	}

	uc := NewCreateExpenseCategory(writer, accountReader)

	category, err := uc.Execute(ctx, in)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
	if category != nil {
		t.Fatalf("Execute() category = %+v, want nil", category)
	}
}

func TestCreateExpenseCategory_Execute_InvalidInput(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	in := CreateExpenseCategoryInput{
		AccountUuid: accountUuid,
		Name:        " ",
		Description: strPtr("Taxi and metro"),
	}

	saveCalled := false
	writer := &createExpenseCategoryWriterMock{
		saveFn: func(ctx context.Context, category *domain.ExpenseCategory) error {
			saveCalled = true
			return nil
		},
	}
	accountReader := &createExpenseCategoryAccountReaderMock{
		getByUuidFn: func(ctx context.Context, uid uuid.UUID) (*domain.Account, error) {
			return &domain.Account{Uuid: uid}, nil
		},
	}

	uc := NewCreateExpenseCategory(writer, accountReader)

	category, err := uc.Execute(ctx, in)
	if !errors.Is(err, domain.ErrExpenseCategoryNameRequired) {
		t.Fatalf("Execute() error = %v, want %v", err, domain.ErrExpenseCategoryNameRequired)
	}
	if category != nil {
		t.Fatalf("Execute() category = %+v, want nil", category)
	}
	if saveCalled {
		t.Fatal("categoryWriter.Save was called for invalid input")
	}
}
