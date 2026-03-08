package service

import (
	"33r01b/expense-tracker/internal/domain"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

type expenseRepoMock struct {
	saveFn         func(ctx context.Context, expense *domain.Expense) error
	getByUuidFn    func(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error)
	findByFilterFn func(ctx context.Context, filter ExpenseFilter, page Pagination) ([]domain.Expense, error)
	deleteFn       func(ctx context.Context, expenseUuid uuid.UUID) error
}

func (m *expenseRepoMock) Save(ctx context.Context, expense *domain.Expense) error {
	if m.saveFn != nil {
		return m.saveFn(ctx, expense)
	}
	return nil
}

func (m *expenseRepoMock) GetByUuid(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, expenseUuid)
	}
	return nil, nil
}

func (m *expenseRepoMock) FindByFilter(ctx context.Context, filter ExpenseFilter, page Pagination) ([]domain.Expense, error) {
	if m.findByFilterFn != nil {
		return m.findByFilterFn(ctx, filter, page)
	}
	return nil, nil
}

func (m *expenseRepoMock) Delete(ctx context.Context, expenseUuid uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, expenseUuid)
	}
	return nil
}

func newExpenseManagerForTest(expenseRepo ExpenseRepository) *ExpenseManager {
	return NewExpenseManager(expenseRepo, &expenseCategoryRepoMock{}, &accountRepoMock{})
}

func TestExpenseManager_Create_Success(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	categoryUuid := uuid.New()
	in := CreateExpenseInput{
		Amount:       1599,
		Name:         " Lunch ",
		Description:  "Business lunch",
		CategoryUuid: &categoryUuid,
		SpentAt:      time.Now().UTC(),
	}

	var gotCtx context.Context
	var gotExpense *domain.Expense

	repo := &expenseRepoMock{
		saveFn: func(ctx context.Context, expense *domain.Expense) error {
			gotCtx = ctx
			gotExpense = expense
			return nil
		},
	}

	em := NewExpenseManager(
		repo,
		&expenseCategoryRepoMock{
			getByUuidFn: func(ctx context.Context, categoryUuid uuid.UUID) (*domain.ExpenseCategory, error) {
				return &domain.ExpenseCategory{
					Uuid:        categoryUuid,
					AccountUuid: accountUuid,
				}, nil
			},
		},
		&accountRepoMock{
			getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
				return &domain.Account{Uuid: accountUuid}, nil
			},
		},
	)

	expense, err := em.Create(ctx, accountUuid, in)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if expense == nil {
		t.Fatal("Create() returned nil expense")
	}
	if gotExpense == nil {
		t.Fatal("accountRepo.Save was not called")
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to Save differs from input ctx")
	}
	if expense != gotExpense {
		t.Errorf("Create() returned different expense pointer than passed to accountRepo.Save")
	}
	if expense.Amount != in.Amount {
		t.Errorf("Amount = %d, want %d", expense.Amount, in.Amount)
	}
	if expense.Name != "Lunch" {
		t.Errorf("Name = %q, want %q", expense.Name, "Lunch")
	}
	if expense.Description != in.Description {
		t.Errorf("Description = %q, want %q", expense.Description, in.Description)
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

func TestExpenseManager_Create_RepoError(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	in := CreateExpenseInput{
		Amount:      2000,
		Name:        "Taxi",
		Description: "Airport",
		SpentAt:     time.Now().UTC(),
	}
	wantErr := errors.New("save failed")

	repo := &expenseRepoMock{
		saveFn: func(ctx context.Context, expense *domain.Expense) error {
			return wantErr
		},
	}

	em := NewExpenseManager(
		repo,
		&expenseCategoryRepoMock{},
		&accountRepoMock{
			getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
				return &domain.Account{Uuid: accountUuid}, nil
			},
		},
	)

	expense, err := em.Create(ctx, accountUuid, in)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Create() error = %v, want %v", err, wantErr)
	}
	if expense != nil {
		t.Fatalf("Create() expense = %+v, want nil", expense)
	}
}

func TestExpenseManager_Create_InvalidInput(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	in := CreateExpenseInput{
		Amount:      1000,
		Name:        " ",
		Description: "No name",
		SpentAt:     time.Now().UTC(),
	}

	saveCalled := false
	repo := &expenseRepoMock{
		saveFn: func(ctx context.Context, expense *domain.Expense) error {
			saveCalled = true
			return nil
		},
	}

	em := NewExpenseManager(
		repo,
		&expenseCategoryRepoMock{},
		&accountRepoMock{
			getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
				return &domain.Account{Uuid: accountUuid}, nil
			},
		},
	)

	expense, err := em.Create(ctx, accountUuid, in)
	if !errors.Is(err, domain.ErrExpenseNameRequired) {
		t.Fatalf("Create() error = %v, want %v", err, domain.ErrExpenseNameRequired)
	}
	if expense != nil {
		t.Fatalf("Create() expense = %+v, want nil", expense)
	}
	if saveCalled {
		t.Fatal("accountRepo.Save was called for invalid input")
	}
}

func TestExpenseManager_GetByUuid_Success(t *testing.T) {
	ctx := context.Background()
	expenseUuid := uuid.New()
	wantExpense := &domain.Expense{
		Uuid:        expenseUuid,
		Amount:      499,
		Name:        "Coffee",
		AccountUuid: uuid.New(),
	}

	var gotCtx context.Context
	var gotExpenseUuid uuid.UUID

	repo := &expenseRepoMock{
		getByUuidFn: func(ctx context.Context, inExpenseUuid uuid.UUID) (*domain.Expense, error) {
			gotCtx = ctx
			gotExpenseUuid = inExpenseUuid
			return wantExpense, nil
		},
	}

	em := newExpenseManagerForTest(repo)

	gotExpense, err := em.GetByUuid(ctx, wantExpense.AccountUuid, expenseUuid)
	if err != nil {
		t.Fatalf("GetByUuid() error = %v", err)
	}
	if gotExpense == nil {
		t.Fatal("GetByUuid() returned nil expense")
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to GetByUuid differs from input ctx")
	}
	if gotExpenseUuid != expenseUuid {
		t.Errorf("uuid passed to GetByUuid = %v, want %v", gotExpenseUuid, expenseUuid)
	}
	if gotExpense != wantExpense {
		t.Errorf("GetByUuid() returned different expense pointer")
	}
}

func TestExpenseManager_GetByUuid_RepoError(t *testing.T) {
	ctx := context.Background()
	expenseUuid := uuid.New()
	wantErr := domain.NewExpenseNotFoundErrorByUuid(expenseUuid)

	repo := &expenseRepoMock{
		getByUuidFn: func(ctx context.Context, inExpenseUuid uuid.UUID) (*domain.Expense, error) {
			return nil, wantErr
		},
	}

	em := newExpenseManagerForTest(repo)

	gotExpense, err := em.GetByUuid(ctx, uuid.New(), expenseUuid)
	if !errors.Is(err, wantErr) {
		t.Fatalf("GetByUuid() error = %v, want %v", err, wantErr)
	}
	if gotExpense != nil {
		t.Fatalf("GetByUuid() expense = %+v, want nil", gotExpense)
	}
}

func TestExpenseManager_FindByFilter_Success(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	categoryUuid := uuid.New()
	from := time.Now().UTC().Add(-24 * time.Hour)
	to := time.Now().UTC()
	filter := ExpenseFilter{
		AccountUuid:  accountUuid,
		CategoryUuid: &categoryUuid,
		From:         &from,
		To:           &to,
	}
	page := Pagination{Limit: 20, Offset: 10}

	wantExpenses := []domain.Expense{
		{Uuid: uuid.New(), Name: "Groceries", AccountUuid: accountUuid},
		{Uuid: uuid.New(), Name: "Metro", AccountUuid: accountUuid},
	}

	var gotCtx context.Context
	var gotFilter ExpenseFilter
	var gotPage Pagination

	repo := &expenseRepoMock{
		findByFilterFn: func(ctx context.Context, inFilter ExpenseFilter, inPage Pagination) ([]domain.Expense, error) {
			gotCtx = ctx
			gotFilter = inFilter
			gotPage = inPage
			return wantExpenses, nil
		},
	}

	em := newExpenseManagerForTest(repo)

	gotExpenses, err := em.FindByFilter(ctx, filter, page)
	if err != nil {
		t.Fatalf("FindByFilter() error = %v", err)
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to FindByFilter differs from input ctx")
	}
	if gotFilter.AccountUuid != filter.AccountUuid {
		t.Errorf("filter.AccountUuid = %v, want %v", gotFilter.AccountUuid, filter.AccountUuid)
	}
	if gotFilter.CategoryUuid == nil || *gotFilter.CategoryUuid != categoryUuid {
		t.Errorf("filter.CategoryUuid = %v, want %v", gotFilter.CategoryUuid, categoryUuid)
	}
	if gotFilter.From == nil || !gotFilter.From.Equal(from) {
		t.Errorf("filter.From = %v, want %v", gotFilter.From, from)
	}
	if gotFilter.To == nil || !gotFilter.To.Equal(to) {
		t.Errorf("filter.To = %v, want %v", gotFilter.To, to)
	}
	if gotPage != page {
		t.Errorf("page = %+v, want %+v", gotPage, page)
	}
	if len(gotExpenses) != len(wantExpenses) {
		t.Fatalf("FindByFilter() len = %d, want %d", len(gotExpenses), len(wantExpenses))
	}
	for i := range wantExpenses {
		if gotExpenses[i] != wantExpenses[i] {
			t.Fatalf("FindByFilter() expense[%d] = %+v, want %+v", i, gotExpenses[i], wantExpenses[i])
		}
	}
}

func TestExpenseManager_FindByFilter_RepoError(t *testing.T) {
	ctx := context.Background()
	filter := ExpenseFilter{AccountUuid: uuid.New()}
	page := Pagination{Limit: 10, Offset: 0}
	wantErr := errors.New("find failed")

	repo := &expenseRepoMock{
		findByFilterFn: func(ctx context.Context, inFilter ExpenseFilter, inPage Pagination) ([]domain.Expense, error) {
			return nil, wantErr
		},
	}

	em := newExpenseManagerForTest(repo)

	gotExpenses, err := em.FindByFilter(ctx, filter, page)
	if !errors.Is(err, wantErr) {
		t.Fatalf("FindByFilter() error = %v, want %v", err, wantErr)
	}
	if gotExpenses != nil {
		t.Fatalf("FindByFilter() expenses = %+v, want nil", gotExpenses)
	}
}

func TestExpenseManager_Delete_Success(t *testing.T) {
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

	repo := &expenseRepoMock{
		getByUuidFn: func(ctx context.Context, inExpenseUuid uuid.UUID) (*domain.Expense, error) {
			return expense, nil
		},
		deleteFn: func(ctx context.Context, inExpenseUuid uuid.UUID) error {
			deleteCalled = true
			gotCtx = ctx
			gotExpenseUuid = inExpenseUuid
			return nil
		},
	}

	em := newExpenseManagerForTest(repo)

	err := em.Delete(ctx, accountUuid, expenseUuid)
	if err != nil {
		t.Fatalf("Delete() error = %v, want nil", err)
	}
	if !deleteCalled {
		t.Fatal("accountRepo.Delete was not called")
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to Delete differs from input ctx")
	}
	if gotExpenseUuid != expenseUuid {
		t.Errorf("expense uuid passed to Delete = %v, want %v", gotExpenseUuid, expenseUuid)
	}
}

func TestExpenseManager_Delete_RepoError(t *testing.T) {
	ctx := context.Background()
	accountUuid := uuid.New()
	expenseUuid := uuid.New()
	expense := &domain.Expense{
		Uuid:        expenseUuid,
		AccountUuid: accountUuid,
	}
	wantErr := errors.New("delete failed")

	repo := &expenseRepoMock{
		getByUuidFn: func(ctx context.Context, inExpenseUuid uuid.UUID) (*domain.Expense, error) {
			return expense, nil
		},
		deleteFn: func(ctx context.Context, inExpenseUuid uuid.UUID) error {
			return wantErr
		},
	}

	em := newExpenseManagerForTest(repo)

	err := em.Delete(ctx, accountUuid, expenseUuid)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Delete() error = %v, want %v", err, wantErr)
	}
}
