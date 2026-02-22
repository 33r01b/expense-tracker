package db

import (
	"33r01b/expense-tracker/internal/config"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func NewPostgresConnection(ctx context.Context, cfg *config.DatabaseConfig) (*pgx.Conn, error) {
	databaseUrl := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Name,
		cfg.SSLMode,
	)

	return pgx.Connect(ctx, databaseUrl)
}
