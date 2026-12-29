package handler

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestAllProgramRoutes(t *testing.T) {
	for i := 1; i <= 14; i++ {
		id := strconv.Itoa(i)
		req := httptest.NewRequest(http.MethodGet, "/"+id, nil)
		rec := httptest.NewRecorder()

		Handler(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET /%s: expected status 200, got %d", id, rec.Code)
		}

		if got := rec.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
			t.Errorf("GET /%s: expected Content-Type text/plain; charset=utf-8, got %q", id, got)
		}

		if got := rec.Header().Get("Cache-Control"); got != cacheControlHeader {
			t.Errorf("GET /%s: expected Cache-Control %q, got %q", id, cacheControlHeader, got)
		}

		body := rec.Body.String()
		expected := programs[id]
		if body != expected {
			t.Errorf("GET /%s: body mismatch\ngot:\n%q\nwant:\n%q", id, body, expected)
		}

		if strings.HasPrefix(body, "{") || strings.HasPrefix(body, "<") || strings.HasPrefix(body, `"`) {
			t.Errorf("GET /%s: unexpected JSON/HTML/quoted wrapper in response", id)
		}
	}
}

func TestInvalidIDsReturn404(t *testing.T) {
	invalidPaths := []string{
		"/",
		"/0",
		"/15",
		"/01",
		"/1/",
		"/1/extra",
		"/../1",
		"/api/index",
		"/abc",
	}

	for _, path := range invalidPaths {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()

		Handler(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s: expected status 404, got %d", path, rec.Code)
		}
	}
}

func TestUnsupportedMethodsReturn405(t *testing.T) {
	methods := []string{
		http.MethodPost,
		http.MethodPut,
		http.MethodDelete,
		http.MethodPatch,
		http.MethodHead,
		http.MethodOptions,
	}

	for _, method := range methods {
		req := httptest.NewRequest(method, "/11", nil)
		rec := httptest.NewRecorder()

		Handler(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s /11: expected status 405, got %d", method, rec.Code)
		}
		if allow := rec.Header().Get("Allow"); allow != http.MethodGet {
			t.Errorf("%s /11: expected Allow header GET, got %q", method, allow)
		}
	}
}
