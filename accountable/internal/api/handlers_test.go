package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

// chdirModuleRoot moves the working directory to the module root (accountable/)
// so the default webDir ("web") resolves. go test runs with cwd set to the
// package directory, so we climb two levels from internal/api.
func chdirModuleRoot(t *testing.T) {
	t.Helper()
	prev, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(filepath.Join("..", "..")); err != nil {
		t.Fatalf("chdir to module root: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(prev) })
}

func newTestMux() *http.ServeMux {
	mux := http.NewServeMux()
	RegisterRoutes(mux)
	return mux
}

// expectedStatus returns 200 when the file is present under web/ and 404 when
// it is absent. The frontend files belong to a later phase, so the foundation
// phase must serve whatever exists and 404 the rest.
func expectedStatus(relPath string) int {
	if _, err := os.Stat(filepath.Join("web", relPath)); err == nil {
		return http.StatusOK
	}
	return http.StatusNotFound
}

func TestIndexAndStaticRoutes(t *testing.T) {
	chdirModuleRoot(t)
	mux := newTestMux()

	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{name: "index serves page or 404 when absent", path: "/", wantStatus: expectedStatus("index.html")},
		{name: "static existing-or-absent file", path: "/static/style.css", wantStatus: expectedStatus("style.css")},
		{name: "static missing file is 404", path: "/static/does-not-exist.css", wantStatus: http.StatusNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("GET %s: status = %d, want %d", tc.path, rec.Code, tc.wantStatus)
			}
		})
	}
}

func TestStaticRejectsDotDot(t *testing.T) {
	chdirModuleRoot(t)
	mux := newTestMux()

	for _, p := range []string{"/static/../go.mod", "/static/..%2Fgo.mod", "/static/..%2F..%2Fetc%2Fpasswd"} {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code == http.StatusOK {
			t.Fatalf("GET %s returned 200; traversal must be rejected", p)
		}
		if strings.Contains(rec.Body.String(), "module accountable") || strings.Contains(rec.Body.String(), "root:") {
			t.Fatalf("GET %s leaked file contents", p)
		}
	}
}

func TestInvalidJSONReturnsJSONError(t *testing.T) {
	chdirModuleRoot(t)
	mux := newTestMux()

	req := httptest.NewRequest(http.MethodPost, "/api/organizations", strings.NewReader("{not-json"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid JSON: status = %d, want 400 (body: %s)", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	if !strings.Contains(rec.Body.String(), `"error"`) {
		t.Fatalf("400 body = %q, want {\"error\":...}", rec.Body.String())
	}
}
