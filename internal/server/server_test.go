package server

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/tobechi-dev/about_me.git/internal/config"
	"github.com/tobechi-dev/about_me.git/internal/handlers"
	"github.com/tobechi-dev/about_me.git/internal/htmx"
	"github.com/tobechi-dev/about_me.git/internal/render"
	"github.com/tobechi-dev/about_me.git/web"
)

func newTestRouter(t *testing.T, production bool) http.Handler {
	t.Helper()

	assets, err := web.NewAssets()
	if err != nil {
		t.Fatalf("web.NewAssets() error = %v", err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := config.Config{
		Host:        "127.0.0.1",
		Port:        8080,
		Environment: config.EnvironmentDevelopment,
		LogLevel:    slog.LevelInfo,
	}
	if production {
		cfg.Environment = config.EnvironmentProduction
	}
	return newRouter(cfg, logger, handlers.New(logger, render.New(logger, assets)), assets)
}

func TestHealthAndReadyRoutes(t *testing.T) {
	router := newTestRouter(t, false)

	for _, path := range []string{"/health", "/ready"} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", path, rec.Code)
		}
		if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
			t.Errorf("GET %s Content-Type = %q", path, got)
		}
		if got := rec.Header().Get("X-Request-Id"); got == "" {
			t.Errorf("GET %s missing X-Request-Id", path)
		}
		if got := rec.Header().Get("Content-Security-Policy"); got == "" {
			t.Errorf("GET %s missing Content-Security-Policy", path)
		}
		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("GET %s X-Content-Type-Options = %q, want nosniff", path, got)
		}
		if got := rec.Header().Get("Strict-Transport-Security"); got != "" {
			t.Errorf("GET %s Strict-Transport-Security = %q in development, want empty", path, got)
		}
	}
}

func TestHomeRendersCompletePageAndVersionedAssets(t *testing.T) {
	router := newTestRouter(t, false)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()

	for _, want := range []string{
		"<!doctype html>",
		"<title>Tobechi | Backend Engineer</title>",
		`<main id="main" tabindex="-1">`,
		`name="htmx-config"`,
		`responseHandling`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("homepage does not contain %q", want)
		}
	}

	cssPattern := regexp.MustCompile(`href="/static/css/app\.css\?v=[0-9a-f]{12}"`)
	if !cssPattern.MatchString(body) {
		t.Error("homepage does not link to a versioned CSS asset")
	}
	htmxPattern := regexp.MustCompile(`src="/static/js/htmx\.min\.js\?v=[0-9a-f]{12}"`)
	if !htmxPattern.MatchString(body) {
		t.Error("homepage does not load a versioned local htmx asset")
	}
	navPattern := regexp.MustCompile(`src="/static/js/nav\.js\?v=[0-9a-f]{12}"`)
	if !navPattern.MatchString(body) {
		t.Error("homepage does not load a versioned local navigation script")
	}
	ogImagePattern := regexp.MustCompile(`property="og:image" content="https://etobechi\.vercel\.app/static/images/og-image\.png\?v=[0-9a-f]{12}"`)
	if !ogImagePattern.MatchString(body) {
		t.Error("homepage does not include the fully qualified versioned og:image URL")
	}
	if strings.Contains(body, "unpkg.com") || strings.Contains(body, "cdn.") {
		t.Error("homepage references an external CDN")
	}
	if got := rec.Header().Get("Vary"); !strings.Contains(got, "HX-Request") {
		t.Errorf("Vary = %q, want it to include HX-Request", got)
	}
}

func TestHomeReturnsFragmentForHTMX(t *testing.T) {
	router := newTestRouter(t, false)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set(htmx.RequestHeader, "true")
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, "<!doctype html>") || strings.Contains(body, "<html") {
		t.Error("htmx response contains document markup, want fragment")
	}
	if !strings.Contains(body, "Selected work") {
		t.Error("htmx fragment does not contain page content")
	}
}

func TestDesignSystemPreviewOnlyInDevelopment(t *testing.T) {
	devRouter := newTestRouter(t, false)
	devRec := httptest.NewRecorder()
	devRouter.ServeHTTP(devRec, httptest.NewRequest("GET", "/__design-system", nil))

	if devRec.Code != http.StatusOK {
		t.Fatalf("development status = %d, want 200", devRec.Code)
	}
	devBody := devRec.Body.String()
	for _, want := range []string{"<!doctype html>", "<title>Design System</title>", "Design system", "Typography", "Colour", "Components"} {
		if !strings.Contains(devBody, want) {
			t.Errorf("development preview does not contain %q", want)
		}
	}
	if got := devRec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("development preview Cache-Control = %q, want no-store", got)
	}

	prodRouter := newTestRouter(t, true)
	prodRec := httptest.NewRecorder()
	prodRouter.ServeHTTP(prodRec, httptest.NewRequest("GET", "/__design-system", nil))

	if prodRec.Code != http.StatusNotFound {
		t.Fatalf("production status = %d, want 404", prodRec.Code)
	}
	prodBody := prodRec.Body.String()
	if !strings.Contains(prodBody, "<!doctype html>") || !strings.Contains(prodBody, "Page not found") {
		t.Errorf("production response is not the standard 404 page: %q", prodBody)
	}
	if strings.Contains(prodBody, "Development preview / Internal") {
		t.Error("production response exposed the design system preview")
	}
	if got := prodRec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("production 404 Cache-Control = %q, want no-store", got)
	}
}

func TestStaticAssets(t *testing.T) {
	router := newTestRouter(t, false)
	assets, err := web.NewAssets()
	if err != nil {
		t.Fatalf("web.NewAssets() error = %v", err)
	}

	tests := []struct {
		name        string
		method      string
		target      string
		wantCode    int
		contentType string
		wantBody    string
		wantCache   string
	}{
		{
			name:        "css unversioned",
			method:      "GET",
			target:      "/static/css/app.css",
			wantCode:    http.StatusOK,
			contentType: "text/css",
			wantBody:    "tailwindcss",
			wantCache:   "public, max-age=3600",
		},
		{
			name:        "css matching version",
			method:      "GET",
			target:      assets.URL("/static/css/app.css"),
			wantCode:    http.StatusOK,
			contentType: "text/css",
			wantBody:    "tailwindcss",
			wantCache:   "public, max-age=31536000, immutable",
		},
		{
			name:        "css incorrect version",
			method:      "GET",
			target:      "/static/css/app.css?v=000000000000",
			wantCode:    http.StatusOK,
			contentType: "text/css",
			wantBody:    "tailwindcss",
			wantCache:   "public, max-age=3600",
		},
		{
			name:        "font unversioned",
			method:      "GET",
			target:      "/static/fonts/fraunces-latin-wght-normal.woff2",
			wantCode:    http.StatusOK,
			contentType: "font/woff2",
			wantCache:   "public, max-age=3600",
		},
		{
			name:        "font matching version",
			method:      "GET",
			target:      assets.URL("/static/fonts/fraunces-latin-wght-normal.woff2"),
			wantCode:    http.StatusOK,
			contentType: "font/woff2",
			wantCache:   "public, max-age=31536000, immutable",
		},
		{
			name:        "htmx matching version",
			method:      "GET",
			target:      assets.URL("/static/js/htmx.min.js"),
			wantCode:    http.StatusOK,
			contentType: "javascript",
			wantBody:    "htmx",
			wantCache:   "public, max-age=31536000, immutable",
		},
		{
			name:        "htmx",
			method:      "GET",
			target:      "/static/js/htmx.min.js",
			wantCode:    http.StatusOK,
			contentType: "javascript",
			wantBody:    "htmx",
			wantCache:   "public, max-age=3600",
		},
		{
			name:        "nav script matching version",
			method:      "GET",
			target:      assets.URL("/static/js/nav.js"),
			wantCode:    http.StatusOK,
			contentType: "javascript",
			wantBody:    "site-menu-toggle",
			wantCache:   "public, max-age=31536000, immutable",
		},
		{
			name:        "nav script unversioned",
			method:      "GET",
			target:      "/static/js/nav.js",
			wantCode:    http.StatusOK,
			contentType: "javascript",
			wantBody:    "site-menu-toggle",
			wantCache:   "public, max-age=3600",
		},
		{
			name:        "og image unversioned",
			method:      "GET",
			target:      "/static/images/og-image.png",
			wantCode:    http.StatusOK,
			contentType: "image/png",
			wantBody:    "\x89PNG\r\n\x1a\n",
			wantCache:   "public, max-age=3600",
		},
		{
			name:        "og image matching version",
			method:      "GET",
			target:      assets.URL("/static/images/og-image.png"),
			wantCode:    http.StatusOK,
			contentType: "image/png",
			wantBody:    "\x89PNG\r\n\x1a\n",
			wantCache:   "public, max-age=31536000, immutable",
		},
		{
			name:        "head css",
			method:      "HEAD",
			target:      "/static/css/app.css",
			wantCode:    http.StatusOK,
			contentType: "text/css",
			wantCache:   "public, max-age=3600",
		},
		{
			name:     "directory listing disabled",
			method:   "GET",
			target:   "/static/",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "directory path without slash",
			method:   "GET",
			target:   "/static/css",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "directory path with slash",
			method:   "GET",
			target:   "/static/css/",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "missing asset",
			method:   "GET",
			target:   "/static/js/missing.js",
			wantCode: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.target, nil))

			if rec.Code != tt.wantCode {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantCode)
			}
			if tt.contentType != "" && !strings.Contains(rec.Header().Get("Content-Type"), tt.contentType) {
				t.Errorf("Content-Type = %q, want it to contain %q", rec.Header().Get("Content-Type"), tt.contentType)
			}
			if tt.wantCache != "" && rec.Header().Get("Cache-Control") != tt.wantCache {
				t.Errorf("Cache-Control = %q, want %q", rec.Header().Get("Cache-Control"), tt.wantCache)
			}
			if tt.wantBody != "" && !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("body does not contain %q", tt.wantBody)
			}
			if tt.method == "HEAD" && rec.Body.Len() != 0 {
				t.Errorf("HEAD body length = %d, want 0", rec.Body.Len())
			}
		})
	}
}

func TestNotFoundRendersPage(t *testing.T) {
	router := newTestRouter(t, false)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest("GET", "/does-not-exist", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "<!doctype html>") || !strings.Contains(body, "Page not found") {
		t.Errorf("404 body missing page markup: %q", body)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	router := newTestRouter(t, false)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest("POST", "/health", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Method not allowed") {
		t.Error("405 body does not contain error title")
	}
}

func TestProductionAddsHSTS(t *testing.T) {
	router := newTestRouter(t, true)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest("GET", "/health", nil))

	if got := rec.Header().Get("Strict-Transport-Security"); got != "max-age=31536000; includeSubDomains" {
		t.Errorf("Strict-Transport-Security = %q, want HSTS header", got)
	}
}

func TestRunShutsDownWhenContextIsCancelled(t *testing.T) {
	assets, err := web.NewAssets()
	if err != nil {
		t.Fatalf("web.NewAssets() error = %v", err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := config.Config{Host: "127.0.0.1", Port: 0, Environment: config.EnvironmentDevelopment}
	srv := New(cfg, logger, assets)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan error, 1)
	go func() { done <- srv.Run(ctx) }()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run() error = %v, want nil after cancellation", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run() did not return after context cancellation")
	}
}

func TestRunReturnsListenError(t *testing.T) {
	assets, err := web.NewAssets()
	if err != nil {
		t.Fatalf("web.NewAssets() error = %v", err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := config.Config{Host: "invalid host name", Port: 8080, Environment: config.EnvironmentDevelopment}
	srv := New(cfg, logger, assets)

	if err := srv.Run(context.Background()); err == nil {
		t.Fatal("Run() error = nil, want a listen error")
	}
}
