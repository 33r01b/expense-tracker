package httpx

import (
	"33r01b/expense-tracker/internal/config"
	"33r01b/expense-tracker/internal/security"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Route struct {
	Method  string
	Path    string
	Handler func(w http.ResponseWriter, r *http.Request)
}

func NewRouter(
	apiConfig *config.ApiConfig,
	securityManager *security.Manager,
	authHandler *AuthHandler,
	accountHandler *AccountHandler,
	monitorHandler *MonitorHandler,
) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Timeout(apiConfig.HandlerTimeout))

	r.Route("/monitor", func(r chi.Router) {
		r.Get("/health", monitorHandler.Health)
	})

	r.Post("/login", authHandler.Login)

	r.Route("/accounts", func(r chi.Router) {
		r.Post("/", accountHandler.Create)

		r.Group(func(r chi.Router) {
			r.Use(AuthMiddleware(securityManager))

			r.Get("/{accountUuid}", accountHandler.Get)
		})
	})

	return r
}
