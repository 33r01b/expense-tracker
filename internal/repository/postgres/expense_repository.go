package postgres

import (
	"context"
	"errors"
	"fmt"
	"github.com/33r01b/expense-tracker/internal/domain"
	"github.com/33r01b/expense-tracker/internal/query"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const maxLimit = 200
const defaultLimit = 50

type ExpenseRepository struct {
	conn *pgxpool.Pool
}

func NewExpenseRepository(conn *pgxpool.Pool) *ExpenseRepository {
	return &ExpenseRepository{conn: conn}
}

func (r *ExpenseRepository) Save(ctx context.Context, expense *domain.Expense) error {
	const q = `
		INSERT INTO expense (
			uuid,
			amount,
			name,
			description,
			account_uuid,
			category_uuid,
			spent_at,
			created_at,
			updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := r.conn.Exec(ctx, q,
		expense.Uuid,
		expense.Amount,
		expense.Name,
		expense.Description,
		expense.AccountUuid,
		expense.CategoryUuid,
		expense.SpentAt,
		expense.CreatedAt,
		expense.UpdatedAt,
	)
	if err != nil {
		return err
	}

	return nil
}

func (r *ExpenseRepository) Update(ctx context.Context, expense *domain.Expense) error {
	const q = `
		UPDATE expense
		SET amount = $1,
			name = $2,
			description = $3,
			category_uuid = $4,
			spent_at = $5,
			updated_at = $6
		WHERE uuid = $7
	`

	_, err := r.conn.Exec(ctx, q,
		expense.Amount,
		expense.Name,
		expense.Description,
		expense.CategoryUuid,
		expense.SpentAt,
		expense.UpdatedAt,
		expense.Uuid,
	)
	if err != nil {
		return err
	}

	return nil
}

func (r *ExpenseRepository) GetByUuid(ctx context.Context, expenseUuid uuid.UUID) (*domain.Expense, error) {
	const q = `
		SELECT uuid, amount, name, description, account_uuid, category_uuid, spent_at, created_at, updated_at
		FROM expense
		WHERE uuid = $1
	`

	var e domain.Expense
	err := r.conn.QueryRow(ctx, q, expenseUuid).Scan(
		&e.Uuid,
		&e.Amount,
		&e.Name,
		&e.Description,
		&e.AccountUuid,
		&e.CategoryUuid,
		&e.SpentAt,
		&e.CreatedAt,
		&e.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewExpenseNotFoundErrorByUuid(expenseUuid)
		}

		return nil, err
	}

	return &e, nil
}

func (r *ExpenseRepository) FindByFilter(
	ctx context.Context,
	filter query.ExpenseFilter,
	page query.Pagination,
) ([]domain.Expense, error) {
	sb := strings.Builder{}
	args := make([]any, 0, 6)
	where := make([]string, 0, 4)

	sb.WriteString("SELECT uuid, amount, name, description, account_uuid, category_uuid, spent_at, created_at, updated_at\n")
	sb.WriteString("FROM expense\n")

	// required condition
	args = append(args, filter.AccountUuid)
	where = append(where, fmt.Sprintf("account_uuid = $%d", len(args)))

	if filter.CategoryUuid != nil {
		args = append(args, *filter.CategoryUuid)
		where = append(where, fmt.Sprintf("category_uuid = $%d", len(args)))
	}

	if filter.From != nil {
		args = append(args, *filter.From)
		where = append(where, fmt.Sprintf("spent_at >= $%d", len(args)))
	}

	if filter.To != nil {
		to := filter.To.AddDate(0, 0, 1)
		args = append(args, to)
		where = append(where, fmt.Sprintf("spent_at < $%d", len(args)))
	}

	if len(where) > 0 {
		sb.WriteString("WHERE ")
		sb.WriteString(strings.Join(where, " AND "))
		sb.WriteString("\n")
	}

	sb.WriteString("ORDER BY spent_at DESC\n")

	if page.Limit <= 0 || page.Limit > maxLimit {
		page.Limit = defaultLimit
	}
	if page.Offset < 0 {
		page.Offset = 0
	}

	args = append(args, page.Limit)
	_, _ = fmt.Fprintf(&sb, "LIMIT $%d\n", len(args))

	args = append(args, page.Offset)
	_, _ = fmt.Fprintf(&sb, "OFFSET $%d\n", len(args))

	rows, err := r.conn.Query(ctx, sb.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("expense filter: %w", err)
	}
	defer rows.Close()

	var out []domain.Expense
	for rows.Next() {
		var e domain.Expense
		if err := rows.Scan(
			&e.Uuid,
			&e.Amount,
			&e.Name,
			&e.Description,
			&e.AccountUuid,
			&e.CategoryUuid,
			&e.SpentAt,
			&e.CreatedAt,
			&e.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("expense filter scan: %w", err)
		}

		out = append(out, e)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("expense filter: %w", err)
	}

	return out, nil
}

func (r *ExpenseRepository) Delete(ctx context.Context, expenseUuid uuid.UUID) error {
	const q = `
		DELETE FROM expense
		WHERE uuid = $1
	`

	_, err := r.conn.Exec(ctx, q, expenseUuid)
	if err != nil {
		return err
	}

	return nil
}
