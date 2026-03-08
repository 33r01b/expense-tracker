package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func TestDecodeJSON(t *testing.T) {
	type testStruct struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}

	tests := []struct {
		name        string
		body        io.Reader
		contentType string
		expected    *testStruct
		expectValid bool
		statusCode  int
	}{
		{
			name:        "valid JSON body",
			body:        strings.NewReader(`{"first_name":"John","last_name":"Doe"}`),
			contentType: "application/json",
			expected:    &testStruct{FirstName: "John", LastName: "Doe"},
			expectValid: true,
			statusCode:  http.StatusOK,
		},
		{
			name:        "invalid JSON body syntax",
			body:        strings.NewReader(`{"first_name":"John","last_name":"Doe"`), // Missing closing brace
			contentType: "application/json",
			expected:    nil,
			expectValid: false,
			statusCode:  http.StatusBadRequest,
		},
		{
			name:        "extra unknown field",
			body:        strings.NewReader(`{"first_name":"John","last_name":"Doe","age":30}`),
			contentType: "application/json",
			expected:    nil,
			expectValid: false,
			statusCode:  http.StatusBadRequest,
		},
		{
			name:        "empty body",
			body:        strings.NewReader(``),
			contentType: "application/json",
			expected:    nil,
			expectValid: false,
			statusCode:  http.StatusBadRequest,
		},
		{
			name:        "null body",
			body:        nil,
			contentType: "application/json",
			expected:    nil,
			expectValid: false,
			statusCode:  http.StatusBadRequest,
		},
		{
			name:        "multiple JSON objects",
			body:        strings.NewReader(`{"first_name":"John","last_name":"Doe"}{"extra":"data"}`),
			contentType: "application/json",
			expected:    nil,
			expectValid: false,
			statusCode:  http.StatusBadRequest,
		},
		{
			name:        "valid JSON with whitespace",
			body:        strings.NewReader(` { "first_name" : "John" , "last_name" : "Doe" } `),
			contentType: "application/json",
			expected:    &testStruct{FirstName: "John", LastName: "Doe"},
			expectValid: true,
			statusCode:  http.StatusOK,
		},
		{
			name:        "invalid content type",
			body:        strings.NewReader(`{"first_name":"John","last_name":"Doe"}`),
			contentType: "text/plain",
			expected:    nil,
			expectValid: false,
			statusCode:  http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", tt.body)
			req.Header.Set("Content-Type", tt.contentType)
			rec := httptest.NewRecorder()

			var result testStruct
			isValid := DecodeJSON(rec, req, &result)

			if isValid != tt.expectValid {
				t.Errorf("Expected valid: %v, got: %v", tt.expectValid, isValid)
			}

			if rec.Result().StatusCode != tt.statusCode {
				t.Errorf("Expected status code: %d, got: %d", tt.statusCode, rec.Result().StatusCode)
			}

			if tt.expectValid && tt.expected != nil {
				if result != *tt.expected {
					t.Errorf("Expected result: %+v, got: %+v", tt.expected, result)
				}
			}

			if !tt.expectValid && rec.Body.Len() == 0 {
				t.Error("Expected error response body, but got none")
			}
		})
	}
}

func TestParseUUIDFromURLParam(t *testing.T) {
	tests := []struct {
		name       string
		key        string
		value      string
		setupParam bool
		wantOK     bool
		wantStatus int
	}{
		{
			name:       "valid uuid in url param",
			key:        "id",
			value:      uuid.NewString(),
			setupParam: true,
			wantOK:     true,
			wantStatus: http.StatusOK,
		},
		{
			name:       "missing url param",
			key:        "id",
			setupParam: false,
			wantOK:     false,
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "invalid uuid in url param",
			key:        "id",
			value:      "not-a-uuid",
			setupParam: true,
			wantOK:     false,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.setupParam {
				req = withURLParam(req, tt.key, tt.value)
			}
			rec := httptest.NewRecorder()

			parsed, ok := ParseUuidFromURLParam(rec, req, tt.key)

			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tt.wantOK)
			}

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			if tt.wantOK {
				if parsed.String() != tt.value {
					t.Fatalf("parsed uuid = %q, want %q", parsed.String(), tt.value)
				}
				return
			}

			if parsed != uuid.Nil {
				t.Fatalf("parsed uuid = %v, want %v", parsed, uuid.Nil)
			}
		})
	}
}

func withURLParam(req *http.Request, key, value string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(key, value)

	ctx := context.WithValue(req.Context(), chi.RouteCtxKey, rctx)
	return req.WithContext(ctx)
}

func TestWriteValidationErrors(t *testing.T) {
	type createRequest struct {
		FirstName string `json:"first_name" validate:"required"`
		Email     string `json:"email" validate:"required,email"`
		Password  string `json:"password" validate:"min=8"`
	}

	v := NewValidator()
	err := v.Struct(createRequest{
		FirstName: "",
		Email:     "invalid-email",
		Password:  "123",
	})
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	rec := httptest.NewRecorder()
	WriteValidationErrors(rec, err)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	var resp ErrorResponse
	if decodeErr := json.NewDecoder(rec.Body).Decode(&resp); decodeErr != nil {
		t.Fatalf("failed to decode response JSON: %v", decodeErr)
	}

	if resp.Error.Code != "bad_request" {
		t.Fatalf("error.code = %q, want %q", resp.Error.Code, "bad_request")
	}
	if resp.Error.Message != "first_name is required" {
		t.Fatalf("error.message = %q, want %q", resp.Error.Message, "first_name is required")
	}
	if resp.Error.Details == nil {
		t.Fatal("error.details is nil, want validation details")
	}
}

func TestWriteValidationErrors_NonValidationError(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteValidationErrors(rec, errors.New("some internal error"))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	var resp ErrorResponse
	if decodeErr := json.NewDecoder(rec.Body).Decode(&resp); decodeErr != nil {
		t.Fatalf("failed to decode response JSON: %v", decodeErr)
	}

	if resp.Error.Code != "bad_request" {
		t.Fatalf("error.code = %q, want %q", resp.Error.Code, "bad_request")
	}
	if resp.Error.Message != "invalid request body" {
		t.Fatalf("error.message = %q, want %q", resp.Error.Message, "invalid request body")
	}
}
