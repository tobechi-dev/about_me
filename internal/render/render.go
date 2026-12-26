// Package render owns the convention for returning server-rendered HTML.
// Complete page requests receive the base layout around the page content;
// htmx requests receive only the content fragment. Handlers describe a page
// once and never duplicate markup or branch on htmx headers themselves.
package render

import (
	"bytes"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/a-h/templ"
	"github.com/tobechi-dev/about_me.git/internal/htmx"
	"github.com/tobechi-dev/about_me.git/web"
	"github.com/tobechi-dev/about_me.git/web/templates/layouts"
	"github.com/tobechi-dev/about_me.git/web/templates/pages"
)

// Page describes a complete HTML page. Content is reused verbatim for both
// complete-page and fragment responses. CanonicalPath is a root-relative path
// such as "/"; leave it empty to omit canonical and og:url metadata.
type Page struct {
	Title         string
	Description   string
	CanonicalPath string
	Content       templ.Component
}

// Renderer renders pages and error responses. It is safe for concurrent use.
type Renderer struct {
	logger *slog.Logger
	assets *web.Assets
}

// New creates a Renderer. assets supplies versioned URLs for the base layout.
func New(logger *slog.Logger, assets *web.Assets) *Renderer {
	return &Renderer{logger: logger, assets: assets}
}

// Page renders page with HTTP 200.
func (r *Renderer) Page(w http.ResponseWriter, req *http.Request, page Page) {
	r.Status(w, req, http.StatusOK, page)
}

// Error renders a standard error page with the given status code. For htmx
// requests, the error fragment is retargeted at the element that initiated the
// request so validation and server errors remain visible to the user.
func (r *Renderer) Error(w http.ResponseWriter, req *http.Request, status int, title, message string) {
	r.Status(w, req, status, Page{
		Title:       title,
		Description: message,
		Content:     pages.ErrorPage(status, title, message),
	})
}

// Status renders page with the supplied status code. Non-200 responses should
// use status codes that describe the outcome (422 for validation errors, 500
// for unexpected failures) rather than blanket 200 responses.
func (r *Renderer) Status(w http.ResponseWriter, req *http.Request, status int, page Page) {
	fragment := htmx.IsFragmentRequest(req)

	component := page.Content
	if !fragment {
		component = layouts.Base(page.Title, page.Description, page.CanonicalPath, page.Content, r.assets.URL)
	}

	header := w.Header()
	// The response representation depends on these request headers.
	header.Set("Vary", htmx.RequestHeader+", "+htmx.HistoryRestoreRequestHeader)
	if status >= http.StatusBadRequest {
		header.Set("Cache-Control", "no-store")
		if fragment {
			setHTMXErrorHeaders(header, req)
		}
	}

	// Render into a buffer first so a template failure can still return a
	// clean 500 instead of a half-written page.
	var body bytes.Buffer
	if err := component.Render(req.Context(), &body); err != nil {
		r.logger.ErrorContext(req.Context(), "render response",
			slog.String("path", req.URL.Path),
			slog.Int("status", status),
			slog.Any("error", err),
		)
		// The fallback response is still an error: mark it uncacheable and keep
		// htmx target/swap headers so it follows the normal error contract.
		header.Set("Cache-Control", "no-store")
		if fragment {
			setHTMXErrorHeaders(header, req)
		}
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	header.Set("Content-Type", "text/html; charset=utf-8")
	header.Set("Content-Length", strconv.Itoa(body.Len()))
	w.WriteHeader(status)
	if _, err := w.Write(body.Bytes()); err != nil {
		r.logger.ErrorContext(req.Context(), "write response",
			slog.String("path", req.URL.Path),
			slog.Any("error", err),
		)
	}
}

// setHTMXErrorHeaders makes htmx replace the target's content with an error
// fragment and, when HX-Target is a safe element id, retarget it explicitly.
func setHTMXErrorHeaders(header http.Header, req *http.Request) {
	if target := safeTargetID(req.Header.Get(htmx.TargetHeader)); target != "" {
		header.Set(htmx.RetargetResponseHeader, "#"+target)
	}
	header.Set(htmx.ReswapResponseHeader, "innerHTML")
}

// safeTargetID limits the client-supplied target id reflected into the
// HX-Retarget response header to a conservative CSS identifier: an ASCII
// letter or underscore, followed by ASCII letters, digits, hyphens, or
// underscores.
func safeTargetID(raw string) string {
	if raw == "" {
		return ""
	}
	for i, ch := range raw {
		letter := ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z'
		if i == 0 {
			if !letter && ch != '_' {
				return ""
			}
			continue
		}
		digit := ch >= '0' && ch <= '9'
		if !letter && !digit && ch != '_' && ch != '-' {
			return ""
		}
	}
	return raw
}
