package httpx

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestMonitorHandler_Health(t *testing.T) {
	tests := []struct {
		name         string
		shuttingDown bool
		wantStatus   int
		wantBody     string
	}{
		{
			name:         "healthy state",
			shuttingDown: false,
			wantStatus:   http.StatusOK,
			wantBody:     "OK\n",
		},
		{
			name:         "shutting down state",
			shuttingDown: true,
			wantStatus:   http.StatusServiceUnavailable,
			wantBody:     "Shutting down\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isShuttingDown := &atomic.Bool{}
			isShuttingDown.Store(tt.shuttingDown)
			mh := NewMonitorHandler(isShuttingDown)

			req := httptest.NewRequest(http.MethodGet, "/health", nil)
			rec := httptest.NewRecorder()

			mh.Health(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if rec.Body.String() != tt.wantBody {
				t.Errorf("body = %q, want %q", rec.Body.String(), tt.wantBody)
			}
		})
	}
}
