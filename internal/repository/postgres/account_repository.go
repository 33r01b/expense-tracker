package postgres

import (
	"context"
	"errors"
	"github.com/33r01b/expense-tracker/internal/domain"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AccountRepository struct {
	conn *pgxpool.Pool
}

func NewAccountRepository(conn *pgxpool.Pool) *AccountRepository {
	return &AccountRepository{conn: conn}
}

func (r *AccountRepository) Save(ctx context.Context, a domain.Account) error {
	const q = `
		INSERT INTO account (uuid, first_name, last_name, email, password_hash, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.conn.Exec(
		ctx,
		q,
		a.Uuid,
		a.FirstName,
		a.LastName,
		a.Email,
		a.PasswordHash,
		a.CreatedAt,
		a.UpdatedAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.NewAccountAlreadyExistsErrorByEmail(a.Email)
		}

		return err
	}

	return nil
}

func (r *AccountRepository) GetByUuid(ctx context.Context, accountUuid uuid.UUID) (*domain.Account, error) {
	const q = `
		SELECT uuid, first_name, last_name, email, password_hash, created_at, updated_at
		FROM account
		WHERE uuid = $1
	`
	var a domain.Account

	err := r.conn.QueryRow(ctx, q, accountUuid).Scan(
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
			return nil, domain.NewAccountNotFoundErrorByUuid(accountUuid)
		}

		return nil, err
	}

	return &a, nil
}

func (r *AccountRepository) GetByEmail(ctx context.Context, email string) (*domain.Account, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	const q = `
		SELECT uuid, first_name, last_name, email, password_hash, created_at, updated_at
		FROM account
		WHERE email = $1
	`
	var a domain.Account

	err := r.conn.QueryRow(ctx, q, email).Scan(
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
