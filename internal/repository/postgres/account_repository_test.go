package postgres_test

import (
	"context"
	"errors"
	"github.com/33r01b/expense-tracker/internal/domain"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestAccountRepository_Save(t *testing.T) {
	repo, pool := setupTest(t)
	ctx := context.Background()

	t.Run("saves a new account", func(t *testing.T) {
		account := domain.Account{
			Uuid:         uuid.New(),
			FirstName:    "John",
			LastName:     "Doe",
			Email:        "john.doe+" + uuid.NewString() + "@test.com",
			PasswordHash: "$argon2id$v=19$m=65536,t=3,p=2$c29tZXNhbHQ$hash",
			CreatedAt:    time.Now().UTC().Truncate(time.Microsecond),
			UpdatedAt:    time.Now().UTC().Truncate(time.Microsecond),
		}
		t.Cleanup(func() { cleanupAccount(t, pool, account.Uuid) })

		err := repo.Save(ctx, account)
		if err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		var saved domain.Account
		err = pool.QueryRow(ctx,
			"SELECT uuid, first_name, last_name, email, password_hash, created_at, updated_at FROM account WHERE uuid = $1",
			account.Uuid,
		).Scan(&saved.Uuid, &saved.FirstName, &saved.LastName, &saved.Email, &saved.PasswordHash, &saved.CreatedAt, &saved.UpdatedAt)
		if err != nil {
			t.Fatalf("failed to query saved account: %v", err)
		}

		if saved.Uuid != account.Uuid {
			t.Errorf("Uuid = %v, want %v", saved.Uuid, account.Uuid)
		}
		if saved.FirstName != account.FirstName {
			t.Errorf("FirstName = %q, want %q", saved.FirstName, account.FirstName)
		}
		if saved.LastName != account.LastName {
			t.Errorf("LastName = %q, want %q", saved.LastName, account.LastName)
		}
		if saved.Email != account.Email {
			t.Errorf("Email = %q, want %q", saved.Email, account.Email)
		}
		if saved.PasswordHash != account.PasswordHash {
			t.Errorf("Password = %q, want %q", saved.PasswordHash, account.PasswordHash)
		}
		if !saved.CreatedAt.Equal(account.CreatedAt) {
			t.Errorf("CreatedAt = %v, want %v", saved.CreatedAt, account.CreatedAt)
		}
		if !saved.UpdatedAt.Equal(account.UpdatedAt) {
			t.Errorf("UpdatedAt = %v, want %v", saved.UpdatedAt, account.UpdatedAt)
		}
	})

	t.Run("returns error on duplicate email", func(t *testing.T) {
		email := "duplicate+" + uuid.NewString() + "@test.com"
		now := time.Now().UTC().Truncate(time.Microsecond)

		first := domain.Account{
			Uuid:         uuid.New(),
			FirstName:    "Jane",
			LastName:     "Doe",
			Email:        email,
			PasswordHash: "$argon2id$v=19$m=65536,t=3,p=2$c29tZXNhbHQ$hash",
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		t.Cleanup(func() { cleanupAccount(t, pool, first.Uuid) })

		err := repo.Save(ctx, first)
		if err != nil {
			t.Fatalf("Save() first account error = %v", err)
		}

		second := domain.Account{
			Uuid:         uuid.New(),
			FirstName:    "Another",
			LastName:     "User",
			Email:        email,
			PasswordHash: "$argon2id$v=19$m=65536,t=3,p=2$c29tZXNhbHQ$hash",
			CreatedAt:    now,
			UpdatedAt:    now,
		}

		err = repo.Save(ctx, second)
		if err == nil {
			t.Cleanup(func() { cleanupAccount(t, pool, second.Uuid) })
			t.Fatal("Save() expected error for duplicate email, got nil")
		}

		var alreadyExistsErr domain.AccountAlreadyExistsError
		if !errors.As(err, &alreadyExistsErr) {
			t.Fatalf("Save() error = %T, want %T", err, domain.AccountAlreadyExistsError{})
		}
	})

	t.Run("returns error on duplicate uuid", func(t *testing.T) {
		id := uuid.New()
		now := time.Now().UTC().Truncate(time.Microsecond)

		first := domain.Account{
			Uuid:         id,
			FirstName:    "First",
			LastName:     "User",
			Email:        "first+" + uuid.NewString() + "@test.com",
			PasswordHash: "$argon2id$v=19$m=65536,t=3,p=2$c29tZXNhbHQ$hash",
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		t.Cleanup(func() { cleanupAccount(t, pool, first.Uuid) })

		err := repo.Save(ctx, first)
		if err != nil {
			t.Fatalf("Save() first account error = %v", err)
		}

		second := domain.Account{
			Uuid:         id,
			FirstName:    "Second",
			LastName:     "User",
			Email:        "second+" + uuid.NewString() + "@test.com",
			PasswordHash: "$argon2id$v=19$m=65536,t=3,p=2$c29tZXNhbHQ$hash",
			CreatedAt:    now,
			UpdatedAt:    now,
		}

		err = repo.Save(ctx, second)
		if err == nil {
			t.Fatal("Save() expected error for duplicate uuid, got nil")
		}

		var alreadyExistsErr domain.AccountAlreadyExistsError
		if !errors.As(err, &alreadyExistsErr) {
			t.Fatalf("Save() error = %T, want %T", err, domain.AccountAlreadyExistsError{})
		}
	})
}

func TestAccountRepository_GetByUuid(t *testing.T) {
	repo, pool := setupTest(t)
	ctx := context.Background()

	t.Run("returns saved account by uuid", func(t *testing.T) {
		now := time.Now().UTC().Truncate(time.Microsecond)
		account := domain.Account{
			Uuid:         uuid.New(),
			FirstName:    "John",
			LastName:     "Doe",
			Email:        "get+" + uuid.NewString() + "@test.com",
			PasswordHash: "$argon2id$v=19$m=65536,t=3,p=2$c29tZXNhbHQ$hash",
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		t.Cleanup(func() { cleanupAccount(t, pool, account.Uuid) })

		if err := repo.Save(ctx, account); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		got, err := repo.GetByUuid(ctx, account.Uuid)
		if err != nil {
			t.Fatalf("GetByUuid() error = %v", err)
		}
		if got == nil {
			t.Fatal("GetByUuid() returned nil account")
		}
		if got.Uuid != account.Uuid {
			t.Errorf("Uuid = %v, want %v", got.Uuid, account.Uuid)
		}
		if got.FirstName != account.FirstName {
			t.Errorf("FirstName = %q, want %q", got.FirstName, account.FirstName)
		}
		if got.LastName != account.LastName {
			t.Errorf("LastName = %q, want %q", got.LastName, account.LastName)
		}
		if got.Email != account.Email {
			t.Errorf("Email = %q, want %q", got.Email, account.Email)
		}
		if got.PasswordHash != account.PasswordHash {
			t.Errorf("Password = %q, want %q", got.PasswordHash, account.PasswordHash)
		}
		if !got.CreatedAt.Equal(account.CreatedAt) {
			t.Errorf("CreatedAt = %v, want %v", got.CreatedAt, account.CreatedAt)
		}
		if !got.UpdatedAt.Equal(account.UpdatedAt) {
			t.Errorf("UpdatedAt = %v, want %v", got.UpdatedAt, account.UpdatedAt)
		}
	})

	t.Run("returns account not found error", func(t *testing.T) {
		id := uuid.New()

		got, err := repo.GetByUuid(ctx, id)
		if err == nil {
			t.Fatalf("GetByUuid() error = nil, want not nil; got account = %+v", got)
		}
		if got != nil {
			t.Fatalf("GetByUuid() account = %+v, want nil", got)
		}

		var notFoundErr domain.AccountNotFoundError
		if !errors.As(err, &notFoundErr) {
			t.Fatalf("GetByUuid() error = %T, want %T", err, domain.AccountNotFoundError{})
		}
	})
}

func TestAccountRepository_GetByEmail(t *testing.T) {
	repo, pool := setupTest(t)
	ctx := context.Background()

	t.Run("returns saved account by email", func(t *testing.T) {
		now := time.Now().UTC().Truncate(time.Microsecond)
		account := domain.Account{
			Uuid:         uuid.New(),
			FirstName:    "John",
			LastName:     "Doe",
			Email:        "get-by-email+" + uuid.NewString() + "@test.com",
			PasswordHash: "$argon2id$v=19$m=65536,t=3,p=2$c29tZXNhbHQ$hash",
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		t.Cleanup(func() { cleanupAccount(t, pool, account.Uuid) })

		if err := repo.Save(ctx, account); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		got, err := repo.GetByEmail(ctx, account.Email)
		if err != nil {
			t.Fatalf("GetByEmail() error = %v", err)
		}
		if got == nil {
			t.Fatal("GetByEmail() returned nil account")
		}
		if got.Uuid != account.Uuid {
			t.Errorf("Uuid = %v, want %v", got.Uuid, account.Uuid)
		}
		if got.FirstName != account.FirstName {
			t.Errorf("FirstName = %q, want %q", got.FirstName, account.FirstName)
		}
		if got.LastName != account.LastName {
			t.Errorf("LastName = %q, want %q", got.LastName, account.LastName)
		}
		if got.Email != account.Email {
			t.Errorf("Email = %q, want %q", got.Email, account.Email)
		}
		if got.PasswordHash != account.PasswordHash {
			t.Errorf("Password = %q, want %q", got.PasswordHash, account.PasswordHash)
		}
		if !got.CreatedAt.Equal(account.CreatedAt) {
			t.Errorf("CreatedAt = %v, want %v", got.CreatedAt, account.CreatedAt)
		}
		if !got.UpdatedAt.Equal(account.UpdatedAt) {
			t.Errorf("UpdatedAt = %v, want %v", got.UpdatedAt, account.UpdatedAt)
		}
	})

	t.Run("returns account not found error", func(t *testing.T) {
		email := "missing+" + uuid.NewString() + "@test.com"

		got, err := repo.GetByEmail(ctx, email)
		if err == nil {
			t.Fatalf("GetByEmail() error = nil, want not nil; got account = %+v", got)
		}
		if got != nil {
			t.Fatalf("GetByEmail() account = %+v, want nil", got)
		}

		var notFoundErr domain.AccountNotFoundError
		if !errors.As(err, &notFoundErr) {
			t.Fatalf("GetByEmail() error = %T, want %T", err, domain.AccountNotFoundError{})
		}
	})

	t.Run("finds account by email case-insensitively", func(t *testing.T) {
		now := time.Now().UTC().Truncate(time.Microsecond)
		account := domain.Account{
			Uuid:         uuid.New(),
			FirstName:    "John",
			LastName:     "Doe",
			Email:        "john.case+" + uuid.NewString() + "@test.com",
			PasswordHash: "$argon2id$v=19$m=65536,t=3,p=2$c29tZXNhbHQ$hash",
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		t.Cleanup(func() { cleanupAccount(t, pool, account.Uuid) })

		if err := repo.Save(ctx, account); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		got, err := repo.GetByEmail(ctx, "  "+strings.ToUpper(account.Email)+"  ")
		if err != nil {
			t.Fatalf("GetByEmail() error = %v", err)
		}
		if got == nil {
			t.Fatal("GetByEmail() returned nil account")
		}
		if got.Uuid != account.Uuid {
			t.Fatalf("Uuid = %v, want %v", got.Uuid, account.Uuid)
		}
	})
}
