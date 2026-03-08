package httpx

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type MonitorHandler struct {
	isShuttingDown *atomic.Bool
}

func NewMonitorHandler(isShuttingDown *atomic.Bool) *MonitorHandler {
	return &MonitorHandler{isShuttingDown: isShuttingDown}
}

func (mh *MonitorHandler) Health(w http.ResponseWriter, r *http.Request) {
	if mh.isShuttingDown.Load() {
		http.Error(w, "Shutting down", http.StatusServiceUnavailable)
		return
	}

	_, _ = fmt.Fprintln(w, "OK")
}
