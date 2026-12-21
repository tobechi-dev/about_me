package server

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/tobechi-dev/about_me.git/web"
)

// newStaticHandler serves files from the embedded static filesystem. Directory
// listings are disabled, and only a URL whose version query matches the
// embedded content hash receives immutable caching.
func newStaticHandler(assets *web.Assets) http.Handler {
	fileServer := http.FileServer(http.FS(assets.FS()))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		relative := strings.TrimPrefix(r.URL.Path, "/")
		if strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		if info, err := fs.Stat(assets.FS(), relative); err == nil && info.IsDir() {
			// Avoid FileServer's directory redirect and return 404 for directory
			// paths such as /static/css.
			http.NotFound(w, r)
			return
		}

		version, known := assets.Version(relative)
		if known && r.URL.Query().Get("v") == version {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=3600")
		}
		// Set the font MIME type explicitly so delivery does not depend on the
		// host's /etc/mime.types table.
		if strings.HasSuffix(relative, ".woff2") {
			w.Header().Set("Content-Type", "font/woff2")
		}

		fileServer.ServeHTTP(w, r)
	})
}
