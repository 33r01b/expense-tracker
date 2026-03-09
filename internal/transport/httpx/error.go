package httpx

import (
	"net/http"
)

type ApiError struct {
	Status  int
	Code    string
	Message string
	Details any
}

func (e *ApiError) Error() string { return e.Message }

func BadRequestError(msg string, details any) *ApiError {
	return &ApiError{Status: http.StatusBadRequest, Code: "bad_request", Message: msg, Details: details}
}

func ForbiddenError(msg string, details any) *ApiError {
	return &ApiError{Status: http.StatusForbidden, Code: "forbidden", Message: msg, Details: details}
}

func UnauthorizedError(msg string, details any) *ApiError {
	return &ApiError{Status: http.StatusUnauthorized, Code: "unauthorized", Message: msg, Details: details}
}

func NotFoundError(msg string) *ApiError {
	return &ApiError{Status: http.StatusNotFound, Code: "not_found", Message: msg}
}

func ConflictError(msg string, details any) *ApiError {
	return &ApiError{Status: http.StatusConflict, Code: "conflict", Message: msg, Details: details}
}

func InternalError() *ApiError {
	return &ApiError{Status: http.StatusInternalServerError, Code: "internal", Message: "internal error"}
}
