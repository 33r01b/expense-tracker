package httpx

import (
	"33r01b/expense-tracker/internal/security"
	"33r01b/expense-tracker/internal/security/auth"
	"context"
	"net/http"
	"strings"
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

			ctx := context.WithValue(r.Context(), auth.AccountUuidContextKey, authContext.AccountUuid)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
