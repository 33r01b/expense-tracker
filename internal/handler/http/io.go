package http

import (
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

func parseUUIDFromURLParam(w http.ResponseWriter, r *http.Request, key string) (*uuid.UUID, bool) {
	ctx := r.Context()

	u := chi.URLParam(r, key)
	if u == "" {
		slog.ErrorContext(ctx, "failed to determine uuid")
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return nil, false
	}

	err := uuid.Validate(u)
	if err != nil {
		http.Error(w, "invalid uuid", http.StatusBadRequest)
		return nil, false
	}

	uid, err := uuid.Parse(u)
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to parse uuid: %v", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}

	return &uid, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
