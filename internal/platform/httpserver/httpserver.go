package httpserver

import (
	"33r01b/expense-tracker/internal/config"
	"fmt"
	"net/http"
)

type Server struct {
	Port    int
	Handler http.Handler
}

func New(cfg *config.AppConfig, h http.Handler) *Server {
	return &Server{Port: cfg.Port, Handler: h}
}

func (s *Server) Run() error {
	err := http.ListenAndServe(fmt.Sprintf(":%d", s.Port), s.Handler)
	if err != nil {
		return err
	}

	return nil
}
