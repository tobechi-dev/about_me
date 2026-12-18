// Package htmx centralises the HTTP header names and request detection rules
// used by the application. Handlers should not need to inspect raw header
// strings.
package htmx

import (
	"net/http"
	"strings"
)

const (
	// RequestHeader is set to "true" by htmx for AJAX requests.
	RequestHeader = "HX-Request"
	// HistoryRestoreRequestHeader is set when htmx restores a history entry.
	HistoryRestoreRequestHeader = "HX-History-Restore-Request"
	// TargetHeader contains the id of the element being targeted.
	TargetHeader = "HX-Target"

	// RetargetResponseHeader overrides the element htmx swaps into.
	RetargetResponseHeader = "HX-Retarget"
	// ReswapResponseHeader overrides how htmx swaps the response.
	ReswapResponseHeader = "HX-Reswap"
)

// IsRequest reports whether the request was issued by htmx.
func IsRequest(r *http.Request) bool {
	return strings.EqualFold(strings.TrimSpace(r.Header.Get(RequestHeader)), "true")
}

// IsHistoryRestoreRequest reports whether htmx is restoring a history entry.
func IsHistoryRestoreRequest(r *http.Request) bool {
	return strings.EqualFold(strings.TrimSpace(r.Header.Get(HistoryRestoreRequestHeader)), "true")
}

// IsFragmentRequest reports whether a partial HTML fragment should be returned.
// History restoration receives a complete page because it replaces the document
// rather than a targeted region.
func IsFragmentRequest(r *http.Request) bool {
	return IsRequest(r) && !IsHistoryRestoreRequest(r)
}
