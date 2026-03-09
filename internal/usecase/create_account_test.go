package usecase

import (
	"context"
	"errors"
	"github.com/33r01b/expense-tracker/internal/config"
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/security"
	"testing"
)

type createAccountRepoMock struct {
	saveFn func(ctx context.Context, a domain.Account) error
}

func (m *createAccountRepoMock) Save(ctx context.Context, a domain.Account) error {
	if m.saveFn != nil {
		return m.saveFn(ctx, a)
	}
	return nil
}

func newTestCreateAccount(repo *createAccountRepoMock) *CreateAccount {
	sm := security.NewManager(&config.SecurityConfig{
		JWTSecretKey: "test-secret",
	})
	return NewCreateAccount(repo, sm)
}

func TestCreateAccount_Handle_Success(t *testing.T) {
	ctx := context.Background()
	in := CreateAccountInput{
		FirstName: "John",
		LastName:  "Doe",
		Email:     "john.doe@test.com",
		Password:  "password123",
	}

	var gotCtx context.Context
	var gotAccount domain.Account
	var saveCalled bool

	repo := &createAccountRepoMock{
		saveFn: func(ctx context.Context, a domain.Account) error {
			gotCtx = ctx
			gotAccount = a
			saveCalled = true
			return nil
		},
	}

	uc := newTestCreateAccount(repo)

	account, err := uc.Execute(ctx, in)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if account == nil {
		t.Fatal("Execute() returned nil account")
	}
	if !saveCalled {
		t.Fatal("accountWriter.Save was not called")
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
	if account.PasswordHash == in.Password {
		t.Fatal("PasswordHash should be hashed, got plain password")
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
	if gotAccount.PasswordHash == in.Password {
		t.Fatal("saved PasswordHash should be hashed, got plain password")
	}
}

func TestCreateAccount_Handle_RepoError(t *testing.T) {
	ctx := context.Background()
	in := CreateAccountInput{
		FirstName: "Jane",
		LastName:  "Doe",
		Email:     "jane.doe@test.com",
		Password:  "password123",
	}
	wantErr := errors.New("save failed")

	repo := &createAccountRepoMock{
		saveFn: func(ctx context.Context, a domain.Account) error {
			return wantErr
		},
	}

	uc := newTestCreateAccount(repo)

	account, err := uc.Execute(ctx, in)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
	if account != nil {
		t.Fatalf("Execute() account = %+v, want nil", account)
	}
}

func TestCreateAccount_Handle_InvalidInput(t *testing.T) {
	ctx := context.Background()
	in := CreateAccountInput{
		FirstName: "",
		LastName:  "Doe",
		Email:     "john.doe@test.com",
		Password:  "password123",
	}

	saveCalled := false
	repo := &createAccountRepoMock{
		saveFn: func(ctx context.Context, a domain.Account) error {
			saveCalled = true
			return nil
		},
	}

	uc := newTestCreateAccount(repo)

	account, err := uc.Execute(ctx, in)
	if !errors.Is(err, domain.ErrAccountFirstNameRequired) {
		t.Fatalf("Execute() error = %v, want %v", err, domain.ErrAccountFirstNameRequired)
	}
	if account != nil {
		t.Fatalf("Execute() account = %+v, want nil", account)
	}
	if saveCalled {
		t.Fatal("accountWriter.Save was called for invalid input")
	}
}
