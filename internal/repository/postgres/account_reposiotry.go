package postgres

import (
	"33r01b/expense-tracker/internal/domain"
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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

func (r *AccountRepository) GetByUuid(ctx context.Context, uuid uuid.UUID) (*domain.Account, error) {
	var a domain.Account

	err := r.conn.QueryRow(
		ctx,
		`
			SELECT uuid, first_name, last_name, email, password_hash, created_at, updated_at
			FROM account
			WHERE uuid = $1
		`,
		uuid,
	).Scan(
		&a.Uuid,
		&a.FirstName,
		&a.LastName,
		&a.Email,
		&a.PasswordHash,
		&a.CreatedAt,
		&a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewAccountNotFoundErrorByUuid(uuid)
		}

		return nil, err
	}

	return &a, nil
}

func (r *AccountRepository) GetByEmail(ctx context.Context, email string) (*domain.Account, error) {
	var a domain.Account

	err := r.conn.QueryRow(
		ctx,
		`
			SELECT uuid, first_name, last_name, email, password_hash, created_at, updated_at
			FROM account
			WHERE email = $1
		`,
		email,
	).Scan(
		&a.Uuid,
		&a.FirstName,
		&a.LastName,
		&a.Email,
		&a.PasswordHash,
		&a.CreatedAt,
		&a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewAccountNotFoundErrorByEmail(email)
		}

		return nil, err
	}

	return &a, nil
}
