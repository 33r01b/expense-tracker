package httpx

import (
	"context"
	"github.com/33r01b/expense-tracker/internal/logger"
	"github.com/33r01b/expense-tracker/internal/security"
	"github.com/33r01b/expense-tracker/internal/security/auth"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

func AuthMiddleware(sm *security.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				WriteError(w, UnauthorizedError("Authorization header not provided", nil))
				return
			}

			ts := strings.TrimPrefix(authHeader, "Bearer ")
			authContext, err := sm.ParseToken(ts)
			if err != nil {
				WriteError(w, UnauthorizedError("Invalid token", nil))
				return
			}

			reqLogger := logger.FromContext(r.Context()).With(
				slog.String(logger.AccountUuid, authContext.AccountUuid.String()),
			)

			ctx := context.WithValue(r.Context(), auth.AccountUuidContextKey, authContext.AccountUuid)
			ctx = logger.WithContext(ctx, reqLogger)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func LoggingMiddleware(mainLogger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			requestID := uuid.NewString()

			reqLogger := mainLogger.With(
				slog.String(logger.KeyRequestID, requestID),
				slog.String(logger.KeyMethod, r.Method),
				slog.String(logger.KeyPath, r.URL.Path),
			)

			ctx := logger.WithContext(r.Context(), reqLogger)

			rw := &responseWriter{
				ResponseWriter: w,
				status:         http.StatusOK,
			}

			reqLogger.Info("request started")

			next.ServeHTTP(rw, r.WithContext(ctx))

			reqLogger.Info("request finished",
				slog.Int(logger.KeyStatus, rw.status),
				slog.Int64(logger.KeyDuration, time.Since(start).Milliseconds()),
			)
		})
	}
}
