package service

import (
	"33r01b/expense-tracker/internal/domain"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

type expenseCategoryRepoMock struct {
	saveFn          func(ctx context.Context, category *domain.ExpenseCategory) error
	updateFn        func(ctx context.Context, category *domain.ExpenseCategory) error
	getByUuidFn     func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error)
	findByAccountFn func(ctx context.Context, accountUuid uuid.UUID) ([]domain.ExpenseCategory, error)
	deleteFn        func(ctx context.Context, categoryUuid uuid.UUID) error
}

func (m *expenseCategoryRepoMock) Save(ctx context.Context, category *domain.ExpenseCategory) error {
	if m.saveFn != nil {
		return m.saveFn(ctx, category)
	}
	return nil
}

func (m *expenseCategoryRepoMock) Update(ctx context.Context, category *domain.ExpenseCategory) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, category)
	}
	return nil
}

func (m *expenseCategoryRepoMock) GetByUuid(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, categoryUuid)
	}
	return nil, nil
}

func (m *expenseCategoryRepoMock) FindByAccount(ctx context.Context, accountUuid uuid.UUID) ([]domain.ExpenseCategory, error) {
	if m.findByAccountFn != nil {
		return m.findByAccountFn(ctx, accountUuid)
	}
	return nil, nil
}

func (m *expenseCategoryRepoMock) Delete(ctx context.Context, categoryUuid uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, categoryUuid)
	}
	return nil
}

func TestExpenseCategoryManager_Update_Success(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	categoryUuid := uuid.New()
	oldUpdatedAt := time.Now().UTC().Add(-1 * time.Hour).Truncate(time.Microsecond)
	name := "Updated name"
	description := "Updated description"

	category := &domain.ExpenseCategory{
		Uuid:        categoryUuid,
		Name:        "Old name",
		Description: "Old description",
		AccountUuid: accountUuid,
		UpdatedAt:   oldUpdatedAt,
	}

	var gotCtx context.Context
	var updatedCategory *domain.ExpenseCategory
	repo := &expenseCategoryRepoMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			if inCategoryUuid != categoryUuid {
				t.Fatalf("category uuid passed to GetByUuid = %v, want %v", inCategoryUuid, categoryUuid)
			}
			return category, nil
		},
		updateFn: func(ctx context.Context, inCategory *domain.ExpenseCategory) error {
			gotCtx = ctx
			updatedCategory = inCategory
			return nil
		},
	}

	cm := NewExpenseCategoryManager(repo, &accountRepoMock{})

	beforeUpdate := time.Now().UTC().Truncate(time.Microsecond)
	gotCategory, err := cm.Update(ctx, accountUuid, categoryUuid, UpdateExpenseCategoryInput{
		Name:        &name,
		Description: &description,
	})
	afterUpdate := time.Now().UTC().Truncate(time.Microsecond)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if gotCategory == nil {
		t.Fatal("Update() returned nil category")
	}
	if gotCategory != category {
		t.Fatal("Update() should return the category pointer from repository")
	}
	if updatedCategory == nil {
		t.Fatal("categoryRepo.Update was not called")
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to Update differs from input ctx")
	}
	if gotCategory.Name != name {
		t.Errorf("Name = %q, want %q", gotCategory.Name, name)
	}
	if gotCategory.Description != description {
		t.Errorf("Description = %q, want %q", gotCategory.Description, description)
	}
	if !gotCategory.UpdatedAt.After(oldUpdatedAt) {
		t.Errorf("UpdatedAt = %v, want after %v", gotCategory.UpdatedAt, oldUpdatedAt)
	}
	if gotCategory.UpdatedAt.Before(beforeUpdate) || gotCategory.UpdatedAt.After(afterUpdate) {
		t.Errorf("UpdatedAt = %v, want between %v and %v", gotCategory.UpdatedAt, beforeUpdate, afterUpdate)
	}
}

func TestExpenseCategoryManager_Update_Partial(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	categoryUuid := uuid.New()
	oldUpdatedAt := time.Now().UTC().Add(-1 * time.Hour).Truncate(time.Microsecond)
	newName := "New name only"
	oldDescription := "Keep this description"

	category := &domain.ExpenseCategory{
		Uuid:        categoryUuid,
		Name:        "Old name",
		Description: oldDescription,
		AccountUuid: accountUuid,
		UpdatedAt:   oldUpdatedAt,
	}

	updateCalled := false
	repo := &expenseCategoryRepoMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return category, nil
		},
		updateFn: func(ctx context.Context, inCategory *domain.ExpenseCategory) error {
			updateCalled = true
			return nil
		},
	}

	cm := NewExpenseCategoryManager(repo, &accountRepoMock{})

	gotCategory, err := cm.Update(ctx, accountUuid, categoryUuid, UpdateExpenseCategoryInput{
		Name:        &newName,
		Description: nil,
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if !updateCalled {
		t.Fatal("categoryRepo.Update was not called")
	}
	if gotCategory == nil {
		t.Fatal("Update() returned nil category")
	}
	if gotCategory.Name != newName {
		t.Errorf("Name = %q, want %q", gotCategory.Name, newName)
	}
	if gotCategory.Description != oldDescription {
		t.Errorf("Description = %q, want %q", gotCategory.Description, oldDescription)
	}
	if !gotCategory.UpdatedAt.After(oldUpdatedAt) {
		t.Errorf("UpdatedAt = %v, want after %v", gotCategory.UpdatedAt, oldUpdatedAt)
	}
}

func TestExpenseCategoryManager_Update_Forbidden(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	otherAccountUuid := uuid.New()
	categoryUuid := uuid.New()
	name := "Updated name"

	updateCalled := false
	repo := &expenseCategoryRepoMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return &domain.ExpenseCategory{
				Uuid:        categoryUuid,
				AccountUuid: otherAccountUuid,
			}, nil
		},
		updateFn: func(ctx context.Context, category *domain.ExpenseCategory) error {
			updateCalled = true
			return nil
		},
	}

	cm := NewExpenseCategoryManager(repo, &accountRepoMock{})

	gotCategory, err := cm.Update(ctx, accountUuid, categoryUuid, UpdateExpenseCategoryInput{Name: &name})
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("Update() error = %v, want %v", err, domain.ErrForbidden)
	}
	if gotCategory != nil {
		t.Fatalf("Update() category = %+v, want nil", gotCategory)
	}
	if updateCalled {
		t.Fatal("categoryRepo.Update should not be called when account is forbidden")
	}
}

func TestExpenseCategoryManager_Update_GetByUuidError(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	categoryUuid := uuid.New()
	name := "Updated name"
	wantErr := domain.NewExpenseCategoryNotFoundErrorByUuid(categoryUuid)

	repo := &expenseCategoryRepoMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return nil, wantErr
		},
	}

	cm := NewExpenseCategoryManager(repo, &accountRepoMock{})

	gotCategory, err := cm.Update(ctx, accountUuid, categoryUuid, UpdateExpenseCategoryInput{Name: &name})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Update() error = %v, want %v", err, wantErr)
	}
	if gotCategory != nil {
		t.Fatalf("Update() category = %+v, want nil", gotCategory)
	}
}

func TestExpenseCategoryManager_Update_RepoError(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	categoryUuid := uuid.New()
	name := "Updated name"
	wantErr := errors.New("update failed")

	repo := &expenseCategoryRepoMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return &domain.ExpenseCategory{
				Uuid:        categoryUuid,
				AccountUuid: accountUuid,
			}, nil
		},
		updateFn: func(ctx context.Context, inCategory *domain.ExpenseCategory) error {
			return wantErr
		},
	}

	cm := NewExpenseCategoryManager(repo, &accountRepoMock{})

	gotCategory, err := cm.Update(ctx, accountUuid, categoryUuid, UpdateExpenseCategoryInput{Name: &name})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Update() error = %v, want %v", err, wantErr)
	}
	if gotCategory != nil {
		t.Fatalf("Update() category = %+v, want nil", gotCategory)
	}
}

func TestExpenseCategoryManager_CreateCategory_Success(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	in := CreateExpenseCategoryInput{
		Name:        "Food",
		Description: "Everyday meals",
	}

	var gotCtx context.Context
	var gotCategory *domain.ExpenseCategory

	repo := &expenseCategoryRepoMock{
		saveFn: func(ctx context.Context, category *domain.ExpenseCategory) error {
			gotCtx = ctx
			gotCategory = category
			return nil
		},
	}

	cm := NewExpenseCategoryManager(repo, &accountRepoMock{
		getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
			return &domain.Account{Uuid: accountUuid}, nil
		},
	})

	category, err := cm.Create(ctx, accountUuid, in)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if category == nil {
		t.Fatal("Create() returned nil category")
	}
	if gotCategory == nil {
		t.Fatal("accountRepo.Save was not called")
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to Save differs from input ctx")
	}
	if category != gotCategory {
		t.Errorf("Create() returned different category pointer than passed to accountRepo.Save")
	}
	if category.Name != in.Name {
		t.Errorf("Name = %q, want %q", category.Name, in.Name)
	}
	if category.Description != in.Description {
		t.Errorf("Description = %q, want %q", category.Description, in.Description)
	}
	if category.AccountUuid != accountUuid {
		t.Errorf("AccountUuid = %v, want %v", category.AccountUuid, accountUuid)
	}
}

func TestExpenseCategoryManager_CreateCategory_RepoError(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	in := CreateExpenseCategoryInput{
		Name:        "Transport",
		Description: "Taxi and metro",
	}
	wantErr := errors.New("save failed")

	repo := &expenseCategoryRepoMock{
		saveFn: func(ctx context.Context, category *domain.ExpenseCategory) error {
			return wantErr
		},
	}

	cm := NewExpenseCategoryManager(repo, &accountRepoMock{
		getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
			return &domain.Account{Uuid: accountUuid}, nil
		},
	})

	category, err := cm.Create(ctx, accountUuid, in)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Create() error = %v, want %v", err, wantErr)
	}
	if category != nil {
		t.Fatalf("Create() category = %+v, want nil", category)
	}
}

func TestExpenseCategoryManager_CreateCategory_InvalidInput(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	in := CreateExpenseCategoryInput{
		Name:        " ",
		Description: "Taxi and metro",
	}

	saveCalled := false
	repo := &expenseCategoryRepoMock{
		saveFn: func(ctx context.Context, category *domain.ExpenseCategory) error {
			saveCalled = true
			return nil
		},
	}

	cm := NewExpenseCategoryManager(repo, &accountRepoMock{
		getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
			return &domain.Account{Uuid: accountUuid}, nil
		},
	})

	category, err := cm.Create(ctx, accountUuid, in)
	if !errors.Is(err, domain.ErrExpenseCategoryNameRequired) {
		t.Fatalf("Create() error = %v, want %v", err, domain.ErrExpenseCategoryNameRequired)
	}
	if category != nil {
		t.Fatalf("Create() category = %+v, want nil", category)
	}
	if saveCalled {
		t.Fatal("accountRepo.Save was called for invalid input")
	}
}

func TestExpenseCategoryManager_GetByUuid_Success(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	id := uuid.New()
	wantCategory := &domain.ExpenseCategory{
		Uuid:        id,
		Name:        "Utilities",
		Description: "Internet and electricity",
		AccountUuid: accountUuid,
	}

	var gotCtx context.Context
	var gotUUID uuid.UUID

	repo := &expenseCategoryRepoMock{
		getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			gotCtx = ctx
			gotUUID = categoryUuid
			return wantCategory, nil
		},
	}

	cm := NewExpenseCategoryManager(repo, &accountRepoMock{})

	category, err := cm.GetByUuid(ctx, accountUuid, id)
	if err != nil {
		t.Fatalf("GetByUuid() error = %v", err)
	}
	if category == nil {
		t.Fatal("GetByUuid() returned nil category")
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to GetByUuid differs from input ctx")
	}
	if gotUUID != id {
		t.Errorf("uuid passed to GetByUuid = %v, want %v", gotUUID, id)
	}
	if category != wantCategory {
		t.Errorf("GetByUuid() returned different category pointer")
	}
}

func TestExpenseCategoryManager_GetByUuid_RepoError(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	id := uuid.New()
	wantErr := errors.New("not found")

	repo := &expenseCategoryRepoMock{
		getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return nil, wantErr
		},
	}

	cm := NewExpenseCategoryManager(repo, &accountRepoMock{})

	category, err := cm.GetByUuid(ctx, accountUuid, id)
	if !errors.Is(err, wantErr) {
		t.Fatalf("GetByUuid() error = %v, want %v", err, wantErr)
	}
	if category != nil {
		t.Fatalf("GetByUuid() category = %+v, want nil", category)
	}
}

func TestExpenseCategoryManager_GetByUuid_Forbidden(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	otherAccountUuid := uuid.New()
	id := uuid.New()

	repo := &expenseCategoryRepoMock{
		getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return &domain.ExpenseCategory{
				Uuid:        id,
				AccountUuid: otherAccountUuid,
			}, nil
		},
	}

	cm := NewExpenseCategoryManager(repo, &accountRepoMock{})

	category, err := cm.GetByUuid(ctx, accountUuid, id)
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("GetByUuid() error = %v, want %v", err, domain.ErrForbidden)
	}
	if category != nil {
		t.Fatalf("GetByUuid() category = %+v, want nil", category)
	}
}

func TestExpenseCategoryManager_FindByAccount(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	wantCategories := []domain.ExpenseCategory{
		{Uuid: uuid.New(), Name: "Food", AccountUuid: accountUuid},
		{Uuid: uuid.New(), Name: "Transport", AccountUuid: accountUuid},
	}

	var gotCtx context.Context
	var gotAccountUUID uuid.UUID

	repo := &expenseCategoryRepoMock{
		findByAccountFn: func(ctx context.Context, inAccountUuid uuid.UUID) ([]domain.ExpenseCategory, error) {
			gotCtx = ctx
			gotAccountUUID = inAccountUuid
			return wantCategories, nil
		},
	}

	cm := NewExpenseCategoryManager(repo, &accountRepoMock{})

	gotCategories, err := cm.FindByAccount(ctx, accountUuid)
	if err != nil {
		t.Fatalf("FindByAccount() error = %v", err)
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to FindByAccount differs from input ctx")
	}
	if gotAccountUUID != accountUuid {
		t.Errorf("account uuid passed to FindByAccount = %v, want %v", gotAccountUUID, accountUuid)
	}
	if len(gotCategories) != len(wantCategories) {
		t.Fatalf("FindByAccount() len = %d, want %d", len(gotCategories), len(wantCategories))
	}
	for i := range wantCategories {
		if gotCategories[i] != wantCategories[i] {
			t.Fatalf("FindByAccount() category[%d] = %+v, want %+v", i, gotCategories[i], wantCategories[i])
		}
	}
}

func TestExpenseCategoryManager_Delete_Success(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	categoryUuid := uuid.New()

	var gotCtx context.Context
	var gotGetByUuid uuid.UUID
	var gotCategoryUUID uuid.UUID
	getByUuidCalled := false
	deleteCalled := false

	repo := &expenseCategoryRepoMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			getByUuidCalled = true
			gotGetByUuid = inCategoryUuid
			return &domain.ExpenseCategory{
				Uuid:        categoryUuid,
				AccountUuid: accountUuid,
			}, nil
		},
		deleteFn: func(ctx context.Context, inCategoryUuid uuid.UUID) error {
			deleteCalled = true
			gotCtx = ctx
			gotCategoryUUID = inCategoryUuid
			return nil
		},
	}

	cm := NewExpenseCategoryManager(repo, &accountRepoMock{})

	if err := cm.Delete(ctx, accountUuid, categoryUuid); err != nil {
		t.Fatalf("Delete() error = %v, want nil", err)
	}
	if !getByUuidCalled {
		t.Fatal("accountRepo.GetByUuid was not called")
	}
	if !deleteCalled {
		t.Fatal("accountRepo.Delete was not called")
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

func TestExpenseCategoryManager_Delete_Forbidden(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	otherAccountUuid := uuid.New()
	categoryUuid := uuid.New()

	deleteCalled := false
	repo := &expenseCategoryRepoMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return &domain.ExpenseCategory{
				Uuid:        categoryUuid,
				AccountUuid: otherAccountUuid,
			}, nil
		},
		deleteFn: func(ctx context.Context, inCategoryUuid uuid.UUID) error {
			deleteCalled = true
			return nil
		},
	}

	cm := NewExpenseCategoryManager(repo, &accountRepoMock{})

	err := cm.Delete(ctx, accountUuid, categoryUuid)
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("Delete() error = %v, want %v", err, domain.ErrForbidden)
	}
	if deleteCalled {
		t.Fatal("accountRepo.Delete should not be called when account is forbidden")
	}
}

func TestExpenseCategoryManager_Delete_RepoError(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	categoryUuid := uuid.New()
	wantErr := errors.New("delete failed")

	repo := &expenseCategoryRepoMock{
		getByUuidFn: func(ctx context.Context, inCategoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return &domain.ExpenseCategory{
				Uuid:        categoryUuid,
				AccountUuid: accountUuid,
			}, nil
		},
		deleteFn: func(ctx context.Context, inCategoryUuid uuid.UUID) error { return wantErr },
	}

	cm := NewExpenseCategoryManager(repo, &accountRepoMock{})

	err := cm.Delete(ctx, accountUuid, categoryUuid)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Delete() error = %v, want %v", err, wantErr)
	}
}
