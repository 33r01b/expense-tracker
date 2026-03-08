package usecase

import (
	"33r01b/expense-tracker/internal/domain"
	"33r01b/expense-tracker/internal/security"
	"33r01b/expense-tracker/internal/types"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

type updateExpenseReaderMock struct {
	getByUuidFn func(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error)
}

func (m *updateExpenseReaderMock) GetByUuid(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, expenseUuid)
	}
	return nil, nil
}

type updateExpenseWriterMock struct {
	updateFn func(ctx context.Context, expense *domain.Expense) error
}

func (m *updateExpenseWriterMock) Save(ctx context.Context, expense *domain.Expense) error {
	return nil
}

func (m *updateExpenseWriterMock) Update(ctx context.Context, expense *domain.Expense) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, expense)
	}
	return nil
}

func (m *updateExpenseWriterMock) Delete(ctx context.Context, expenseUuid uuid.UUID) error {
	return nil
}

type updateExpenseCategoryReaderForExpenseMock struct {
	getByUuidFn func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error)
}

func (m *updateExpenseCategoryReaderForExpenseMock) GetByUuid(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, categoryUuid)
	}
	return nil, nil
}

type updateExpenseAccountReaderMock struct {
	getByUuidFn func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error)
}

func (m *updateExpenseAccountReaderMock) GetByUuid(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, accountUuid)
	}
	return nil, nil
}

func TestUpdateExpense_Execute_Success(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	expenseUuid := uuid.New()
	categoryUuid := uuid.New()
	oldCategoryUuid := uuid.New()
	oldDescription := "old"
	newDescription := "new description"
	oldUpdatedAt := time.Now().UTC().Add(-1 * time.Hour).Truncate(time.Microsecond)
	newSpentAt := time.Now().UTC().Add(-2 * time.Hour).Truncate(time.Microsecond)
	amount := int64(2500)
	name := "Updated name"

	expense := &domain.Expense{
		Uuid:         expenseUuid,
		Amount:       1200,
		Name:         "Old name",
		Description:  &oldDescription,
		AccountUuid:  accountUuid,
		CategoryUuid: &oldCategoryUuid,
		SpentAt:      time.Now().UTC().Add(-24 * time.Hour),
		UpdatedAt:    oldUpdatedAt,
	}

	var gotCtx context.Context
	var gotExpense *domain.Expense

	reader := &updateExpenseReaderMock{
		getByUuidFn: func(ctx context.Context, inExpenseUuid uuid.UUID) (*domain.Expense, error) {
			if inExpenseUuid != expenseUuid {
				t.Fatalf("expense uuid passed to GetByUuid = %v, want %v", inExpenseUuid, expenseUuid)
			}
			return expense, nil
		},
	}
	writer := &updateExpenseWriterMock{
		updateFn: func(ctx context.Context, e *domain.Expense) error {
			gotCtx = ctx
			gotExpense = e
			return nil
		},
	}
	categoryReader := &updateExpenseCategoryReaderForExpenseMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			if inCategoryUuid != categoryUuid {
				t.Fatalf("category uuid passed to GetByUuid = %v, want %v", inCategoryUuid, categoryUuid)
			}
			return &domain.ExpenseCategory{Uuid: inCategoryUuid, AccountUuid: accountUuid}, nil
		},
	}

	uc := NewUpdateExpense(reader, writer, categoryReader, &updateExpenseAccountReaderMock{})

	beforeUpdate := time.Now().UTC().Truncate(time.Microsecond)
	updated, err := uc.Execute(ctx, UpdateExpenseInput{
		AccountUuid: accountUuid,
		ExpenseUuid: expenseUuid,
		Amount:      &amount,
		Name:        &name,
		Description: types.OptionalNullable[string]{Set: true, Value: &newDescription},
		CategoryUuid: types.OptionalNullable[uuid.UUID]{
			Set:   true,
			Value: &categoryUuid,
		},
		SpentAt: &newSpentAt,
	})
	afterUpdate := time.Now().UTC().Truncate(time.Microsecond)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if updated == nil {
		t.Fatal("Execute() returned nil expense")
	}
	if gotExpense == nil {
		t.Fatal("expenseWriter.Update was not called")
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to Update differs from input ctx")
	}
	if updated != expense {
		t.Fatal("Execute() should return the expense pointer from repository")
	}
	if updated.Amount != amount {
		t.Errorf("Amount = %d, want %d", updated.Amount, amount)
	}
	if updated.Name != name {
		t.Errorf("Name = %q, want %q", updated.Name, name)
	}
	if updated.Description == nil || *updated.Description != newDescription {
		t.Errorf("Description = %v, want %q", updated.Description, newDescription)
	}
	if updated.CategoryUuid == nil || *updated.CategoryUuid != categoryUuid {
		t.Errorf("CategoryUuid = %v, want %v", updated.CategoryUuid, categoryUuid)
	}
	if !updated.SpentAt.Equal(newSpentAt) {
		t.Errorf("SpentAt = %v, want %v", updated.SpentAt, newSpentAt)
	}
	if !updated.UpdatedAt.After(oldUpdatedAt) {
		t.Errorf("UpdatedAt = %v, want after %v", updated.UpdatedAt, oldUpdatedAt)
	}
	if updated.UpdatedAt.Before(beforeUpdate) || updated.UpdatedAt.After(afterUpdate) {
		t.Errorf("UpdatedAt = %v, want between %v and %v", updated.UpdatedAt, beforeUpdate, afterUpdate)
	}
}

func TestUpdateExpense_Execute_Forbidden(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	otherAccountUuid := uuid.New()
	expenseUuid := uuid.New()
	amount := int64(100)

	updateCalled := false
	reader := &updateExpenseReaderMock{
		getByUuidFn: func(ctx context.Context, inExpenseUuid uuid.UUID) (*domain.Expense, error) {
			return &domain.Expense{Uuid: expenseUuid, AccountUuid: otherAccountUuid}, nil
		},
	}
	writer := &updateExpenseWriterMock{
		updateFn: func(ctx context.Context, e *domain.Expense) error {
			updateCalled = true
			return nil
		},
	}

	uc := NewUpdateExpense(reader, writer, &updateExpenseCategoryReaderForExpenseMock{}, &updateExpenseAccountReaderMock{})

	updated, err := uc.Execute(ctx, UpdateExpenseInput{AccountUuid: accountUuid, ExpenseUuid: expenseUuid, Amount: &amount})
	if !errors.Is(err, security.ErrForbidden) {
		t.Fatalf("Execute() error = %v, want %v", err, security.ErrForbidden)
	}
	if updated != nil {
		t.Fatalf("Execute() expense = %+v, want nil", updated)
	}
	if updateCalled {
		t.Fatal("expenseWriter.Update should not be called when account is forbidden")
	}
}

func TestUpdateExpense_Execute_GetByUuidError(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	expenseUuid := uuid.New()
	name := "name"
	wantErr := domain.NewExpenseNotFoundErrorByUuid(expenseUuid)

	reader := &updateExpenseReaderMock{
		getByUuidFn: func(ctx context.Context, inExpenseUuid uuid.UUID) (*domain.Expense, error) {
			return nil, wantErr
		},
	}

	uc := NewUpdateExpense(reader, &updateExpenseWriterMock{}, &updateExpenseCategoryReaderForExpenseMock{}, &updateExpenseAccountReaderMock{})

	updated, err := uc.Execute(ctx, UpdateExpenseInput{AccountUuid: accountUuid, ExpenseUuid: expenseUuid, Name: &name})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
	if updated != nil {
		t.Fatalf("Execute() expense = %+v, want nil", updated)
	}
}

func TestUpdateExpense_Execute_RepoError(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	expenseUuid := uuid.New()
	name := "name"
	wantErr := errors.New("update failed")

	reader := &updateExpenseReaderMock{
		getByUuidFn: func(ctx context.Context, inExpenseUuid uuid.UUID) (*domain.Expense, error) {
			return &domain.Expense{Uuid: expenseUuid, AccountUuid: accountUuid}, nil
		},
	}
	writer := &updateExpenseWriterMock{
		updateFn: func(ctx context.Context, e *domain.Expense) error {
			return wantErr
		},
	}

	uc := NewUpdateExpense(reader, writer, &updateExpenseCategoryReaderForExpenseMock{}, &updateExpenseAccountReaderMock{})

	updated, err := uc.Execute(ctx, UpdateExpenseInput{AccountUuid: accountUuid, ExpenseUuid: expenseUuid, Name: &name})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
	if updated != nil {
		t.Fatalf("Execute() expense = %+v, want nil", updated)
	}
}

func TestUpdateExpense_Execute_ForbiddenCategory(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	otherAccountUuid := uuid.New()
	expenseUuid := uuid.New()
	categoryUuid := uuid.New()

	updateCalled := false
	reader := &updateExpenseReaderMock{
		getByUuidFn: func(ctx context.Context, inExpenseUuid uuid.UUID) (*domain.Expense, error) {
			return &domain.Expense{Uuid: expenseUuid, AccountUuid: accountUuid}, nil
		},
	}
	writer := &updateExpenseWriterMock{
		updateFn: func(ctx context.Context, e *domain.Expense) error {
			updateCalled = true
			return nil
		},
	}
	categoryReader := &updateExpenseCategoryReaderForExpenseMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return &domain.ExpenseCategory{Uuid: inCategoryUuid, AccountUuid: otherAccountUuid}, nil
		},
	}

	uc := NewUpdateExpense(reader, writer, categoryReader, &updateExpenseAccountReaderMock{})

	updated, err := uc.Execute(ctx, UpdateExpenseInput{
		AccountUuid: accountUuid,
		ExpenseUuid: expenseUuid,
		CategoryUuid: types.OptionalNullable[uuid.UUID]{
			Set:   true,
			Value: &categoryUuid,
		},
	})
	if !errors.Is(err, security.ErrForbidden) {
		t.Fatalf("Execute() error = %v, want %v", err, security.ErrForbidden)
	}
	if updated != nil {
		t.Fatalf("Execute() expense = %+v, want nil", updated)
	}
	if updateCalled {
		t.Fatal("expenseWriter.Update should not be called for forbidden category")
	}
}

func TestUpdateExpense_Execute_DescriptionNormalizationAndCopy(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	expenseUuid := uuid.New()

	oldDescription := "old"
	newDescription := "  new value  "

	reader := &updateExpenseReaderMock{
		getByUuidFn: func(ctx context.Context, inExpenseUuid uuid.UUID) (*domain.Expense, error) {
			return &domain.Expense{
				Uuid:        expenseUuid,
				AccountUuid: accountUuid,
				Description: &oldDescription,
			}, nil
		},
	}
	writer := &updateExpenseWriterMock{}
	uc := NewUpdateExpense(reader, writer, &updateExpenseCategoryReaderForExpenseMock{}, &updateExpenseAccountReaderMock{})

	updated, err := uc.Execute(ctx, UpdateExpenseInput{
		AccountUuid: accountUuid,
		ExpenseUuid: expenseUuid,
		Description: types.OptionalNullable[string]{Set: true, Value: &newDescription},
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if updated == nil || updated.Description == nil || *updated.Description != "new value" {
		t.Fatalf("Description = %v, want %q", updated.Description, "new value")
	}

	newDescription = "changed outside"
	if updated.Description == nil || *updated.Description != "new value" {
		t.Fatalf("Description should not change after source mutation, got %v", updated.Description)
	}

	blank := "   "
	updated, err = uc.Execute(ctx, UpdateExpenseInput{
		AccountUuid: accountUuid,
		ExpenseUuid: expenseUuid,
		Description: types.OptionalNullable[string]{Set: true, Value: &blank},
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if updated.Description != nil {
		t.Fatalf("Description = %v, want nil for blank string", updated.Description)
	}
}
