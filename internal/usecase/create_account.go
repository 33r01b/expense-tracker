package usecase

import (
	"context"
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/logger"
	"github.com/33r01b/expense-tracker/internal/security"
	"log/slog"
)

type CreateAccountInput struct {
	FirstName string
	LastName  string
	Email     string
	Password  string
}

type CreateAccount struct {
	accountWriter   AccountWriter
	securityManager *security.Manager
}

func NewCreateAccount(accountWriter AccountWriter, securityManager *security.Manager) *CreateAccount {
	return &CreateAccount{
		accountWriter:   accountWriter,
		securityManager: securityManager,
	}
}

func (u CreateAccount) Execute(ctx context.Context, in CreateAccountInput) (*domain.Account, error) {
	log := logger.FromContext(ctx)

	passwordHash, err := u.securityManager.HashPassword(in.Password)
	if err != nil {
		log.ErrorContext(ctx, "failed to hash account password", slog.String("error", err.Error()))
		return nil, err
	}

	a, err := domain.NewAccount(in.FirstName, in.LastName, in.Email, passwordHash)
	if err != nil {
		return nil, err
	}

	err = u.accountWriter.Save(ctx, *a)
	if err != nil {
		return nil, err
	}

	return a, nil
}
