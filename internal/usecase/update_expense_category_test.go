package usecase

import (
	"context"
	"errors"
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/security"
	"github.com/33r01b/expense-tracker/internal/types"
	"testing"
	"time"

	"github.com/google/uuid"
)

type updateExpenseCategoryWriterMock struct {
	updateFn func(ctx context.Context, category *domain.ExpenseCategory) error
}

func (m *updateExpenseCategoryWriterMock) Save(ctx context.Context, category *domain.ExpenseCategory) error {
	return nil
}

func (m *updateExpenseCategoryWriterMock) Update(ctx context.Context, category *domain.ExpenseCategory) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, category)
	}
	return nil
}

func (m *updateExpenseCategoryWriterMock) Delete(ctx context.Context, categoryUuid uuid.UUID) error {
	return nil
}

type updateExpenseCategoryReaderMock struct {
	getByUuidFn func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error)
}

func (m *updateExpenseCategoryReaderMock) GetByUuid(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, categoryUuid)
	}
	return nil, nil
}

func (m *updateExpenseCategoryReaderMock) FindByAccount(ctx context.Context, accountUuid uuid.UUID) ([]domain.ExpenseCategory, error) {
	return nil, nil
}

func TestUpdateExpenseCategory_Execute_Success(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	categoryUuid := uuid.New()
	oldUpdatedAt := time.Now().UTC().Add(-1 * time.Hour).Truncate(time.Microsecond)
	name := "Updated name"
	description := "Updated description"

	category := &domain.ExpenseCategory{
		Uuid:        categoryUuid,
		Name:        "Old name",
		Description: strPtr("Old description"),
		AccountUuid: accountUuid,
		UpdatedAt:   oldUpdatedAt,
	}

	var gotCtx context.Context
	var updatedCategory *domain.ExpenseCategory
	writer := &updateExpenseCategoryWriterMock{
		updateFn: func(ctx context.Context, inCategory *domain.ExpenseCategory) error {
			gotCtx = ctx
			updatedCategory = inCategory
			return nil
		},
	}
	reader := &updateExpenseCategoryReaderMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			if inCategoryUuid != categoryUuid {
				t.Fatalf("category uuid passed to GetByUuid = %v, want %v", inCategoryUuid, categoryUuid)
			}
			return category, nil
		},
	}

	uc := NewUpdateExpenseCategory(writer, reader)

	beforeUpdate := time.Now().UTC().Truncate(time.Microsecond)
	gotCategory, err := uc.Execute(ctx, UpdateExpenseCategoryInput{
		AccountUuid:  accountUuid,
		CategoryUuid: categoryUuid,
		Name:         &name,
		Description:  types.OptionalNullable[string]{Set: true, Value: &description},
	})
	afterUpdate := time.Now().UTC().Truncate(time.Microsecond)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if gotCategory == nil {
		t.Fatal("Execute() returned nil category")
	}
	if gotCategory != category {
		t.Fatal("Execute() should return the category pointer from repository")
	}
	if updatedCategory == nil {
		t.Fatal("categoryWriter.Update was not called")
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to Update differs from input ctx")
	}
	if gotCategory.Name != name {
		t.Errorf("Name = %q, want %q", gotCategory.Name, name)
	}
	if gotCategory.Description == nil || *gotCategory.Description != description {
		t.Errorf("Description = %v, want %q", gotCategory.Description, description)
	}
	if !gotCategory.UpdatedAt.After(oldUpdatedAt) {
		t.Errorf("UpdatedAt = %v, want after %v", gotCategory.UpdatedAt, oldUpdatedAt)
	}
	if gotCategory.UpdatedAt.Before(beforeUpdate) || gotCategory.UpdatedAt.After(afterUpdate) {
		t.Errorf("UpdatedAt = %v, want between %v and %v", gotCategory.UpdatedAt, beforeUpdate, afterUpdate)
	}
}

func TestUpdateExpenseCategory_Execute_Partial(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	categoryUuid := uuid.New()
	oldUpdatedAt := time.Now().UTC().Add(-1 * time.Hour).Truncate(time.Microsecond)
	newName := "New name only"
	oldDescription := "Keep this description"

	category := &domain.ExpenseCategory{
		Uuid:        categoryUuid,
		Name:        "Old name",
		Description: &oldDescription,
		AccountUuid: accountUuid,
		UpdatedAt:   oldUpdatedAt,
	}

	updateCalled := false
	writer := &updateExpenseCategoryWriterMock{
		updateFn: func(ctx context.Context, inCategory *domain.ExpenseCategory) error {
			updateCalled = true
			return nil
		},
	}
	reader := &updateExpenseCategoryReaderMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return category, nil
		},
	}

	uc := NewUpdateExpenseCategory(writer, reader)

	gotCategory, err := uc.Execute(ctx, UpdateExpenseCategoryInput{
		AccountUuid:  accountUuid,
		CategoryUuid: categoryUuid,
		Name:         &newName,
		Description:  types.OptionalNullable[string]{Set: false, Value: nil},
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !updateCalled {
		t.Fatal("categoryWriter.Update was not called")
	}
	if gotCategory == nil {
		t.Fatal("Execute() returned nil category")
	}
	if gotCategory.Name != newName {
		t.Errorf("Name = %q, want %q", gotCategory.Name, newName)
	}
	if gotCategory.Description == nil || *gotCategory.Description != oldDescription {
		t.Errorf("Description = %v, want %q", gotCategory.Description, oldDescription)
	}
	if !gotCategory.UpdatedAt.After(oldUpdatedAt) {
		t.Errorf("UpdatedAt = %v, want after %v", gotCategory.UpdatedAt, oldUpdatedAt)
	}
}

func TestUpdateExpenseCategory_Execute_Forbidden(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	otherAccountUuid := uuid.New()
	categoryUuid := uuid.New()
	name := "Updated name"

	updateCalled := false
	writer := &updateExpenseCategoryWriterMock{
		updateFn: func(ctx context.Context, category *domain.ExpenseCategory) error {
			updateCalled = true
			return nil
		},
	}
	reader := &updateExpenseCategoryReaderMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return &domain.ExpenseCategory{
				Uuid:        categoryUuid,
				AccountUuid: otherAccountUuid,
			}, nil
		},
	}

	uc := NewUpdateExpenseCategory(writer, reader)

	gotCategory, err := uc.Execute(ctx, UpdateExpenseCategoryInput{AccountUuid: accountUuid, CategoryUuid: categoryUuid, Name: &name})
	if !errors.Is(err, security.ErrForbidden) {
		t.Fatalf("Execute() error = %v, want %v", err, security.ErrForbidden)
	}
	if gotCategory != nil {
		t.Fatalf("Execute() category = %+v, want nil", gotCategory)
	}
	if updateCalled {
		t.Fatal("categoryWriter.Update should not be called when account is forbidden")
	}
}

func TestUpdateExpenseCategory_Execute_GetByUuidError(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	categoryUuid := uuid.New()
	name := "Updated name"
	wantErr := domain.NewExpenseCategoryNotFoundErrorByUuid(categoryUuid)

	writer := &updateExpenseCategoryWriterMock{}
	reader := &updateExpenseCategoryReaderMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return nil, wantErr
		},
	}

	uc := NewUpdateExpenseCategory(writer, reader)

	gotCategory, err := uc.Execute(ctx, UpdateExpenseCategoryInput{AccountUuid: accountUuid, CategoryUuid: categoryUuid, Name: &name})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
	if gotCategory != nil {
		t.Fatalf("Execute() category = %+v, want nil", gotCategory)
	}
}

func TestUpdateExpenseCategory_Execute_RepoError(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	categoryUuid := uuid.New()
	name := "Updated name"
	wantErr := errors.New("update failed")

	writer := &updateExpenseCategoryWriterMock{
		updateFn: func(ctx context.Context, inCategory *domain.ExpenseCategory) error {
			return wantErr
		},
	}
	reader := &updateExpenseCategoryReaderMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return &domain.ExpenseCategory{
				Uuid:        categoryUuid,
				AccountUuid: accountUuid,
			}, nil
		},
	}

	uc := NewUpdateExpenseCategory(writer, reader)

	gotCategory, err := uc.Execute(ctx, UpdateExpenseCategoryInput{AccountUuid: accountUuid, CategoryUuid: categoryUuid, Name: &name})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
	if gotCategory != nil {
		t.Fatalf("Execute() category = %+v, want nil", gotCategory)
	}
}
