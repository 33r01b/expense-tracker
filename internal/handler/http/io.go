package http

import (
	"33r01b/expense-tracker/internal/security/auth"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return false
	}
	return true
}

func parseUUIDFromURLParam(w http.ResponseWriter, r *http.Request, key string) (uuid.UUID, bool) {
	ctx := r.Context()
	var zero uuid.UUID

	u := chi.URLParam(r, key)
	if u == "" {
		slog.ErrorContext(ctx, "failed to determine uuid")
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return zero, false
	}

	uid, err := uuid.Parse(u)
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to parse uuid: %v", err))
		http.Error(w, "invalid uuid", http.StatusBadRequest)
		return zero, false
	}

	return uid, true
}

func parseAccountUuidFromContext(r *http.Request) (uuid.UUID, bool) {
	ctx := r.Context()
	var zero uuid.UUID

	accountUuid, ok := r.Context().Value(auth.AccountUuidContextKey).(uuid.UUID)
	if !ok {
		slog.ErrorContext(ctx, "account uuid missing or invalid type in context")
		return zero, false
	}

	return accountUuid, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
