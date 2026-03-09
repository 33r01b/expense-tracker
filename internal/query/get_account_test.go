package query

import (
	"context"
	"errors"
	"github.com/33r01b/expense-tracker/internal/domain"
	"testing"

	"github.com/google/uuid"
)

type queryAccountRepoMock struct {
	getByUuidFn  func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error)
	getByEmailFn func(ctx context.Context, email string) (*domain.Account, error)
}

func (m *queryAccountRepoMock) GetByUuid(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
	if m.getByUuidFn != nil {
		return m.getByUuidFn(ctx, accountUuid)
	}

	return nil, nil
}

func (m *queryAccountRepoMock) GetByEmail(ctx context.Context, email string) (*domain.Account, error) {
	if m.getByEmailFn != nil {
		return m.getByEmailFn(ctx, email)
	}

	return nil, nil
}

func TestGetAccountByUuid_Execute_Success(t *testing.T) {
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

	repo := &queryAccountRepoMock{
		getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
			gotCtx = ctx
			gotUUID = accountUuid
			return wantAccount, nil
		},
	}

	q := NewGetAccountByUuid(repo)

	gotAccount, err := q.Execute(ctx, id)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if gotAccount == nil {
		t.Fatal("Execute() returned nil account")
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to GetByUuid differs from input ctx")
	}
	if gotUUID != id {
		t.Errorf("uuid passed to GetByUuid = %v, want %v", gotUUID, id)
	}
	if gotAccount != wantAccount {
		t.Errorf("Execute() returned different account pointer")
	}
}

func TestGetAccountByUuid_Execute_RepoError(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	wantErr := domain.NewAccountNotFoundErrorByUuid(id)

	repo := &queryAccountRepoMock{
		getByUuidFn: func(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
			return nil, wantErr
		},
	}

	q := NewGetAccountByUuid(repo)

	gotAccount, err := q.Execute(ctx, id)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
	if gotAccount != nil {
		t.Fatalf("Execute() account = %+v, want nil", gotAccount)
	}
}

func TestGetAccountByEmail_Execute_Success(t *testing.T) {
	ctx := context.Background()
	email := "john.doe@test.com"
	wantAccount := &domain.Account{
		Uuid:         uuid.New(),
		FirstName:    "John",
		LastName:     "Doe",
		Email:        email,
		PasswordHash: "hash",
	}

	var gotCtx context.Context
	var gotEmail string

	repo := &queryAccountRepoMock{
		getByEmailFn: func(ctx context.Context, accountEmail string) (*domain.Account, error) {
			gotCtx = ctx
			gotEmail = accountEmail
			return wantAccount, nil
		},
	}

	q := NewGetAccountByEmail(repo)

	gotAccount, err := q.Execute(ctx, email)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if gotAccount == nil {
		t.Fatal("Execute() returned nil account")
	}
	if gotCtx != ctx {
		t.Errorf("ctx passed to GetByEmail differs from input ctx")
	}
	if gotEmail != email {
		t.Errorf("email passed to GetByEmail = %q, want %q", gotEmail, email)
	}
	if gotAccount != wantAccount {
		t.Errorf("Execute() returned different account pointer")
	}
}

func TestGetAccountByEmail_Execute_RepoError(t *testing.T) {
	ctx := context.Background()
	email := "jane.doe@test.com"
	wantErr := domain.NewAccountNotFoundErrorByEmail(email)

	repo := &queryAccountRepoMock{
		getByEmailFn: func(ctx context.Context, accountEmail string) (*domain.Account, error) {
			return nil, wantErr
		},
	}

	q := NewGetAccountByEmail(repo)

	gotAccount, err := q.Execute(ctx, email)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
	if gotAccount != nil {
		t.Fatalf("Execute() account = %+v, want nil", gotAccount)
	}
}
