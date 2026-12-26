package render

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/tobechi-dev/about_me.git/internal/htmx"
	"github.com/tobechi-dev/about_me.git/web"
	"github.com/tobechi-dev/about_me.git/web/templates/pages"
)

func newTestRenderer(t *testing.T, logs io.Writer) *Renderer {
	t.Helper()
	assets, err := web.NewAssets()
	if err != nil {
		t.Fatalf("web.NewAssets() error = %v", err)
	}
	logger := slog.New(slog.NewJSONHandler(logs, nil))
	return New(logger, assets)
}

func TestPageRendersCompleteDocument(t *testing.T) {
	r := newTestRenderer(t, io.Discard)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)

	r.Page(rec, req, Page{
		Title:         "Test title",
		Description:   "Test description",
		CanonicalPath: "/",
		Content:       pages.HomePage(),
	})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"<!doctype html>",
		"<title>Test title</title>",
		`content="Test description"`,
		`id="main"`,
		`<link rel="canonical" href="https://etobechi.vercel.app/">`,
		`<meta property="og:url" content="https://etobechi.vercel.app/">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body does not contain %q", want)
		}
	}
	if got := rec.Header().Get("Vary"); got != "HX-Request, HX-History-Restore-Request" {
		t.Errorf("Vary = %q, want HX-Request, HX-History-Restore-Request", got)
	}
	if got, want := rec.Header().Get("Content-Length"), strconv.Itoa(rec.Body.Len()); got != want {
		t.Errorf("Content-Length = %q, want %q", got, want)
	}
}

func TestPageRendersFragmentForHTMX(t *testing.T) {
	r := newTestRenderer(t, io.Discard)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set(htmx.RequestHeader, "true")

	r.Page(rec, req, Page{
		Title:       "Test title",
		Description: "Test description",
		Content:     pages.HomePage(),
	})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, "<!doctype html>") || strings.Contains(body, "<html") {
		t.Errorf("fragment contains document markup: %q", body)
	}
	if !strings.Contains(body, "Backend Engineer building systems that solve real problems.") {
		t.Error("fragment does not contain page content")
	}
}

func TestHistoryRestoreGetsCompleteDocument(t *testing.T) {
	r := newTestRenderer(t, io.Discard)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set(htmx.RequestHeader, "true")
	req.Header.Set(htmx.HistoryRestoreRequestHeader, "true")

	r.Page(rec, req, Page{Title: "Restored", Content: pages.HomePage()})

	if !strings.Contains(rec.Body.String(), "<!doctype html>") {
		t.Error("history restore response is not a complete document")
	}
}

func TestHTMXErrorIsRetargetedAndNotCached(t *testing.T) {
	r := newTestRenderer(t, io.Discard)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/submit", nil)
	req.Header.Set(htmx.RequestHeader, "true")
	req.Header.Set(htmx.TargetHeader, "contact-form")

	r.Error(rec, req, http.StatusUnprocessableEntity, "Check the form", "Email is required.")

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
	if got := rec.Header().Get(htmx.RetargetResponseHeader); got != "#contact-form" {
		t.Errorf("HX-Retarget = %q, want #contact-form", got)
	}
	if got := rec.Header().Get(htmx.ReswapResponseHeader); got != "innerHTML" {
		t.Errorf("HX-Reswap = %q, want innerHTML", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	if strings.Contains(rec.Body.String(), "<!doctype html>") {
		t.Error("htmx error response is a complete document, want fragment")
	}
	if !strings.Contains(rec.Body.String(), "Check the form") {
		t.Error("error fragment does not contain the error message")
	}
}

func TestUnsafeTargetIsNotReflected(t *testing.T) {
	r := newTestRenderer(t, io.Discard)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/submit", nil)
	req.Header.Set(htmx.RequestHeader, "true")
	req.Header.Set(htmx.TargetHeader, "target; color:red")

	r.Error(rec, req, http.StatusUnprocessableEntity, "Invalid", "Bad input.")

	if got := rec.Header().Get(htmx.RetargetResponseHeader); got != "" {
		t.Errorf("HX-Retarget = %q, want empty for unsafe target", got)
	}
	if got := rec.Header().Get(htmx.ReswapResponseHeader); got != "innerHTML" {
		t.Errorf("HX-Reswap = %q, want innerHTML", got)
	}
}

func TestSafeTargetID(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "simple", raw: "main", want: "main"},
		{name: "hyphenated", raw: "contact-form", want: "contact-form"},
		{name: "underscore", raw: "_panel", want: "_panel"},
		{name: "digits after first character", raw: "panel-2", want: "panel-2"},
		{name: "numeric", raw: "123", want: ""},
		{name: "numeric leading", raw: "2main", want: ""},
		{name: "leading hyphen", raw: "-main", want: ""},
		{name: "space", raw: "main panel", want: ""},
		{name: "selector syntax", raw: "main > div", want: ""},
		{name: "attribute syntax", raw: "main[id", want: ""},
		{name: "declaration syntax", raw: "main;color:red", want: ""},
		{name: "empty", raw: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := safeTargetID(tt.raw); got != tt.want {
				t.Errorf("safeTargetID(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestErrorForOrdinaryRequestRendersCompletePage(t *testing.T) {
	r := newTestRenderer(t, io.Discard)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/missing", nil)

	r.Error(rec, req, http.StatusNotFound, "Page not found", "No such page.")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "<!doctype html>") {
		t.Error("ordinary error response is not a complete document")
	}
	if strings.Contains(body, `rel="canonical"`) || strings.Contains(body, `property="og:url"`) {
		t.Error("error response should not claim a canonical URL")
	}
	if got := rec.Header().Get(htmx.RetargetResponseHeader); got != "" {
		t.Errorf("HX-Retarget = %q, want empty for ordinary request", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
}

type failingComponent struct{}

func (failingComponent) Render(context.Context, io.Writer) error {
	return errors.New("template failed")
}

func TestRenderFailureReturns500AndLogs(t *testing.T) {
	var logs bytes.Buffer
	r := newTestRenderer(t, &logs)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)

	r.Page(rec, req, Page{Title: "Broken", Content: failingComponent{}})

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "<!doctype html>") {
		t.Error("render failure response contains a partial document")
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	if got := rec.Header().Get("Vary"); got != "HX-Request, HX-History-Restore-Request" {
		t.Errorf("Vary = %q, want HX-Request, HX-History-Restore-Request", got)
	}
	if !strings.Contains(logs.String(), "render response") || !strings.Contains(logs.String(), "template failed") {
		t.Errorf("logs do not record render failure: %s", logs.String())
	}
}

func TestHTMXRenderFailureKeepsErrorContract(t *testing.T) {
	r := newTestRenderer(t, io.Discard)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/broken", nil)
	req.Header.Set(htmx.RequestHeader, "true")
	req.Header.Set(htmx.TargetHeader, "main")

	r.Page(rec, req, Page{Title: "Broken", Content: failingComponent{}})

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	if got := rec.Header().Get(htmx.RetargetResponseHeader); got != "#main" {
		t.Errorf("HX-Retarget = %q, want #main", got)
	}
	if got := rec.Header().Get(htmx.ReswapResponseHeader); got != "innerHTML" {
		t.Errorf("HX-Reswap = %q, want innerHTML", got)
	}
}
