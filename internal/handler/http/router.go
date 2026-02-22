package http

import (
	"33r01b/expense-tracker/internal/config"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Router struct {
	Port    int
	Handler http.Handler
}

func NewRouter(cfg *config.AppConfig) *Router {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte("welcome"))
		if err != nil {
			slog.Error(err.Error())
		}
	})

	return &Router{Port: cfg.Port, Handler: r}
}

func (r Router) Run() error {
	err := http.ListenAndServe(fmt.Sprintf(":%d", r.Port), r.Handler)
	if err != nil {
		return err
	}

	return nil
}
