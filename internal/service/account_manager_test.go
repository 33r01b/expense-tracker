package service

import (
	"33r01b/expense-tracker/internal/domain"
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type accountRepoMock struct {
	saveFn       func(ctx context.Context, a domain.Account) error
	getByUuidFn  func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error)
	getByEmailFn func(ctx context.Context, email string) (*domain.Account, error)
}

func (m *accountRepoMock) Save(ctx context.Context, a domain.Account) error {
	if m.saveFn != nil {
		return m.saveFn(ctx, a)
	}
	return nil
}

func (m *accountRepoMock) GetByUuid(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, accountUuid)
	}

	return nil, nil
}

func (m *accountRepoMock) GetByEmail(ctx context.Context, email string) (*domain.Account, error) {
	if m.getByEmailFn != nil {
		return m.getByEmailFn(ctx, email)
	}

	return nil, nil
}

func TestAccountManager_CreateAccount_Success(t *testing.T) {
	ctx := context.Background()
	in := CreateAccountInput{
		FirstName:    "John",
		LastName:     "Doe",
		Email:        "john.doe@test.com",
		PasswordHash: "hash",
	}

	var gotCtx context.Context
	var gotAccount domain.Account
	var saveCalled bool

	repo := &accountRepoMock{
		saveFn: func(ctx context.Context, a domain.Account) error {
			gotCtx = ctx
			gotAccount = a
			saveCalled = true
			return nil
		},
	}

	am := NewAccountManager(repo)

	account, err := am.Create(ctx, in)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if account == nil {
		t.Fatal("Create() returned nil account")
	}
	if !saveCalled {
		t.Fatal("repo.Save was not called")
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to Save differs from input ctx")
	}
	if account.FirstName != in.FirstName {
		t.Errorf("FirstName = %q, want %q", account.FirstName, in.FirstName)
	}
	if account.LastName != in.LastName {
		t.Errorf("LastName = %q, want %q", account.LastName, in.LastName)
	}
	if account.Email != in.Email {
		t.Errorf("Email = %q, want %q", account.Email, in.Email)
	}
	if account.PasswordHash == "" {
		t.Fatal("PasswordHash is empty")
	}
	if gotAccount.FirstName != in.FirstName {
		t.Errorf("saved FirstName = %q, want %q", gotAccount.FirstName, in.FirstName)
	}
	if gotAccount.LastName != in.LastName {
		t.Errorf("saved LastName = %q, want %q", gotAccount.LastName, in.LastName)
	}
	if gotAccount.Email != in.Email {
		t.Errorf("saved Email = %q, want %q", gotAccount.Email, in.Email)
	}
	if gotAccount.PasswordHash != in.PasswordHash {
		t.Errorf("saved PasswordHash = %q, want %q", gotAccount.PasswordHash, in.PasswordHash)
	}
}

func TestAccountManager_CreateAccount_RepoError(t *testing.T) {
	ctx := context.Background()
	in := CreateAccountInput{
		FirstName:    "Jane",
		LastName:     "Doe",
		Email:        "jane.doe@test.com",
		PasswordHash: "password123",
	}
	wantErr := errors.New("save failed")

	repo := &accountRepoMock{
		saveFn: func(ctx context.Context, a domain.Account) error {
			return wantErr
		},
	}

	am := NewAccountManager(repo)

	account, err := am.Create(ctx, in)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Create() error = %v, want %v", err, wantErr)
	}
	if account != nil {
		t.Fatalf("Create() account = %+v, want nil", account)
	}
}

func TestAccountManager_CreateAccount_InvalidInput(t *testing.T) {
	ctx := context.Background()
	in := CreateAccountInput{
		FirstName:    "",
		LastName:     "Doe",
		Email:        "john.doe@test.com",
		PasswordHash: "hash",
	}

	saveCalled := false
	repo := &accountRepoMock{
		saveFn: func(ctx context.Context, a domain.Account) error {
			saveCalled = true
			return nil
		},
	}

	am := NewAccountManager(repo)

	account, err := am.Create(ctx, in)
	if !errors.Is(err, domain.ErrAccountFirstNameRequired) {
		t.Fatalf("Create() error = %v, want %v", err, domain.ErrAccountFirstNameRequired)
	}
	if account != nil {
		t.Fatalf("Create() account = %+v, want nil", account)
	}
	if saveCalled {
		t.Fatal("repo.Save was called for invalid input")
	}
}

func TestAccountManager_GetByUuid_Success(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	wantAccount := &domain.Account{
		Uuid:         id,
		FirstName:    "John",
		LastName:     "Doe",
		Email:        "john.doe@test.com",
		PasswordHash: "hash",
	}

	var gotCtx context.Context
	var gotUUID uuid.UUID

	repo := &accountRepoMock{
		getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
			gotCtx = ctx
			gotUUID = accountUuid
			return wantAccount, nil
		},
	}

	am := NewAccountManager(repo)

	gotAccount, err := am.GetByUuid(ctx, id)
	if err != nil {
		t.Fatalf("GetByUuid() error = %v", err)
	}
	if gotAccount == nil {
		t.Fatal("GetByUuid() returned nil account")
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to GetByUuid differs from input ctx")
	}
	if gotUUID != id {
		t.Errorf("uuid passed to GetByUuid = %v, want %v", gotUUID, id)
	}
	if gotAccount != wantAccount {
		t.Errorf("GetByUuid() returned different account pointer")
	}
}

func TestAccountManager_GetByUuid_RepoError(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	wantErr := domain.NewAccountNotFoundErrorByUuid(id)

	repo := &accountRepoMock{
		getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
			return nil, wantErr
		},
	}

	am := NewAccountManager(repo)

	gotAccount, err := am.GetByUuid(ctx, id)
	if !errors.Is(err, wantErr) {
		t.Fatalf("GetByUuid() error = %v, want %v", err, wantErr)
	}
	if gotAccount != nil {
		t.Fatalf("GetByUuid() account = %+v, want nil", gotAccount)
	}
}
