package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/33r01b/expense-tracker/internal/logger"
	"github.com/33r01b/expense-tracker/internal/security/auth"
	"io"
	"log/slog"
	"mime"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if contentType := r.Header.Get("Content-Type"); contentType != "" {
		mediaType, _, err := mime.ParseMediaType(contentType)
		if err != nil || mediaType != "application/json" {
			WriteError(w, BadRequestError("invalid content type", nil))
			return false
		}
	}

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

func ParseUuidFromURLParam(w http.ResponseWriter, r *http.Request, key string) (uuid.UUID, bool) {
	var zero uuid.UUID
	ctx := r.Context()
	log := logger.FromContext(ctx)

	u := chi.URLParam(r, key)
	if u == "" {
		log.ErrorContext(ctx, "missing uuid in url params")
		WriteError(w, BadRequestError("invalid uuid", nil))
		return zero, false
	}

	uid, err := uuid.Parse(u)
	if err != nil {
		log.ErrorContext(ctx, "failed to parse uuid", slog.String("error", err.Error()))
		WriteError(w, BadRequestError("invalid uuid", nil))
		return zero, false
	}

	return uid, true
}

func ParseAccountUuidFromContext(ctx context.Context) (uuid.UUID, bool) {
	var zero uuid.UUID
	log := logger.FromContext(ctx)

	accountUuid, ok := ctx.Value(auth.AccountUuidContextKey).(uuid.UUID)
	if !ok {
		log.ErrorContext(ctx, "account uuid missing or invalid type in context")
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

func WriteValidationErrors(w http.ResponseWriter, err error) {
	var validateErrs validator.ValidationErrors
	if errors.As(err, &validateErrs) {
		type validationDetail struct {
			Field   string `json:"field"`
			Rule    string `json:"rule"`
			Param   string `json:"param,omitempty"`
			Message string `json:"message"`
		}

		details := make([]validationDetail, 0, len(validateErrs))
		firstMessage := "validation error"

		for i, e := range validateErrs {
			field := jsonFieldName(e)
			message := validationMessage(field, e)

			if i == 0 {
				firstMessage = message
			}

			details = append(details, validationDetail{
				Field:   field,
				Rule:    e.ActualTag(),
				Param:   e.Param(),
				Message: message,
			})
		}

		WriteError(w, BadRequestError(firstMessage, details))
		return
	}

	WriteError(w, BadRequestError("invalid request body", nil))
}

func jsonFieldName(e validator.FieldError) string {
	if f := e.Field(); f != "" {
		return f
	}

	if sf := e.StructField(); sf != "" {
		return sf
	}

	return "field"
}

func validationMessage(field string, e validator.FieldError) string {
	switch e.ActualTag() {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "email":
		return fmt.Sprintf("%s is invalid", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", field, e.Param())
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
