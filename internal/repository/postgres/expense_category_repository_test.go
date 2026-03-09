package postgres_test

import (
	"context"
	"errors"
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/repository/postgres"
	"testing"
	"time"

	"github.com/google/uuid"
)

func categoryDescEqual(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func TestExpenseCategoryRepository_Save(t *testing.T) {
	accountRepo, pool := setupTest(t)
	repo := postgres.NewExpenseCategoryRepository(pool)
	ctx := context.Background()

	account := createTestAccount(t, accountRepo, pool)

	t.Run("saves a new expense category", func(t *testing.T) {
		now := time.Now().UTC().Truncate(time.Microsecond)
		category := domain.ExpenseCategory{
			Uuid:        uuid.New(),
			Name:        "Food",
			Description: strPtr("Everyday meals"),
			AccountUuid: account.Uuid,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		t.Cleanup(func() { cleanupExpenseCategory(t, pool, category.Uuid) })

		if err := repo.Save(ctx, &category); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		var saved domain.ExpenseCategory
		err := pool.QueryRow(ctx,
			"SELECT uuid, name, description, account_uuid, created_at, updated_at FROM expense_category WHERE uuid = $1",
			category.Uuid,
		).Scan(&saved.Uuid, &saved.Name, &saved.Description, &saved.AccountUuid, &saved.CreatedAt, &saved.UpdatedAt)
		if err != nil {
			t.Fatalf("failed to query saved category: %v", err)
		}

		if saved.Uuid != category.Uuid {
			t.Errorf("Uuid = %v, want %v", saved.Uuid, category.Uuid)
		}
		if saved.Name != category.Name {
			t.Errorf("Name = %q, want %q", saved.Name, category.Name)
		}
		if !categoryDescEqual(saved.Description, category.Description) {
			t.Errorf("Description = %v, want %v", saved.Description, category.Description)
		}
		if saved.AccountUuid != category.AccountUuid {
			t.Errorf("AccountUuid = %v, want %v", saved.AccountUuid, category.AccountUuid)
		}
	})

	t.Run("returns error on duplicate name for same account", func(t *testing.T) {
		now := time.Now().UTC().Truncate(time.Microsecond)
		name := "Transport-" + uuid.NewString()

		first := domain.ExpenseCategory{
			Uuid:        uuid.New(),
			Name:        name,
			Description: strPtr("First"),
			AccountUuid: account.Uuid,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		t.Cleanup(func() { cleanupExpenseCategory(t, pool, first.Uuid) })

		if err := repo.Save(ctx, &first); err != nil {
			t.Fatalf("Save() first category error = %v", err)
		}

		second := domain.ExpenseCategory{
			Uuid:        uuid.New(),
			Name:        name,
			Description: strPtr("Second"),
			AccountUuid: account.Uuid,
			CreatedAt:   now,
			UpdatedAt:   now,
		}

		err := repo.Save(ctx, &second)
		if err == nil {
			t.Cleanup(func() { cleanupExpenseCategory(t, pool, second.Uuid) })
			t.Fatal("Save() expected error for duplicate category name in same account, got nil")
		}

		var alreadyExistsErr domain.ExpenseCategoryAlreadyExistsError
		if !errors.As(err, &alreadyExistsErr) {
			t.Fatalf("Save() error = %T, want %T", err, domain.ExpenseCategoryAlreadyExistsError{})
		}
	})
}

func TestExpenseCategoryRepository_GetByUuid(t *testing.T) {
	accountRepo, pool := setupTest(t)
	repo := postgres.NewExpenseCategoryRepository(pool)
	ctx := context.Background()

	account := createTestAccount(t, accountRepo, pool)

	t.Run("returns saved category by uuid", func(t *testing.T) {
		now := time.Now().UTC().Truncate(time.Microsecond)
		category := domain.ExpenseCategory{
			Uuid:        uuid.New(),
			Name:        "Subscriptions",
			Description: strPtr("Streaming services"),
			AccountUuid: account.Uuid,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		t.Cleanup(func() { cleanupExpenseCategory(t, pool, category.Uuid) })

		if err := repo.Save(ctx, &category); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		got, err := repo.GetByUuid(ctx, category.Uuid)
		if err != nil {
			t.Fatalf("GetByUuid() error = %v", err)
		}
		if got == nil {
			t.Fatal("GetByUuid() returned nil category")
		}
		if got.Uuid != category.Uuid {
			t.Errorf("Uuid = %v, want %v", got.Uuid, category.Uuid)
		}
		if got.Name != category.Name {
			t.Errorf("Name = %q, want %q", got.Name, category.Name)
		}
		if !categoryDescEqual(got.Description, category.Description) {
			t.Errorf("Description = %v, want %v", got.Description, category.Description)
		}
		if got.AccountUuid != category.AccountUuid {
			t.Errorf("AccountUuid = %v, want %v", got.AccountUuid, category.AccountUuid)
		}
	})

	t.Run("returns not found error", func(t *testing.T) {
		id := uuid.New()

		got, err := repo.GetByUuid(ctx, id)
		if err == nil {
			t.Fatalf("GetByUuid() error = nil, want not nil; got category = %+v", got)
		}
		if got != nil {
			t.Fatalf("GetByUuid() category = %+v, want nil", got)
		}

		var notFoundErr domain.ExpenseCategoryNotFoundError
		if !errors.As(err, &notFoundErr) {
			t.Fatalf("GetByUuid() error = %T, want %T", err, domain.ExpenseCategoryNotFoundError{})
		}
	})
}

func TestExpenseCategoryRepository_Update(t *testing.T) {
	accountRepo, pool := setupTest(t)
	repo := postgres.NewExpenseCategoryRepository(pool)
	ctx := context.Background()

	account := createTestAccount(t, accountRepo, pool)

	t.Run("updates existing category", func(t *testing.T) {
		now := time.Now().UTC().Truncate(time.Microsecond)
		category := domain.ExpenseCategory{
			Uuid:        uuid.New(),
			Name:        "Old",
			Description: strPtr("Old description"),
			AccountUuid: account.Uuid,
			CreatedAt:   now.Add(-1 * time.Hour),
			UpdatedAt:   now.Add(-1 * time.Hour),
		}
		t.Cleanup(func() { cleanupExpenseCategory(t, pool, category.Uuid) })

		if err := repo.Save(ctx, &category); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		category.Name = "New"
		category.Description = strPtr("New description")
		category.UpdatedAt = time.Now().UTC().Truncate(time.Microsecond)

		if err := repo.Update(ctx, &category); err != nil {
			t.Fatalf("Update() error = %v", err)
		}

		got, err := repo.GetByUuid(ctx, category.Uuid)
		if err != nil {
			t.Fatalf("GetByUuid() error = %v", err)
		}
		if got.Name != category.Name {
			t.Errorf("Name = %q, want %q", got.Name, category.Name)
		}
		if !categoryDescEqual(got.Description, category.Description) {
			t.Errorf("Description = %v, want %v", got.Description, category.Description)
		}
		if !got.UpdatedAt.Equal(category.UpdatedAt) {
			t.Errorf("UpdatedAt = %v, want %v", got.UpdatedAt, category.UpdatedAt)
		}
	})

	t.Run("returns error when context is canceled", func(t *testing.T) {
		cancelCtx, cancel := context.WithCancel(context.Background())
		cancel()

		err := repo.Update(cancelCtx, &domain.ExpenseCategory{
			Uuid:        uuid.New(),
			Name:        "Name",
			Description: strPtr("Description"),
			UpdatedAt:   time.Now().UTC().Truncate(time.Microsecond),
		})
		if err == nil {
			t.Fatal("Update() error = nil, want context canceled")
		}
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Update() error = %v, want %v", err, context.Canceled)
		}
	})

	t.Run("does nothing when category does not exist", func(t *testing.T) {
		err := repo.Update(ctx, &domain.ExpenseCategory{
			Uuid:        uuid.New(),
			Name:        "Name",
			Description: strPtr("Description"),
			UpdatedAt:   time.Now().UTC().Truncate(time.Microsecond),
		})
		if err != nil {
			t.Fatalf("Update() error = %v, want nil", err)
		}
	})
}

func TestExpenseCategoryRepository_FindByAccount(t *testing.T) {
	accountRepo, pool := setupTest(t)
	repo := postgres.NewExpenseCategoryRepository(pool)
	ctx := context.Background()

	accountA := createTestAccount(t, accountRepo, pool)
	accountB := createTestAccount(t, accountRepo, pool)

	t.Run("returns account categories ordered by created_at desc", func(t *testing.T) {
		base := time.Now().UTC().Truncate(time.Microsecond)
		older := domain.ExpenseCategory{
			Uuid:        uuid.New(),
			Name:        "Older",
			Description: strPtr("older row"),
			AccountUuid: accountA.Uuid,
			CreatedAt:   base.Add(-2 * time.Hour),
			UpdatedAt:   base.Add(-2 * time.Hour),
		}
		newer := domain.ExpenseCategory{
			Uuid:        uuid.New(),
			Name:        "Newer",
			Description: strPtr("newer row"),
			AccountUuid: accountA.Uuid,
			CreatedAt:   base.Add(-1 * time.Hour),
			UpdatedAt:   base.Add(-1 * time.Hour),
		}
		otherAccount := domain.ExpenseCategory{
			Uuid:        uuid.New(),
			Name:        "Other account",
			Description: strPtr("must not appear"),
			AccountUuid: accountB.Uuid,
			CreatedAt:   base,
			UpdatedAt:   base,
		}
		t.Cleanup(func() { cleanupExpenseCategory(t, pool, older.Uuid) })
		t.Cleanup(func() { cleanupExpenseCategory(t, pool, newer.Uuid) })
		t.Cleanup(func() { cleanupExpenseCategory(t, pool, otherAccount.Uuid) })

		if err := repo.Save(ctx, &older); err != nil {
			t.Fatalf("Save() older error = %v", err)
		}
		if err := repo.Save(ctx, &newer); err != nil {
			t.Fatalf("Save() newer error = %v", err)
		}
		if err := repo.Save(ctx, &otherAccount); err != nil {
			t.Fatalf("Save() other account error = %v", err)
		}

		got, err := repo.FindByAccount(ctx, accountA.Uuid)
		if err != nil {
			t.Fatalf("FindByAccount() error = %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("FindByAccount() len = %d, want 2", len(got))
		}
		if got[0].Uuid != newer.Uuid {
			t.Errorf("got[0].Uuid = %v, want %v", got[0].Uuid, newer.Uuid)
		}
		if got[1].Uuid != older.Uuid {
			t.Errorf("got[1].Uuid = %v, want %v", got[1].Uuid, older.Uuid)
		}
		if !categoryDescEqual(got[0].Description, newer.Description) {
			t.Errorf("got[0].Description = %v, want %v", got[0].Description, newer.Description)
		}
		if !categoryDescEqual(got[1].Description, older.Description) {
			t.Errorf("got[1].Description = %v, want %v", got[1].Description, older.Description)
		}
	})

	t.Run("returns empty list for account without categories", func(t *testing.T) {
		got, err := repo.FindByAccount(ctx, uuid.New())
		if err != nil {
			t.Fatalf("FindByAccount() error = %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("FindByAccount() len = %d, want 0", len(got))
		}
	})
}

func TestExpenseCategoryRepository_Delete(t *testing.T) {
	accountRepo, pool := setupTest(t)
	repo := postgres.NewExpenseCategoryRepository(pool)
	ctx := context.Background()

	accountA := createTestAccount(t, accountRepo, pool)

	t.Run("deletes category by category uuid", func(t *testing.T) {
		now := time.Now().UTC().Truncate(time.Microsecond)
		category := domain.ExpenseCategory{
			Uuid:        uuid.New(),
			Name:        "To delete",
			Description: strPtr("will be deleted"),
			AccountUuid: accountA.Uuid,
			CreatedAt:   now,
			UpdatedAt:   now,
		}

		if err := repo.Save(ctx, &category); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		if err := repo.Delete(ctx, category.Uuid); err != nil {
			t.Fatalf("Delete() error = %v", err)
		}

		_, err := repo.GetByUuid(ctx, category.Uuid)
		var notFoundErr domain.ExpenseCategoryNotFoundError
		if !errors.As(err, &notFoundErr) {
			t.Fatalf("GetByUuid() error = %v, want ExpenseCategoryNotFoundError", err)
		}
	})

	t.Run("deletes category regardless of account", func(t *testing.T) {
		now := time.Now().UTC().Truncate(time.Microsecond)
		category := domain.ExpenseCategory{
			Uuid:        uuid.New(),
			Name:        "Protected",
			Description: strPtr("must stay"),
			AccountUuid: accountA.Uuid,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		t.Cleanup(func() { cleanupExpenseCategory(t, pool, category.Uuid) })

		if err := repo.Save(ctx, &category); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		if err := repo.Delete(ctx, category.Uuid); err != nil {
			t.Fatalf("Delete() error = %v", err)
		}

		_, err := repo.GetByUuid(ctx, category.Uuid)
		var notFoundErr domain.ExpenseCategoryNotFoundError
		if !errors.As(err, &notFoundErr) {
			t.Fatalf("GetByUuid() error = %v, want ExpenseCategoryNotFoundError", err)
		}
	})

	t.Run("returns error when context is canceled", func(t *testing.T) {
		cancelCtx, cancel := context.WithCancel(context.Background())
		cancel()

		err := repo.Delete(cancelCtx, uuid.New())
		if err == nil {
			t.Fatal("Delete() error = nil, want context canceled")
		}
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Delete() error = %v, want %v", err, context.Canceled)
		}
	})

	t.Run("does nothing when category does not exist", func(t *testing.T) {
		err := repo.Delete(ctx, uuid.New())
		if err != nil {
			t.Fatalf("Delete() error = %v, want nil", err)
		}
	})
}
