package http

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Route struct {
	Method  string
	Path    string
	Handler func(w http.ResponseWriter, r *http.Request)
}

func NewRouter(ctx context.Context, accountHandler *AccountHandler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)

	r.Route("/accounts", func(r chi.Router) {
		r.Post("/", accountHandler.Create)
		//r.Get("/{id}", handler.GetAccount)
	})

	return r
}
