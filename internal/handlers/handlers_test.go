package handlers

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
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

func TestHomeRendersPortfolioContent(t *testing.T) {
	h := newTestHandlers(t)
	rec := httptest.NewRecorder()
	h.Home(rec, httptest.NewRequest("GET", "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	body := rec.Body.String()
	const (
		wantTitle       = "Tobechi | Backend Engineer"
		wantDescription = "Backend engineer building backend systems, APIs, integrations, data workflows, and reusable infrastructure. Selected work, engineering approach, and contact."
	)
	for _, want := range []string{
		`<html lang="en">`,
		"<title>" + wantTitle + "</title>",
		`property="og:title"`,
		`property="og:description"`,
		"Backend Engineer building systems that solve real problems.",
		"Independent projects",
		"Open-source contributions",
		"Engineering approach",
		"Technologies",
		"Practical backend engineering",
		"Let's talk about backend systems.",
		"PaidInk",
		"PlugHub",
		"Yantra",
		"Soter",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("homepage does not contain %q", want)
		}
	}

	// The document title, meta description, Open Graph, and Twitter values must agree.
	if got := strings.Count(body, wantTitle); got != 3 {
		t.Errorf("title appears %d times, want 3 (title, og:title, and twitter:title)", got)
	}
	if got := strings.Count(body, wantDescription); got != 3 {
		t.Errorf("description appears %d times, want 3 (description, og:description, and twitter:description)", got)
	}
	if got := strings.Count(body, "<h1"); got != 1 {
		t.Errorf("homepage has %d h1 elements, want 1", got)
	}

	for _, id := range []string{"work", "approach", "about", "contact"} {
		if !strings.Contains(body, `href="/#`+id+`"`) {
			t.Errorf("navigation is missing a link to #%s", id)
		}
		if !strings.Contains(body, `id="`+id+`"`) {
			t.Errorf("homepage is missing the #%s section", id)
		}
	}
	if strings.Contains(body, `href="#"`) {
		t.Error("homepage contains a placeholder href=\"#\" link")
	}

	// External anchors must be limited to verified project and profile
	// destinations. Internal links are checked through the section ids above;
	// canonical and social metadata URLs are checked separately.
	allowedExternal := map[string]bool{
		"https://paidink.app":                              true,
		"https://plughub.devs.li/":                         true,
		"https://github.com/akyourowngames/Yantra/pull/39": true,
		"https://github.com/akyourowngames/Yantra/pull/31": true,
		"https://github.com/Pulsefy/Soter/pull/507":        true,
		"https://github.com/tobechi-dev":                   true,
	}
	seenExternal := map[string]bool{}
	linkPattern := regexp.MustCompile(`<a\b[^>]*\bhref="(https?://[^"]+)"`)
	for _, match := range linkPattern.FindAllStringSubmatch(body, -1) {
		href := match[1]
		if !allowedExternal[href] {
			t.Errorf("homepage contains unverified external link %q", href)
		}
		seenExternal[href] = true
	}
	for href := range allowedExternal {
		if !seenExternal[href] {
			t.Errorf("homepage is missing external link %q", href)
		}
	}
}

func TestHomeRendersSocialMetadata(t *testing.T) {
	h := newTestHandlers(t)
	rec := httptest.NewRecorder()
	h.Home(rec, httptest.NewRequest("GET", "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()

	for _, want := range []string{
		`<link rel="canonical" href="https://etobechi.vercel.app/">`,
		`<meta property="og:type" content="website">`,
		`<meta property="og:site_name" content="Tobechi">`,
		`<meta property="og:locale" content="en_US">`,
		`<meta property="og:url" content="https://etobechi.vercel.app/">`,
		`<meta property="og:image:type" content="image/png">`,
		`<meta property="og:image:width" content="1448">`,
		`<meta property="og:image:height" content="1086">`,
		`<meta property="og:image:alt" content="Hand-drawn portrait of a person resting their face on their hand, wearing a yellow cross necklace.">`,
		`<meta name="twitter:card" content="summary_large_image">`,
		`<meta name="twitter:image:alt" content="Hand-drawn portrait of a person resting their face on their hand, wearing a yellow cross necklace.">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("homepage metadata does not contain %q", want)
		}
	}

	ogImage := regexp.MustCompile(`<meta property="og:image" content="(https://etobechi\.vercel\.app/static/images/og-image\.png\?v=[0-9a-f]{12})">`).FindStringSubmatch(body)
	if ogImage == nil {
		t.Fatal("homepage is missing the fully qualified versioned og:image metadata")
	}
	twitterImage := regexp.MustCompile(`<meta name="twitter:image" content="(https://etobechi\.vercel\.app/static/images/og-image\.png\?v=[0-9a-f]{12})">`).FindStringSubmatch(body)
	if twitterImage == nil {
		t.Fatal("homepage is missing the fully qualified versioned twitter:image metadata")
	}
	if ogImage[1] != twitterImage[1] {
		t.Errorf("og:image = %q, twitter:image = %q; want the same URL", ogImage[1], twitterImage[1])
	}
}

func TestHomeRendersResponsiveNavigation(t *testing.T) {
	h := newTestHandlers(t)
	rec := httptest.NewRecorder()
	h.Home(rec, httptest.NewRequest("GET", "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()

	for _, want := range []string{
		`<header class="site-header">`,
		`<nav aria-label="Primary" class="hidden md:block">`,
		`<ul class="flex items-center gap-x-5">`,
		`<button type="button" id="site-menu-toggle" class="nav-toggle md:hidden" aria-expanded="false" aria-controls="site-menu" aria-label="Open menu">`,
		`<div id="site-menu" class="site-nav-panel md:hidden">`,
		`<ul class="site-nav-list">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("homepage navigation does not contain %q", want)
		}
	}

	for _, class := range []string{"nav-link", "site-nav-link"} {
		if got := strings.Count(body, `class="`+class+`"`); got != 4 {
			t.Errorf("homepage has %d %q links, want 4", got, class)
		}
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
