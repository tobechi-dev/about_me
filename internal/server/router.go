package server

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/tobechi-dev/about_me.git/internal/config"
	"github.com/tobechi-dev/about_me.git/internal/handlers"
	"github.com/tobechi-dev/about_me.git/internal/middleware"
	"github.com/tobechi-dev/about_me.git/web"
)

// newRouter wires middleware, routes, and fallback handlers together.
func newRouter(cfg config.Config, logger *slog.Logger, h *handlers.Handlers, assets *web.Assets) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RequestLogger(logger))
	r.Use(middleware.Recoverer(logger, h.InternalServerError))
	r.Use(middleware.SecurityHeaders(cfg.IsProduction()))

	r.Get("/health", h.Health)
	r.Get("/ready", h.Ready)
	r.Get("/", h.Home)
	if !cfg.IsProduction() {
		r.Get("/__design-system", h.DesignSystem)
	}

	static := http.StripPrefix("/static", newStaticHandler(assets))
	r.Get("/static/*", static.ServeHTTP)
	r.Head("/static/*", static.ServeHTTP)

	r.NotFound(h.NotFound)
	r.MethodNotAllowed(h.MethodNotAllowed)

	return r
}
