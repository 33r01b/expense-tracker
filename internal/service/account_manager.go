package service

import (
	"33r01b/expense-tracker/internal/domain"
	"33r01b/expense-tracker/internal/security/password"
	"context"
	"time"

	"github.com/google/uuid"
)

type AccountRepositoryInterface interface {
	Save(ctx context.Context, a *domain.Account) error
	Get(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error)
}

type AccountManager struct {
	repo AccountRepositoryInterface
}

func NewAccountManager(repo AccountRepositoryInterface) *AccountManager {
	return &AccountManager{
		repo: repo,
	}
}

type CreateAccountInput struct {
	FirstName     string
	LastName      string
	Email         string
	PlainPassword string
}

func (am *AccountManager) CreateAccount(ctx context.Context, in CreateAccountInput) (*domain.Account, error) {
	passwordHash, err := password.Hash(in.PlainPassword)
	if err != nil {
		return nil, err
	}

	a := &domain.Account{
		Uuid:         uuid.UUID{},
		FirstName:    in.FirstName,
		LastName:     in.LastName,
		Email:        in.Email,
		PasswordHash: passwordHash,
		CreatedAt:    time.Time{},
		UpdatedAt:    time.Time{},
	}

	err = am.repo.Save(ctx, a)
	if err != nil {
		return nil, err
	}

	return a, nil
}

func (am *AccountManager) GetByUuid(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
	return am.repo.Get(ctx, accountUuid)
}
