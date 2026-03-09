package postgres_test

import (
	"context"
	"errors"
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/query"
	"github.com/33r01b/expense-tracker/internal/repository/postgres"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func strPtr(v string) *string {
	return &v
}

func sameUTCDate(a, b time.Time) bool {
	ay, am, ad := a.UTC().Date()
	by, bm, bd := b.UTC().Date()
	return ay == by && am == bm && ad == bd
}

func cleanupExpense(t *testing.T, pool *pgxpool.Pool, id uuid.UUID) {
	t.Helper()
	_, err := pool.Exec(context.Background(), "DELETE FROM expense WHERE uuid = $1", id)
	if err != nil {
		t.Fatalf("failed to cleanup expense: %v", err)
	}
}

func createExpenseTestCategory(
	t *testing.T,
	repo *postgres.ExpenseCategoryRepository,
	pool *pgxpool.Pool,
	accountUuid uuid.UUID,
	name string,
) domain.ExpenseCategory {
	t.Helper()

	now := time.Now().UTC().Truncate(time.Microsecond)
	c := domain.ExpenseCategory{
		Uuid:        uuid.New(),
		Name:        name,
		Description: strPtr("for expense tests"),
		AccountUuid: accountUuid,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := repo.Save(context.Background(), &c); err != nil {
		t.Fatalf("failed to create test category: %v", err)
	}
	t.Cleanup(func() { cleanupExpenseCategory(t, pool, c.Uuid) })

	return c
}

func TestExpenseRepository_Save(t *testing.T) {
	accountRepo, pool := setupTest(t)
	repo := postgres.NewExpenseRepository(pool)
	categoryRepo := postgres.NewExpenseCategoryRepository(pool)
	ctx := context.Background()

	account := createTestAccount(t, accountRepo, pool)
	category := createExpenseTestCategory(t, categoryRepo, pool, account.Uuid, "Food-"+uuid.NewString())

	now := time.Now().UTC().Truncate(time.Microsecond)
	spentAt := now.Add(-24 * time.Hour)
	expense := domain.Expense{
		Uuid:         uuid.New(),
		Amount:       1599,
		Name:         "Lunch",
		Description:  strPtr("Business lunch"),
		AccountUuid:  account.Uuid,
		CategoryUuid: &category.Uuid,
		SpentAt:      spentAt,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	t.Cleanup(func() { cleanupExpense(t, pool, expense.Uuid) })

	if err := repo.Save(ctx, &expense); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	var saved domain.Expense
	err := pool.QueryRow(ctx,
		"SELECT uuid, amount, name, description, account_uuid, category_uuid, spent_at, created_at, updated_at FROM expense WHERE uuid = $1",
		expense.Uuid,
	).Scan(
		&saved.Uuid,
		&saved.Amount,
		&saved.Name,
		&saved.Description,
		&saved.AccountUuid,
		&saved.CategoryUuid,
		&saved.SpentAt,
		&saved.CreatedAt,
		&saved.UpdatedAt,
	)
	if err != nil {
		t.Fatalf("failed to query saved expense: %v", err)
	}

	if saved.Uuid != expense.Uuid {
		t.Errorf("Uuid = %v, want %v", saved.Uuid, expense.Uuid)
	}
	if saved.Amount != expense.Amount {
		t.Errorf("Amount = %d, want %d", saved.Amount, expense.Amount)
	}
	if saved.Name != expense.Name {
		t.Errorf("Name = %q, want %q", saved.Name, expense.Name)
	}
	if saved.Description == nil || expense.Description == nil || *saved.Description != *expense.Description {
		t.Errorf("Description = %v, want %v", saved.Description, expense.Description)
	}
	if saved.AccountUuid != expense.AccountUuid {
		t.Errorf("AccountUuid = %v, want %v", saved.AccountUuid, expense.AccountUuid)
	}
	if saved.CategoryUuid == nil || *saved.CategoryUuid != category.Uuid {
		t.Errorf("CategoryUuid = %v, want %v", saved.CategoryUuid, category.Uuid)
	}
	if !sameUTCDate(saved.SpentAt, expense.SpentAt) {
		t.Errorf("SpentAt = %v, want %v", saved.SpentAt, expense.SpentAt)
	}
}

func TestExpenseRepository_Update(t *testing.T) {
	accountRepo, pool := setupTest(t)
	repo := postgres.NewExpenseRepository(pool)
	categoryRepo := postgres.NewExpenseCategoryRepository(pool)
	ctx := context.Background()

	account := createTestAccount(t, accountRepo, pool)
	oldCategory := createExpenseTestCategory(t, categoryRepo, pool, account.Uuid, "Old-"+uuid.NewString())
	newCategory := createExpenseTestCategory(t, categoryRepo, pool, account.Uuid, "New-"+uuid.NewString())

	now := time.Now().UTC().Truncate(time.Microsecond)
	expense := domain.Expense{
		Uuid:         uuid.New(),
		Amount:       1599,
		Name:         "Lunch",
		Description:  strPtr("Business lunch"),
		AccountUuid:  account.Uuid,
		CategoryUuid: &oldCategory.Uuid,
		SpentAt:      now.Add(-24 * time.Hour),
		CreatedAt:    now.Add(-48 * time.Hour),
		UpdatedAt:    now.Add(-48 * time.Hour),
	}
	t.Cleanup(func() { cleanupExpense(t, pool, expense.Uuid) })

	if err := repo.Save(ctx, &expense); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	newSpentAt := now.Add(-2 * time.Hour)
	newUpdatedAt := now.Add(2 * time.Hour)
	expense.Amount = 2799
	expense.Name = "Dinner"
	expense.Description = strPtr("Team dinner")
	expense.CategoryUuid = &newCategory.Uuid
	expense.SpentAt = newSpentAt
	expense.UpdatedAt = newUpdatedAt

	if err := repo.Update(ctx, &expense); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	var updated domain.Expense
	err := pool.QueryRow(ctx,
		"SELECT uuid, amount, name, description, account_uuid, category_uuid, spent_at, created_at, updated_at FROM expense WHERE uuid = $1",
		expense.Uuid,
	).Scan(
		&updated.Uuid,
		&updated.Amount,
		&updated.Name,
		&updated.Description,
		&updated.AccountUuid,
		&updated.CategoryUuid,
		&updated.SpentAt,
		&updated.CreatedAt,
		&updated.UpdatedAt,
	)
	if err != nil {
		t.Fatalf("failed to query updated expense: %v", err)
	}

	if updated.Uuid != expense.Uuid {
		t.Errorf("Uuid = %v, want %v", updated.Uuid, expense.Uuid)
	}
	if updated.Amount != expense.Amount {
		t.Errorf("Amount = %d, want %d", updated.Amount, expense.Amount)
	}
	if updated.Name != expense.Name {
		t.Errorf("Name = %q, want %q", updated.Name, expense.Name)
	}
	if updated.Description == nil || expense.Description == nil || *updated.Description != *expense.Description {
		t.Errorf("Description = %v, want %v", updated.Description, expense.Description)
	}
	if updated.AccountUuid != account.Uuid {
		t.Errorf("AccountUuid = %v, want %v", updated.AccountUuid, account.Uuid)
	}
	if updated.CategoryUuid == nil || *updated.CategoryUuid != newCategory.Uuid {
		t.Errorf("CategoryUuid = %v, want %v", updated.CategoryUuid, newCategory.Uuid)
	}
	if !sameUTCDate(updated.SpentAt, newSpentAt) {
		t.Errorf("SpentAt = %v, want %v", updated.SpentAt, newSpentAt)
	}
	if !updated.CreatedAt.Equal(now.Add(-48 * time.Hour)) {
		t.Errorf("CreatedAt = %v, want %v", updated.CreatedAt, now.Add(-48*time.Hour))
	}
	if !updated.UpdatedAt.Equal(newUpdatedAt) {
		t.Errorf("UpdatedAt = %v, want %v", updated.UpdatedAt, newUpdatedAt)
	}
}

func TestExpenseRepository_GetByUuid(t *testing.T) {
	accountRepo, pool := setupTest(t)
	repo := postgres.NewExpenseRepository(pool)
	categoryRepo := postgres.NewExpenseCategoryRepository(pool)
	ctx := context.Background()

	account := createTestAccount(t, accountRepo, pool)
	category := createExpenseTestCategory(t, categoryRepo, pool, account.Uuid, "Transport-"+uuid.NewString())

	t.Run("returns saved expense", func(t *testing.T) {
		now := time.Now().UTC().Truncate(time.Microsecond)
		expense := domain.Expense{
			Uuid:         uuid.New(),
			Amount:       2599,
			Name:         "Taxi",
			Description:  strPtr("Airport ride"),
			AccountUuid:  account.Uuid,
			CategoryUuid: &category.Uuid,
			SpentAt:      now.Add(-48 * time.Hour),
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		t.Cleanup(func() { cleanupExpense(t, pool, expense.Uuid) })

		if err := repo.Save(ctx, &expense); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		got, err := repo.GetByUuid(ctx, expense.Uuid)
		if err != nil {
			t.Fatalf("GetByUuid() error = %v", err)
		}
		if got == nil {
			t.Fatal("GetByUuid() returned nil expense")
		}

		if got.Uuid != expense.Uuid {
			t.Errorf("Uuid = %v, want %v", got.Uuid, expense.Uuid)
		}
		if got.Amount != expense.Amount {
			t.Errorf("Amount = %d, want %d", got.Amount, expense.Amount)
		}
		if got.Name != expense.Name {
			t.Errorf("Name = %q, want %q", got.Name, expense.Name)
		}
		if got.Description == nil || expense.Description == nil || *got.Description != *expense.Description {
			t.Errorf("Description = %v, want %v", got.Description, expense.Description)
		}
		if got.AccountUuid != expense.AccountUuid {
			t.Errorf("AccountUuid = %v, want %v", got.AccountUuid, expense.AccountUuid)
		}
		if got.CategoryUuid == nil || *got.CategoryUuid != category.Uuid {
			t.Errorf("CategoryUuid = %v, want %v", got.CategoryUuid, category.Uuid)
		}
		if !sameUTCDate(got.SpentAt, expense.SpentAt) {
			t.Errorf("SpentAt = %v, want %v", got.SpentAt, expense.SpentAt)
		}
	})

	t.Run("returns not found error", func(t *testing.T) {
		id := uuid.New()

		got, err := repo.GetByUuid(ctx, id)
		if err == nil {
			t.Fatalf("GetByUuid() error = nil, want not nil; got expense = %+v", got)
		}
		if got != nil {
			t.Fatalf("GetByUuid() expense = %+v, want nil", got)
		}

		var notFoundErr domain.ExpenseNotFoundError
		if !errors.As(err, &notFoundErr) {
			t.Fatalf("GetByUuid() error = %T, want %T", err, domain.ExpenseNotFoundError{})
		}
	})
}

func TestExpenseRepository_FindByFilter(t *testing.T) {
	accountRepo, pool := setupTest(t)
	repo := postgres.NewExpenseRepository(pool)
	categoryRepo := postgres.NewExpenseCategoryRepository(pool)
	ctx := context.Background()

	accountA := createTestAccount(t, accountRepo, pool)
	accountB := createTestAccount(t, accountRepo, pool)
	categoryA1 := createExpenseTestCategory(t, categoryRepo, pool, accountA.Uuid, "A1-"+uuid.NewString())
	categoryA2 := createExpenseTestCategory(t, categoryRepo, pool, accountA.Uuid, "A2-"+uuid.NewString())

	base := time.Now().UTC().Truncate(time.Microsecond)

	expenseOldA := domain.Expense{
		Uuid:         uuid.New(),
		Amount:       100,
		Name:         "Old",
		Description:  strPtr("old A"),
		AccountUuid:  accountA.Uuid,
		CategoryUuid: &categoryA1.Uuid,
		SpentAt:      base.Add(-72 * time.Hour),
		CreatedAt:    base,
		UpdatedAt:    base,
	}
	expenseNewA := domain.Expense{
		Uuid:         uuid.New(),
		Amount:       200,
		Name:         "New",
		Description:  strPtr("new A"),
		AccountUuid:  accountA.Uuid,
		CategoryUuid: &categoryA2.Uuid,
		SpentAt:      base.Add(-24 * time.Hour),
		CreatedAt:    base,
		UpdatedAt:    base,
	}
	expenseB := domain.Expense{
		Uuid:         uuid.New(),
		Amount:       300,
		Name:         "Other account",
		Description:  strPtr("B"),
		AccountUuid:  accountB.Uuid,
		CategoryUuid: nil,
		SpentAt:      base.Add(-12 * time.Hour),
		CreatedAt:    base,
		UpdatedAt:    base,
	}

	for _, e := range []domain.Expense{expenseOldA, expenseNewA, expenseB} {
		e := e
		t.Cleanup(func() { cleanupExpense(t, pool, e.Uuid) })
		if err := repo.Save(ctx, &e); err != nil {
			t.Fatalf("Save(%s) error = %v", e.Name, err)
		}
	}

	t.Run("returns only account expenses ordered by spent_at desc", func(t *testing.T) {
		got, err := repo.FindByFilter(ctx, query.ExpenseFilter{AccountUuid: accountA.Uuid}, query.Pagination{Limit: 10, Offset: 0})
		if err != nil {
			t.Fatalf("FindByFilter() error = %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("FindByFilter() len = %d, want 2", len(got))
		}
		if got[0].Uuid != expenseNewA.Uuid {
			t.Errorf("got[0].Uuid = %v, want %v", got[0].Uuid, expenseNewA.Uuid)
		}
		if got[1].Uuid != expenseOldA.Uuid {
			t.Errorf("got[1].Uuid = %v, want %v", got[1].Uuid, expenseOldA.Uuid)
		}
	})

	t.Run("applies category filter", func(t *testing.T) {
		got, err := repo.FindByFilter(
			ctx,
			query.ExpenseFilter{AccountUuid: accountA.Uuid, CategoryUuid: &categoryA1.Uuid},
			query.Pagination{Limit: 10, Offset: 0},
		)
		if err != nil {
			t.Fatalf("FindByFilter() error = %v", err)
		}
		if len(got) != 1 {
			t.Fatalf("FindByFilter() len = %d, want 1", len(got))
		}
		if got[0].Uuid != expenseOldA.Uuid {
			t.Errorf("got[0].Uuid = %v, want %v", got[0].Uuid, expenseOldA.Uuid)
		}
	})

	t.Run("applies date range", func(t *testing.T) {
		from := base.Add(-48 * time.Hour)
		to := base.Add(-6 * time.Hour)

		got, err := repo.FindByFilter(
			ctx,
			query.ExpenseFilter{AccountUuid: accountA.Uuid, From: &from, To: &to},
			query.Pagination{Limit: 10, Offset: 0},
		)
		if err != nil {
			t.Fatalf("FindByFilter() error = %v", err)
		}
		if len(got) != 1 {
			t.Fatalf("FindByFilter() len = %d, want 1", len(got))
		}
		if got[0].Uuid != expenseNewA.Uuid {
			t.Errorf("got[0].Uuid = %v, want %v", got[0].Uuid, expenseNewA.Uuid)
		}
	})

	t.Run("uses default limit and normalizes negative offset", func(t *testing.T) {
		manyAccount := createTestAccount(t, accountRepo, pool)
		categoryMany := createExpenseTestCategory(t, categoryRepo, pool, manyAccount.Uuid, "Many-"+uuid.NewString())

		for i := 0; i < 55; i++ {
			e := domain.Expense{
				Uuid:         uuid.New(),
				Amount:       int64(100 + i),
				Name:         "bulk",
				Description:  strPtr("bulk insert"),
				AccountUuid:  manyAccount.Uuid,
				CategoryUuid: &categoryMany.Uuid,
				SpentAt:      base.Add(-time.Duration(i) * time.Minute),
				CreatedAt:    base,
				UpdatedAt:    base,
			}
			t.Cleanup(func() { cleanupExpense(t, pool, e.Uuid) })

			if err := repo.Save(ctx, &e); err != nil {
				t.Fatalf("Save() bulk error = %v", err)
			}
		}

		got, err := repo.FindByFilter(
			ctx,
			query.ExpenseFilter{AccountUuid: manyAccount.Uuid},
			query.Pagination{Limit: 0, Offset: -50},
		)
		if err != nil {
			t.Fatalf("FindByFilter() error = %v", err)
		}
		if len(got) != 50 {
			t.Fatalf("FindByFilter() len = %d, want 50 (default limit)", len(got))
		}

		got, err = repo.FindByFilter(
			ctx,
			query.ExpenseFilter{AccountUuid: manyAccount.Uuid},
			query.Pagination{Limit: 1000, Offset: 0},
		)
		if err != nil {
			t.Fatalf("FindByFilter() error = %v", err)
		}
		if len(got) != 50 {
			t.Fatalf("FindByFilter() len = %d, want 50 (default limit for too large value)", len(got))
		}
	})

	t.Run("supports single-day inclusive range with category filter", func(t *testing.T) {
		sameDateTime := time.Date(2026, time.March, 9, 15, 30, 0, 0, time.UTC)
		otherDateTime := time.Date(2026, time.March, 10, 15, 30, 0, 0, time.UTC)

		inRange := domain.Expense{
			Uuid:         uuid.New(),
			Amount:       500,
			Name:         "same day",
			Description:  strPtr("must be included"),
			AccountUuid:  accountA.Uuid,
			CategoryUuid: &categoryA1.Uuid,
			SpentAt:      sameDateTime,
			CreatedAt:    base,
			UpdatedAt:    base,
		}
		outOfRange := domain.Expense{
			Uuid:         uuid.New(),
			Amount:       600,
			Name:         "other day",
			Description:  strPtr("must be excluded"),
			AccountUuid:  accountA.Uuid,
			CategoryUuid: &categoryA1.Uuid,
			SpentAt:      otherDateTime,
			CreatedAt:    base,
			UpdatedAt:    base,
		}

		for _, e := range []domain.Expense{inRange, outOfRange} {
			e := e
			t.Cleanup(func() { cleanupExpense(t, pool, e.Uuid) })
			if err := repo.Save(ctx, &e); err != nil {
				t.Fatalf("Save(%s) error = %v", e.Name, err)
			}
		}

		got, err := repo.FindByFilter(
			ctx,
			query.ExpenseFilter{
				AccountUuid:  accountA.Uuid,
				CategoryUuid: &categoryA1.Uuid,
				From:         &sameDateTime,
				To:           &sameDateTime,
			},
			query.Pagination{Limit: 10, Offset: 0},
		)
		if err != nil {
			t.Fatalf("FindByFilter() error = %v", err)
		}
		if len(got) != 1 {
			t.Fatalf("FindByFilter() len = %d, want 1", len(got))
		}
		if got[0].Uuid != inRange.Uuid {
			t.Errorf("got[0].Uuid = %v, want %v", got[0].Uuid, inRange.Uuid)
		}
	})

	t.Run("applies offset with deterministic order", func(t *testing.T) {
		got, err := repo.FindByFilter(
			ctx,
			query.ExpenseFilter{AccountUuid: accountA.Uuid},
			query.Pagination{Limit: 1, Offset: 1},
		)
		if err != nil {
			t.Fatalf("FindByFilter() error = %v", err)
		}
		if len(got) != 1 {
			t.Fatalf("FindByFilter() len = %d, want 1", len(got))
		}
		if got[0].Uuid != expenseOldA.Uuid {
			t.Errorf("got[0].Uuid = %v, want %v", got[0].Uuid, expenseOldA.Uuid)
		}
	})
}

func TestExpenseRepository_Delete(t *testing.T) {
	accountRepo, pool := setupTest(t)
	repo := postgres.NewExpenseRepository(pool)
	categoryRepo := postgres.NewExpenseCategoryRepository(pool)
	ctx := context.Background()

	accountA := createTestAccount(t, accountRepo, pool)
	categoryA := createExpenseTestCategory(t, categoryRepo, pool, accountA.Uuid, "DeleteA-"+uuid.NewString())

	t.Run("deletes by expense uuid", func(t *testing.T) {
		now := time.Now().UTC().Truncate(time.Microsecond)
		expense := domain.Expense{
			Uuid:         uuid.New(),
			Amount:       1200,
			Name:         "to delete",
			Description:  strPtr("test"),
			AccountUuid:  accountA.Uuid,
			CategoryUuid: &categoryA.Uuid,
			SpentAt:      now,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := repo.Save(ctx, &expense); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		if err := repo.Delete(ctx, expense.Uuid); err != nil {
			t.Fatalf("Delete() error = %v", err)
		}

		var count int
		err := pool.QueryRow(ctx, "SELECT COUNT(1) FROM expense WHERE uuid = $1", expense.Uuid).Scan(&count)
		if err != nil {
			t.Fatalf("count query error = %v", err)
		}
		if count != 0 {
			t.Fatalf("expense still exists after delete")
		}
	})

	t.Run("deletes expense regardless of account", func(t *testing.T) {
		now := time.Now().UTC().Truncate(time.Microsecond)
		expense := domain.Expense{
			Uuid:         uuid.New(),
			Amount:       999,
			Name:         "must stay",
			Description:  strPtr("wrong account delete attempt"),
			AccountUuid:  accountA.Uuid,
			CategoryUuid: &categoryA.Uuid,
			SpentAt:      now,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		t.Cleanup(func() { cleanupExpense(t, pool, expense.Uuid) })

		if err := repo.Save(ctx, &expense); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		if err := repo.Delete(ctx, expense.Uuid); err != nil {
			t.Fatalf("Delete() error = %v", err)
		}

		var count int
		err := pool.QueryRow(ctx, "SELECT COUNT(1) FROM expense WHERE uuid = $1", expense.Uuid).Scan(&count)
		if err != nil {
			t.Fatalf("count query error = %v", err)
		}
		if count != 0 {
			t.Fatalf("expense count = %d, want 0", count)
		}
	})
}
