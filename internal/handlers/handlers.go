// Package handlers contains the HTTP handlers for the application. Handlers
// stay thin: they select data and presentation components and delegate
// rendering to the render package.
package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/tobechi-dev/about_me.git/internal/render"
	"github.com/tobechi-dev/about_me.git/web/templates/pages"
)

// Handlers holds the dependencies shared by HTTP handlers.
type Handlers struct {
	logger   *slog.Logger
	renderer *render.Renderer
}

// New creates the application's HTTP handlers.
func New(logger *slog.Logger, renderer *render.Renderer) *Handlers {
	return &Handlers{logger: logger, renderer: renderer}
}

// Home renders the portfolio homepage as a complete page or, for htmx
// requests, as a content fragment.
func (h *Handlers) Home(w http.ResponseWriter, r *http.Request) {
	h.renderer.Page(w, r, render.Page{
		Title:         "Tobechi | Backend Engineer",
		Description:   "Backend engineer building backend systems, APIs, integrations, data workflows, and reusable infrastructure. Selected work, engineering approach, and contact.",
		CanonicalPath: "/",
		Content:       pages.HomePage(),
	})
}

// DesignSystem renders the development-only design system preview. The router
// only registers this handler when the application is not in production.
func (h *Handlers) DesignSystem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	h.renderer.Page(w, r, render.Page{
		Title:       "Design System",
		Description: "Development-only reference for typography, colour, spacing, and foundational components.",
		Content:     pages.DesignSystemPage(),
	})
}

// Health reports that the HTTP process is running.
func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, r, http.StatusOK, statusResponse{Status: "ok"})
}

// Ready reports that the application is ready to serve requests. There are no
// external dependencies to check at this stage, so readiness reflects process
// availability rather than a synthetic dependency check.
func (h *Handlers) Ready(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, r, http.StatusOK, statusResponse{Status: "ready"})
}

// NotFound renders the 404 page for unmatched routes.
func (h *Handlers) NotFound(w http.ResponseWriter, r *http.Request) {
	h.renderer.Error(w, r, http.StatusNotFound, "Page not found", "The page you requested does not exist.")
}

// MethodNotAllowed renders the 405 page for unsupported methods.
func (h *Handlers) MethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	h.renderer.Error(w, r, http.StatusMethodNotAllowed, "Method not allowed", "That HTTP method is not supported for this URL.")
}

// InternalServerError renders the standard 500 page. Panic recovery uses it so
// unexpected failures follow the same HTML and htmx error conventions.
func (h *Handlers) InternalServerError(w http.ResponseWriter, r *http.Request) {
	h.renderer.Error(w, r, http.StatusInternalServerError, "Internal server error", "Something went wrong. Please try again later.")
}

type statusResponse struct {
	Status string `json:"status"`
}

func (h *Handlers) writeJSON(w http.ResponseWriter, r *http.Request, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		h.logger.ErrorContext(r.Context(), "write JSON response",
			slog.String("path", r.URL.Path),
			slog.Any("error", err),
		)
	}
}
