package service

import (
	"33r01b/expense-tracker/internal/domain"
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type expenseCategoryRepoMock struct {
	saveFn          func(ctx context.Context, category *domain.ExpenseCategory) error
	getByUuidFn     func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error)
	findByAccountFn func(ctx context.Context, accountUuid uuid.UUID) ([]domain.ExpenseCategory, error)
}

func (m *expenseCategoryRepoMock) Save(ctx context.Context, category *domain.ExpenseCategory) error {
	if m.saveFn != nil {
		return m.saveFn(ctx, category)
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

func TestExpenseCategoryManager_CreateCategory_Success(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	in := CreateExpenseCategoryInput{
		Name:        "Food",
		Description: "Everyday meals",
		AccountUuid: accountUuid,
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

	cm := NewExpenseCategoryManager(repo)

	category, err := cm.CreateCategory(ctx, in)
	if err != nil {
		t.Fatalf("CreateCategory() error = %v", err)
	}
	if category == nil {
		t.Fatal("CreateCategory() returned nil category")
	}
	if gotCategory == nil {
		t.Fatal("repo.Save was not called")
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to Save differs from input ctx")
	}
	if category != gotCategory {
		t.Errorf("CreateCategory() returned different category pointer than passed to repo.Save")
	}
	if category.Name != in.Name {
		t.Errorf("Name = %q, want %q", category.Name, in.Name)
	}
	if category.Description != in.Description {
		t.Errorf("Description = %q, want %q", category.Description, in.Description)
	}
	if category.AccountUuid != in.AccountUuid {
		t.Errorf("AccountUuid = %v, want %v", category.AccountUuid, in.AccountUuid)
	}
}

func TestExpenseCategoryManager_CreateCategory_RepoError(t *testing.T) {
	ctx := context.Background()
	in := CreateExpenseCategoryInput{
		Name:        "Transport",
		Description: "Taxi and metro",
		AccountUuid: uuid.New(),
	}
	wantErr := errors.New("save failed")

	repo := &expenseCategoryRepoMock{
		saveFn: func(ctx context.Context, category *domain.ExpenseCategory) error {
			return wantErr
		},
	}

	cm := NewExpenseCategoryManager(repo)

	category, err := cm.CreateCategory(ctx, in)
	if !errors.Is(err, wantErr) {
		t.Fatalf("CreateCategory() error = %v, want %v", err, wantErr)
	}
	if category != nil {
		t.Fatalf("CreateCategory() category = %+v, want nil", category)
	}
}

func TestExpenseCategoryManager_GetByUuid_Success(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	wantCategory := &domain.ExpenseCategory{
		Uuid:        id,
		Name:        "Utilities",
		Description: "Internet and electricity",
		AccountUuid: uuid.New(),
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

	cm := NewExpenseCategoryManager(repo)

	category, err := cm.GetByUuid(ctx, id)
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
	id := uuid.New()
	wantErr := errors.New("not found")

	repo := &expenseCategoryRepoMock{
		getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
			return nil, wantErr
		},
	}

	cm := NewExpenseCategoryManager(repo)

	category, err := cm.GetByUuid(ctx, id)
	if !errors.Is(err, wantErr) {
		t.Fatalf("GetByUuid() error = %v, want %v", err, wantErr)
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

	cm := NewExpenseCategoryManager(repo)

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
