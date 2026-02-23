package http

import (
	"context"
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
		expected    *testStruct
		expectValid bool
		statusCode  int
	}{
		{
			name:        "valid JSON body",
			body:        strings.NewReader(`{"first_name":"John","last_name":"Doe"}`),
			expected:    &testStruct{FirstName: "John", LastName: "Doe"},
			expectValid: true,
			statusCode:  http.StatusOK,
		},
		{
			name:        "invalid JSON body syntax",
			body:        strings.NewReader(`{"first_name":"John","last_name":"Doe"`), // Missing closing brace
			expected:    nil,
			expectValid: false,
			statusCode:  http.StatusBadRequest,
		},
		{
			name:        "extra unknown field",
			body:        strings.NewReader(`{"first_name":"John","last_name":"Doe","age":30}`),
			expected:    nil,
			expectValid: false,
			statusCode:  http.StatusBadRequest,
		},
		{
			name:        "empty body",
			body:        strings.NewReader(``),
			expected:    nil,
			expectValid: false,
			statusCode:  http.StatusBadRequest,
		},
		{
			name:        "null body",
			body:        nil,
			expected:    nil,
			expectValid: false,
			statusCode:  http.StatusBadRequest,
		},
		{
			name:        "multiple JSON objects",
			body:        strings.NewReader(`{"first_name":"John","last_name":"Doe"}{"extra":"data"}`),
			expected:    nil,
			expectValid: false,
			statusCode:  http.StatusBadRequest,
		},
		{
			name:        "valid JSON with whitespace",
			body:        strings.NewReader(` { "first_name" : "John" , "last_name" : "Doe" } `),
			expected:    &testStruct{FirstName: "John", LastName: "Doe"},
			expectValid: true,
			statusCode:  http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", tt.body)
			rec := httptest.NewRecorder()

			var result testStruct
			isValid := decodeJSON(rec, req, &result)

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

			parsed, ok := parseUUIDFromURLParam(rec, req, tt.key)

			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tt.wantOK)
			}

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			if tt.wantOK {
				if parsed == nil {
					t.Fatal("parsed uuid is nil, want non-nil")
				}
				if parsed.String() != tt.value {
					t.Fatalf("parsed uuid = %q, want %q", parsed.String(), tt.value)
				}
				return
			}

			if parsed != nil {
				t.Fatalf("parsed uuid = %v, want nil", parsed)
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
