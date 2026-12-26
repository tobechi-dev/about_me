package web

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

func TestNewAssetsIndexesEmbeddedFiles(t *testing.T) {
	assets, err := NewAssets()
	if err != nil {
		t.Fatalf("NewAssets() error = %v", err)
	}

	for _, path := range []string{
		"css/app.css",
		"js/htmx.min.js",
		"js/nav.js",
		"fonts/fraunces-latin-wght-normal.woff2",
		"fonts/manrope-latin-wght-normal.woff2",
		"fonts/ibm-plex-mono-latin-400-normal.woff2",
		"fonts/ibm-plex-mono-latin-500-normal.woff2",
		"fonts/fraunces.LICENSE.txt",
		"fonts/manrope.LICENSE.txt",
		"fonts/ibm-plex-mono.LICENSE.txt",
		"images/og-image.png",
	} {
		if _, err := fs.Stat(assets.FS(), path); err != nil {
			t.Errorf("embedded asset %q: %v", path, err)
		}
	}
}

func TestAssetsURLAddsContentVersion(t *testing.T) {
	assets, err := NewAssets()
	if err != nil {
		t.Fatalf("NewAssets() error = %v", err)
	}

	versionPattern := regexp.MustCompile(`^/static/css/app\.css\?v=[0-9a-f]{12}$`)
	if got := assets.URL("/static/css/app.css"); !versionPattern.MatchString(got) {
		t.Errorf("URL(/static/css/app.css) = %q, want a versioned URL", got)
	}

	navVersionPattern := regexp.MustCompile(`^/static/js/nav\.js\?v=[0-9a-f]{12}$`)
	if got := assets.URL("/static/js/nav.js"); !navVersionPattern.MatchString(got) {
		t.Errorf("URL(/static/js/nav.js) = %q, want a versioned URL", got)
	}

	ogImageVersionPattern := regexp.MustCompile(`^/static/images/og-image\.png\?v=[0-9a-f]{12}$`)
	if got := assets.URL("/static/images/og-image.png"); !ogImageVersionPattern.MatchString(got) {
		t.Errorf("URL(/static/images/og-image.png) = %q, want a versioned URL", got)
	}

	version, ok := assets.Version("css/app.css")
	if !ok {
		t.Fatal("Version(css/app.css) is missing")
	}
	if got := assets.URL("/static/css/app.css"); got != "/static/css/app.css?v="+version {
		t.Errorf("URL(/static/css/app.css) = %q, want version %q", got, version)
	}

	if got, want := assets.URL("/not-static/app.css"), "/not-static/app.css"; got != want {
		t.Errorf("URL(/not-static/app.css) = %q, want %q", got, want)
	}
	if got, want := assets.URL("/static/images/missing.png"), "/static/images/missing.png"; got != want {
		t.Errorf("URL(unknown asset) = %q, want %q", got, want)
	}
}

func TestCompiledCSSIncludesResponsiveNavigationStates(t *testing.T) {
	assets, err := NewAssets()
	if err != nil {
		t.Fatalf("NewAssets() error = %v", err)
	}
	css, err := fs.ReadFile(assets.FS(), "css/app.css")
	if err != nil {
		t.Fatalf("read css/app.css: %v", err)
	}

	for _, want := range []string{
		".has-js .nav-toggle{display:inline-flex}",
		".has-js .site-nav-panel{",
		".has-js .site-nav-panel.is-open{",
		".nav-toggle[aria-expanded=true]",
		".nav-link,.nav-toggle,.nav-toggle-line,.site-nav-panel,.site-nav-link{transition:none!important}",
	} {
		if !strings.Contains(string(css), want) {
			t.Errorf("compiled CSS does not contain %q", want)
		}
	}
}
