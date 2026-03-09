package postgres_test

import (
	"context"
	"github.com/33r01b/expense-tracker/internal/bootstrap"
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/platform/db"
	"github.com/33r01b/expense-tracker/internal/repository/postgres"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func projectRoot() string {
	_, f, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(f), "..", "..", "..")
}

func setupTest(t *testing.T) (*postgres.AccountRepository, *pgxpool.Pool) {
	t.Helper()

	t.Setenv("CONFIG_PATH", filepath.Join(projectRoot(), "test.env"))

	cfg, err := bootstrap.Bootstrap()
	if err != nil {
		t.Fatalf("failed to bootstrap: %v", err)
	}

	ctx := context.Background()
	pool, err := db.NewPostgresConnection(ctx, &cfg.DB)
	if err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	return postgres.NewAccountRepository(pool), pool
}

func cleanupAccount(t *testing.T, pool *pgxpool.Pool, id uuid.UUID) {
	t.Helper()
	_, err := pool.Exec(context.Background(), "DELETE FROM account WHERE uuid = $1", id)
	if err != nil {
		t.Fatalf("failed to cleanup account: %v", err)
	}
}

func cleanupExpenseCategory(t *testing.T, pool *pgxpool.Pool, id uuid.UUID) {
	t.Helper()
	_, err := pool.Exec(context.Background(), "DELETE FROM expense_category WHERE uuid = $1", id)
	if err != nil {
		t.Fatalf("failed to cleanup expense category: %v", err)
	}
}

func createTestAccount(t *testing.T, repo *postgres.AccountRepository, pool *pgxpool.Pool) domain.Account {
	t.Helper()

	now := time.Now().UTC().Truncate(time.Microsecond)
	a := domain.Account{
		Uuid:         uuid.New(),
		FirstName:    "Category",
		LastName:     "Owner",
		Email:        "category-owner+" + uuid.NewString() + "@test.com",
		PasswordHash: "$argon2id$v=19$m=65536,t=3,p=2$c29tZXNhbHQ$hash",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := repo.Save(context.Background(), a); err != nil {
		t.Fatalf("failed to create test account: %v", err)
	}
	t.Cleanup(func() { cleanupAccount(t, pool, a.Uuid) })

	return a
}
