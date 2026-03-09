package usecase

import (
	"context"
	"errors"
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/security"
	"testing"
	"time"

	"github.com/google/uuid"
)

func strPtr(v string) *string {
	return &v
}

type createExpenseWriterMock struct {
	saveFn func(ctx context.Context, expense *domain.Expense) error
}

func (m *createExpenseWriterMock) Save(ctx context.Context, expense *domain.Expense) error {
	if m.saveFn != nil {
		return m.saveFn(ctx, expense)
	}
	return nil
}

func (m *createExpenseWriterMock) Update(ctx context.Context, expense *domain.Expense) error {
	return nil
}

func (m *createExpenseWriterMock) Delete(ctx context.Context, expenseUuid uuid.UUID) error {
	return nil
}

type createExpenseAccountReaderMock struct {
	getByUuidFn func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error)
}

func (m *createExpenseAccountReaderMock) GetByUuid(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, accountUuid)
	}
	return nil, nil
}

type createExpenseCategoryReaderMock struct {
	getByUuidFn func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error)
}

func (m *createExpenseCategoryReaderMock) GetByUuid(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, categoryUuid)
	}
	return nil, nil
}

func TestCreateExpense_Execute_Success(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	categoryUuid := uuid.New()
	in := CreateExpenseInput{
		AccountUuid:  accountUuid,
		Amount:       1599,
		Name:         " Lunch ",
		Description:  strPtr("Business lunch"),
		CategoryUuid: &categoryUuid,
		SpentAt:      time.Now().UTC(),
	}

	var gotCtx context.Context
	var gotExpense *domain.Expense

	writer := &createExpenseWriterMock{
		saveFn: func(ctx context.Context, expense *domain.Expense) error {
			gotCtx = ctx
			gotExpense = expense
			return nil
		},
	}
	categoryReader := &createExpenseCategoryReaderMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return &domain.ExpenseCategory{Uuid: inCategoryUuid, AccountUuid: accountUuid}, nil
		},
	}
	accountReader := &createExpenseAccountReaderMock{
		getByUuidFn: func(ctx context.Context, inAccountUuid uuid.UUID) (*domain.Account, error) {
			return &domain.Account{Uuid: inAccountUuid}, nil
		},
	}

	uc := NewCreateExpense(writer, categoryReader, accountReader)

	expense, err := uc.Execute(ctx, in)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if expense == nil {
		t.Fatal("Execute() returned nil expense")
	}
	if gotExpense == nil {
		t.Fatal("expenseWriter.Save was not called")
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to Save differs from input ctx")
	}
	if expense != gotExpense {
		t.Fatal("Execute() returned different expense pointer than passed to Save")
	}
	if expense.Amount != in.Amount {
		t.Errorf("Amount = %d, want %d", expense.Amount, in.Amount)
	}
	if expense.Name != "Lunch" {
		t.Errorf("Name = %q, want %q", expense.Name, "Lunch")
	}
	if expense.Description == nil || in.Description == nil || *expense.Description != *in.Description {
		t.Errorf("Description = %v, want %v", expense.Description, in.Description)
	}
	if expense.AccountUuid != accountUuid {
		t.Errorf("AccountUuid = %v, want %v", expense.AccountUuid, accountUuid)
	}
	if expense.CategoryUuid == nil || *expense.CategoryUuid != categoryUuid {
		t.Errorf("CategoryUuid = %v, want %v", expense.CategoryUuid, categoryUuid)
	}
	if !expense.SpentAt.Equal(in.SpentAt) {
		t.Errorf("SpentAt = %v, want %v", expense.SpentAt, in.SpentAt)
	}
}

func TestCreateExpense_Execute_RepoError(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	in := CreateExpenseInput{
		AccountUuid: accountUuid,
		Amount:      2000,
		Name:        "Taxi",
		Description: strPtr("Airport"),
		SpentAt:     time.Now().UTC(),
	}
	wantErr := errors.New("save failed")

	writer := &createExpenseWriterMock{
		saveFn: func(ctx context.Context, expense *domain.Expense) error {
			return wantErr
		},
	}
	accountReader := &createExpenseAccountReaderMock{
		getByUuidFn: func(ctx context.Context, inAccountUuid uuid.UUID) (*domain.Account, error) {
			return &domain.Account{Uuid: inAccountUuid}, nil
		},
	}

	uc := NewCreateExpense(writer, &createExpenseCategoryReaderMock{}, accountReader)

	expense, err := uc.Execute(ctx, in)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
	if expense != nil {
		t.Fatalf("Execute() expense = %+v, want nil", expense)
	}
}

func TestCreateExpense_Execute_InvalidInput(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	in := CreateExpenseInput{
		AccountUuid: accountUuid,
		Amount:      1000,
		Name:        " ",
		Description: strPtr("No name"),
		SpentAt:     time.Now().UTC(),
	}

	saveCalled := false
	writer := &createExpenseWriterMock{
		saveFn: func(ctx context.Context, expense *domain.Expense) error {
			saveCalled = true
			return nil
		},
	}
	accountReader := &createExpenseAccountReaderMock{
		getByUuidFn: func(ctx context.Context, inAccountUuid uuid.UUID) (*domain.Account, error) {
			return &domain.Account{Uuid: inAccountUuid}, nil
		},
	}

	uc := NewCreateExpense(writer, &createExpenseCategoryReaderMock{}, accountReader)

	expense, err := uc.Execute(ctx, in)
	if !errors.Is(err, domain.ErrExpenseNameRequired) {
		t.Fatalf("Execute() error = %v, want %v", err, domain.ErrExpenseNameRequired)
	}
	if expense != nil {
		t.Fatalf("Execute() expense = %+v, want nil", expense)
	}
	if saveCalled {
		t.Fatal("expenseWriter.Save was called for invalid input")
	}
}

func TestCreateExpense_Execute_ForbiddenCategory(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	otherAccountUuid := uuid.New()
	categoryUuid := uuid.New()

	in := CreateExpenseInput{
		AccountUuid:  accountUuid,
		Amount:       1000,
		Name:         "Lunch",
		Description:  strPtr("No category ownership"),
		CategoryUuid: &categoryUuid,
		SpentAt:      time.Now().UTC(),
	}

	saveCalled := false
	writer := &createExpenseWriterMock{
		saveFn: func(ctx context.Context, expense *domain.Expense) error {
			saveCalled = true
			return nil
		},
	}
	categoryReader := &createExpenseCategoryReaderMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return &domain.ExpenseCategory{Uuid: inCategoryUuid, AccountUuid: otherAccountUuid}, nil
		},
	}
	accountReader := &createExpenseAccountReaderMock{
		getByUuidFn: func(ctx context.Context, inAccountUuid uuid.UUID) (*domain.Account, error) {
			return &domain.Account{Uuid: inAccountUuid}, nil
		},
	}

	uc := NewCreateExpense(writer, categoryReader, accountReader)

	expense, err := uc.Execute(ctx, in)
	if !errors.Is(err, security.ErrForbidden) {
		t.Fatalf("Execute() error = %v, want %v", err, security.ErrForbidden)
	}
	if expense != nil {
		t.Fatalf("Execute() expense = %+v, want nil", expense)
	}
	if saveCalled {
		t.Fatal("expenseWriter.Save should not be called for forbidden category")
	}
}
