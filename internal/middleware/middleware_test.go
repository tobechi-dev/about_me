package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	chimw "github.com/go-chi/chi/v5/middleware"
)

func TestRequestIDEchoedInResponseHeader(t *testing.T) {
	var contextID string
	handler := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contextID = chimw.GetReqID(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))

	headerID := rec.Header().Get(chimw.RequestIDHeader)
	if headerID == "" {
		t.Fatal("X-Request-Id response header is empty")
	}
	if headerID != contextID {
		t.Errorf("X-Request-Id header = %q, context id = %q", headerID, contextID)
	}
}

func TestSecurityHeaders(t *testing.T) {
	for _, production := range []bool{false, true} {
		name := "development"
		if production {
			name = "production"
		}
		t.Run(name, func(t *testing.T) {
			handler := SecurityHeaders(production)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}))

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))

			wantHeaders := map[string]string{
				"Content-Security-Policy": contentSecurityPolicy,
				"X-Content-Type-Options":  "nosniff",
				"X-Frame-Options":         "DENY",
				"Referrer-Policy":         "strict-origin-when-cross-origin",
			}
			for key, want := range wantHeaders {
				if got := rec.Header().Get(key); got != want {
					t.Errorf("%s = %q, want %q", key, got, want)
				}
			}

			hsts := rec.Header().Get("Strict-Transport-Security")
			if production && hsts == "" {
				t.Error("Strict-Transport-Security is empty in production")
			}
			if !production && hsts != "" {
				t.Errorf("Strict-Transport-Security = %q in development, want empty", hsts)
			}
		})
	}
}

func TestRequestLoggerRecordsRequestDetails(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))

	handler := chimw.RequestID(RequestLogger(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write([]byte("short and stout"))
	})))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/some/path?token=secret", nil)
	handler.ServeHTTP(rec, req)

	var entry map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(logs.Bytes()), &entry); err != nil {
		t.Fatalf("parse log entry %q: %v", logs.String(), err)
	}

	if entry["msg"] != "http request" {
		t.Errorf("msg = %v, want http request", entry["msg"])
	}
	if entry["method"] != "GET" {
		t.Errorf("method = %v, want GET", entry["method"])
	}
	if entry["path"] != "/some/path" {
		t.Errorf("path = %v, want /some/path (query string must not be logged)", entry["path"])
	}
	if entry["status"] != float64(http.StatusTeapot) {
		t.Errorf("status = %v, want %d", entry["status"], http.StatusTeapot)
	}
	if entry["bytes"] != float64(len("short and stout")) {
		t.Errorf("bytes = %v, want %d", entry["bytes"], len("short and stout"))
	}
	if entry["request_id"] == "" {
		t.Error("request_id is empty")
	}
	if entry["level"] != "WARN" {
		t.Errorf("level = %v, want WARN for a 4xx response", entry["level"])
	}
}

func TestRecovererReturns500AndLogsStack(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))

	handler := chimw.RequestID(Recoverer(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/panic", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}

	logged := logs.String()
	for _, want := range []string{"panic recovered", "boom", "stack", "goroutine"} {
		if !strings.Contains(logged, want) {
			t.Errorf("log output does not contain %q: %s", want, logged)
		}
	}
}
