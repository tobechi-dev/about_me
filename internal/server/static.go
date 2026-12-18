package server

import (
	"io/fs"
	"net/http"
	"strings"
)

// newStaticHandler serves files from the embedded static filesystem. Directory
// listings are disabled, and cache lifetime depends on whether the request uses
// a content-versioned URL (the query parameter appended by web.Assets.URL).
func newStaticHandler(assets fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(assets))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}

		if r.URL.Query().Get("v") != "" {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=3600")
		}

		fileServer.ServeHTTP(w, r)
	})
}
