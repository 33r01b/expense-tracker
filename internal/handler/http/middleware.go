package http

import (
	"33r01b/expense-tracker/internal/config"
	"33r01b/expense-tracker/internal/security/auth"
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(cfg *config.SecurityConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Authorization header not provided", http.StatusUnauthorized)
				return
			}

			ts := strings.TrimPrefix(authHeader, "Bearer ")
			j := auth.NewJWT(cfg)

			token, err := j.ParseToken(ts)
			if err != nil || !token.Valid {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok || !token.Valid {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
			}

			accountUuid, ok := claims[auth.AccountUuidKey].(string)
			if !ok {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
			}

			ctx := context.WithValue(r.Context(), auth.AccountUuidContextKey, accountUuid)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
