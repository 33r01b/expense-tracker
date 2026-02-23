package postgres

import (
	"33r01b/expense-tracker/internal/domain"
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AccountRepository struct {
	conn *pgxpool.Pool
}

func NewAccountRepository(conn *pgxpool.Pool) *AccountRepository {
	return &AccountRepository{conn: conn}
}

func (r *AccountRepository) Save(ctx context.Context, a *domain.Account) error {
	_, err := r.conn.Exec(
		ctx,
		`
			INSERT INTO account (uuid, first_name, last_name, email, password_hash, created_at, updated_at) 
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`,
		a.Uuid,
		a.FirstName,
		a.LastName,
		a.Email,
		a.PasswordHash,
		a.CreatedAt,
		a.UpdatedAt,
	)

	if err != nil {
		return err
	}

	return nil
}
