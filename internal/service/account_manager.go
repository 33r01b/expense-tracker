package service

import (
	"33r01b/expense-tracker/internal/domain"
	"33r01b/expense-tracker/internal/security"
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
)

type AccountManager struct {
	accountRepo     AccountRepository
	securityManager *security.Manager
}

type AccountRepository interface {
	Save(ctx context.Context, a domain.Account) error
	GetByUuid(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error)
	GetByEmail(ctx context.Context, email string) (*domain.Account, error)
}

type CreateAccountInput struct {
	FirstName string
	LastName  string
	Email     string
	Password  string
}

func NewAccountManager(accountRepo AccountRepository, securityManager *security.Manager) *AccountManager {
	return &AccountManager{
		accountRepo:     accountRepo,
		securityManager: securityManager,
	}
}

func (am *AccountManager) Create(ctx context.Context, in CreateAccountInput) (*domain.Account, error) {
	passwordHash, err := am.securityManager.HashPassword(in.Password)
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to hash account password: %v", err))
		return nil, err
	}

	a, err := domain.NewAccount(in.FirstName, in.LastName, in.Email, passwordHash)
	if err != nil {
		return nil, err
	}

	err = am.accountRepo.Save(ctx, *a)
	if err != nil {
		return nil, err
	}

	return a, nil
}

func (am *AccountManager) GetByUuid(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
	return am.accountRepo.GetByUuid(ctx, accountUuid)
}

func (am *AccountManager) GetByEmail(ctx context.Context, accountEmail string) (*domain.Account, error) {
	return am.accountRepo.GetByEmail(ctx, accountEmail)
}
