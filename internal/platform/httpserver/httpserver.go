package httpserver

import (
	"context"
	"fmt"
	"github.com/33r01b/expense-tracker/internal/config"
	"net"
	"net/http"
)

type Server struct {
	httpServer *http.Server
}

func New(ctx context.Context, cfg *config.ApiConfig, h http.Handler) *Server {
	addr := fmt.Sprintf(":%d", cfg.Port)

	return &Server{
		httpServer: &http.Server{
			Addr:              addr,
			Handler:           h,
			ReadHeaderTimeout: cfg.ServerReadHeaderTimeout,
			IdleTimeout:       cfg.ServerIdleTimeout,
			BaseContext:       func(listener net.Listener) context.Context { return ctx },
		},
	}
}

func (s *Server) Run() error {
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}
