package query

import (
	"context"
	"github.com/33r01b/expense-tracker/internal/domain"

	"github.com/google/uuid"
)

type GetAccountByUuid struct {
	accountRepo AccountReader
}

type GetAccountByEmail struct {
	accountRepo AccountReader
}

func NewGetAccountByUuid(accountRepo AccountReader) *GetAccountByUuid {
	return &GetAccountByUuid{accountRepo: accountRepo}
}

func NewGetAccountByEmail(accountRepo AccountReader) *GetAccountByEmail {
	return &GetAccountByEmail{accountRepo: accountRepo}
}

func (q *GetAccountByUuid) Execute(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
	return q.accountRepo.GetByUuid(ctx, accountUuid)
}

func (q *GetAccountByEmail) Execute(ctx context.Context, accountEmail string) (*domain.Account, error) {
	return q.accountRepo.GetByEmail(ctx, accountEmail)
}
