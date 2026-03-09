package logger

import (
	"github.com/33r01b/expense-tracker/internal/config"
	"log/slog"
	"os"
)

const (
	KeyRequestID = "request_id"
	AccountUuid  = "account_uuid"
	KeyMethod    = "method"
	KeyPath      = "path"
	KeyStatus    = "status"
	KeyDuration  = "duration_ms"
)

func New(cfg config.AppConfig) *slog.Logger {
	level := slog.LevelInfo
	switch cfg.Env {
	case "dev":
		level = slog.LevelDebug
	case "test":
		level = slog.LevelWarn
	case "prod":
		level = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	})

	return slog.New(handler)
}
