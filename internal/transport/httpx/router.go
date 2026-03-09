package httpx

import (
	"github.com/33r01b/expense-tracker/internal/config"
	"github.com/33r01b/expense-tracker/internal/security"
	"log/slog"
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
	mainLogger *slog.Logger,
	securityManager *security.Manager,
	monitorHandler *MonitorHandler,
	authHandler *AuthHandler,
	accountHandler *AccountHandler,
	categoryHandler *ExpenseCategoryHandler,
	expenseHandler *ExpenseHandler,
) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Timeout(apiConfig.HandlerTimeout))
	r.Use(LoggingMiddleware(mainLogger))

	r.Route("/monitor", func(r chi.Router) {
		r.Get("/health", monitorHandler.Health)
	})

	r.Post("/login", authHandler.Login)

	r.Route("/account", func(r chi.Router) {
		r.Post("/", accountHandler.Create)

		r.Group(func(r chi.Router) {
			r.Use(AuthMiddleware(securityManager))

			r.Get("/", accountHandler.Get)
		})
	})

	r.Route("/category", func(r chi.Router) {
		r.Use(AuthMiddleware(securityManager))

		r.Post("/", categoryHandler.Create)
		r.Patch("/{categoryUuid}", categoryHandler.Update)
		r.Get("/", categoryHandler.FindByAccount)
		r.Get("/{categoryUuid}", categoryHandler.Get)
		r.Delete("/{categoryUuid}", categoryHandler.Delete)
	})

	r.Route("/expense", func(r chi.Router) {
		r.Use(AuthMiddleware(securityManager))

		r.Post("/", expenseHandler.Create)
		r.Patch("/{expenseUuid}", expenseHandler.Update)
		r.Post("/filter", expenseHandler.Filter)
		r.Get("/{expenseUuid}", expenseHandler.Get)
		r.Delete("/{expenseUuid}", expenseHandler.Delete)
	})

	return r
}
