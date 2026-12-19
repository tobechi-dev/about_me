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

func TestRequestIDIgnoresClientSuppliedHeader(t *testing.T) {
	var contextID string
	handler := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contextID = chimw.GetReqID(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set(chimw.RequestIDHeader, "client-supplied-id")
	handler.ServeHTTP(rec, req)

	headerID := rec.Header().Get(chimw.RequestIDHeader)
	if headerID == "" || headerID == "client-supplied-id" {
		t.Errorf("X-Request-Id = %q, want a fresh server-generated id", headerID)
	}
	if contextID != headerID {
		t.Errorf("context id = %q, response header = %q", contextID, headerID)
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

	handler := chimw.RequestID(Recoverer(logger, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

func TestRecovererUsesErrorHandler(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))
	called := false

	handler := Recoverer(logger, func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("custom error response"))
	})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/panic", nil))

	if !called {
		t.Fatal("error handler was not called")
	}
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if got := rec.Body.String(); got != "custom error response" {
		t.Errorf("body = %q, want custom error response", got)
	}
}

func TestRequestLoggerDoesNotReportAbortedRequestAs200(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))

	handler := chimw.RequestID(RequestLogger(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(http.ErrAbortHandler)
	})))

	func() {
		defer func() {
			if recovered := recover(); recovered != http.ErrAbortHandler {
				t.Fatalf("recover() = %v, want http.ErrAbortHandler", recovered)
			}
		}()
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/abort", nil))
	}()

	var entry map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(logs.Bytes()), &entry); err != nil {
		t.Fatalf("parse log entry %q: %v", logs.String(), err)
	}
	if got := entry["status"]; got != float64(0) {
		t.Errorf("status = %v, want 0 for an aborted request", got)
	}
}
