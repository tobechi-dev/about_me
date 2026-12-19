// Package web owns the static assets embedded in the application binary.
package web

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"strings"
)

const staticPrefix = "/static/"

//go:embed static
var embeddedStatic embed.FS

// Assets provides read-only access to the embedded static files and to
// content-addressed URLs for them.
type Assets struct {
	fsys     fs.FS
	versions map[string]string
}

// NewAssets indexes the embedded static files and computes a short content hash
// for each one. The hash is used as a query parameter so assets can be cached
// indefinitely without becoming stale after a deployment.
func NewAssets() (*Assets, error) {
	fsys, err := fs.Sub(embeddedStatic, "static")
	if err != nil {
		return nil, fmt.Errorf("open embedded static assets: %w", err)
	}

	versions := make(map[string]string)
	err = fs.WalkDir(fsys, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}

		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return fmt.Errorf("read asset %q: %w", path, err)
		}
		sum := sha256.Sum256(data)
		versions[path] = hex.EncodeToString(sum[:])[:12]
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("index static assets: %w", err)
	}

	return &Assets{fsys: fsys, versions: versions}, nil
}

// FS returns the static filesystem rooted at the static directory.
func (a *Assets) FS() fs.FS {
	return a.fsys
}

// Version returns the content version for a path relative to the static
// directory, such as "css/app.css".
func (a *Assets) Version(relativePath string) (string, bool) {
	version, ok := a.versions[relativePath]
	return version, ok
}

// URL returns a versioned URL for an embedded asset. Paths outside /static/ and
// unknown paths are returned unchanged.
func (a *Assets) URL(path string) string {
	relative, ok := strings.CutPrefix(path, staticPrefix)
	if !ok {
		return path
	}
	version, ok := a.Version(relative)
	if !ok {
		return path
	}
	return path + "?v=" + version
}
