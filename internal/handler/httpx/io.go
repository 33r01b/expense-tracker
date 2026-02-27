package httpx

import (
	"33r01b/expense-tracker/internal/security/auth"
	"encoding/json"
	"errors"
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
		WriteError(w, BadRequestError("invalid json body", nil))
		return false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		WriteError(w, BadRequestError("invalid json body", nil))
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
		WriteError(w, InternalError())
		return zero, false
	}

	uid, err := uuid.Parse(u)
	if err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("failed to parse uuid: %v", err))
		WriteError(w, BadRequestError("invalid uuid", nil))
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

func WriteSuccess[T any](w http.ResponseWriter, status int, data T) {
	writeJSON(w, status, DataResponse[T]{Data: data})
}

func WriteError(w http.ResponseWriter, err error) {
	var ae *ApiError
	if errors.As(err, &ae) {
		writeJSON(w, ae.Status, ErrorResponse{
			Error: ErrorBody{Code: ae.Code, Message: ae.Message, Details: ae.Details},
		})
		return
	}

	writeJSON(w, http.StatusInternalServerError, ErrorResponse{
		Error: ErrorBody{Code: "internal", Message: http.StatusText(http.StatusInternalServerError), Details: nil},
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
