package web

import (
	"io/fs"
	"regexp"
	"testing"
)

func TestNewAssetsIndexesEmbeddedFiles(t *testing.T) {
	assets, err := NewAssets()
	if err != nil {
		t.Fatalf("NewAssets() error = %v", err)
	}

	for _, path := range []string{"css/app.css", "js/htmx.min.js"} {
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
