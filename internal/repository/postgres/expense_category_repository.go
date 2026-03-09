package postgres

import (
	"context"
	"errors"
	"fmt"
	"github.com/33r01b/expense-tracker/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ExpenseCategoryRepository struct {
	conn *pgxpool.Pool
}

func NewExpenseCategoryRepository(conn *pgxpool.Pool) *ExpenseCategoryRepository {
	return &ExpenseCategoryRepository{conn: conn}
}

func (r *ExpenseCategoryRepository) Save(ctx context.Context, c *domain.ExpenseCategory) error {
	const q = `
		INSERT INTO expense_category (uuid, name, description, account_uuid, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.conn.Exec(
		ctx,
		q,
		c.Uuid,
		c.Name,
		c.Description,
		c.AccountUuid,
		c.CreatedAt,
		c.UpdatedAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.NewExpenseCategoryAlreadyExistsErrorByName(c.Name)
		}

		return err
	}

	return nil
}

func (r *ExpenseCategoryRepository) Update(ctx context.Context, c *domain.ExpenseCategory) error {
	const q = `
		UPDATE expense_category
		SET name = $1, description = $2, updated_at = $3
		WHERE uuid = $4
	`
	_, err := r.conn.Exec(
		ctx,
		q,
		c.Name,
		c.Description,
		c.UpdatedAt,
		c.Uuid,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.NewExpenseCategoryAlreadyExistsErrorByName(c.Name)
		}

		return err
	}

	return nil
}

func (r *ExpenseCategoryRepository) GetByUuid(
	ctx context.Context,
	categoryUuid uuid.UUID,
) (*domain.ExpenseCategory, error) {
	const q = `
		SELECT uuid, name, description, account_uuid, created_at, updated_at
		FROM expense_category
		WHERE uuid = $1
	`

	var c domain.ExpenseCategory

	err := r.conn.QueryRow(ctx, q, categoryUuid).Scan(
		&c.Uuid,
		&c.Name,
		&c.Description,
		&c.AccountUuid,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewExpenseCategoryNotFoundErrorByUuid(categoryUuid)
		}

		return nil, err
	}

	return &c, nil
}

func (r *ExpenseCategoryRepository) FindByAccount(
	ctx context.Context,
	accountUuid uuid.UUID,
) ([]domain.ExpenseCategory, error) {
	const q = `
		SELECT uuid, name, description, account_uuid, created_at, updated_at
		FROM expense_category
		WHERE account_uuid = $1
		ORDER BY created_at DESC
	`

	rows, err := r.conn.Query(ctx, q, accountUuid)
	if err != nil {
		return nil, fmt.Errorf("expense category list query: %w", err)
	}
	defer rows.Close()

	var out []domain.ExpenseCategory
	for rows.Next() {
		var c domain.ExpenseCategory
		if err := rows.Scan(
			&c.Uuid,
			&c.Name,
			&c.Description,
			&c.AccountUuid,
			&c.CreatedAt,
			&c.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("expense category list scan: %w", err)
		}

		out = append(out, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("expense category list rows: %w", err)
	}

	return out, nil
}

func (r *ExpenseCategoryRepository) Delete(ctx context.Context, categoryUuid uuid.UUID) error {
	const q = `
		DELETE 
		FROM expense_category
		WHERE uuid = $1
	`
	_, err := r.conn.Exec(ctx, q, categoryUuid)
	if err != nil {
		return err
	}

	return nil
}
