package handlers

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tobechi-dev/about_me.git/internal/htmx"
	"github.com/tobechi-dev/about_me.git/internal/render"
	"github.com/tobechi-dev/about_me.git/web"
)

func newTestHandlers(t *testing.T) *Handlers {
	t.Helper()
	assets, err := web.NewAssets()
	if err != nil {
		t.Fatalf("web.NewAssets() error = %v", err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(logger, render.New(logger, assets))
}

func TestHealthEndpoints(t *testing.T) {
	tests := []struct {
		name       string
		handler    func(*Handlers) http.HandlerFunc
		wantStatus string
	}{
		{name: "health", handler: func(h *Handlers) http.HandlerFunc { return h.Health }, wantStatus: "ok"},
		{name: "ready", handler: func(h *Handlers) http.HandlerFunc { return h.Ready }, wantStatus: "ready"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandlers(t)
			rec := httptest.NewRecorder()
			tt.handler(h)(rec, httptest.NewRequest("GET", "/"+tt.name, nil))

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if got, want := rec.Header().Get("Content-Type"), "application/json; charset=utf-8"; got != want {
				t.Errorf("Content-Type = %q, want %q", got, want)
			}
			if got := rec.Header().Get("Cache-Control"); got != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", got)
			}

			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode body %q: %v", rec.Body.String(), err)
			}
			if got := body["status"]; got != tt.wantStatus {
				t.Errorf("status field = %q, want %q", got, tt.wantStatus)
			}
		})
	}
}

func TestDesignSystemRendersPreview(t *testing.T) {
	h := newTestHandlers(t)
	rec := httptest.NewRecorder()
	h.DesignSystem(rec, httptest.NewRequest("GET", "/__design-system", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"<!doctype html>",
		"<title>Design System</title>",
		"Design system",
		"Fraunces",
		"Manrope",
		"IBM Plex Mono",
		`id="typography"`,
		`id="colour"`,
		`id="layout"`,
		`id="components"`,
		`id="responsive"`,
		`href="/static/fonts/fraunces-latin-wght-normal.woff2"`,
		`href="/static/fonts/manrope-latin-wght-normal.woff2"`,
		"Primary action",
		"Needs review",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("design system preview does not contain %q", want)
		}
	}
}

func TestInternalServerErrorRendersPageAndFragment(t *testing.T) {
	tests := []struct {
		name         string
		htmxRequest  bool
		wantDoctype  bool
		wantRetarget string
	}{
		{name: "ordinary request", wantDoctype: true},
		{name: "htmx request", htmxRequest: true, wantRetarget: "#main"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandlers(t)
			rec := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/fail", nil)
			if tt.htmxRequest {
				req.Header.Set(htmx.RequestHeader, "true")
				req.Header.Set(htmx.TargetHeader, "main")
			}

			h.InternalServerError(rec, req)

			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("status = %d, want 500", rec.Code)
			}
			body := rec.Body.String()
			if got := strings.Contains(body, "<!doctype html>"); got != tt.wantDoctype {
				t.Errorf("contains doctype = %v, want %v", got, tt.wantDoctype)
			}
			if !strings.Contains(body, "Internal server error") {
				t.Error("body does not contain the error title")
			}
			if got := rec.Header().Get("Cache-Control"); got != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", got)
			}
			if got := rec.Header().Get(htmx.RetargetResponseHeader); got != tt.wantRetarget {
				t.Errorf("HX-Retarget = %q, want %q", got, tt.wantRetarget)
			}
		})
	}
}
