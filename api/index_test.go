package handler

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestAllProgramEndpoints(t *testing.T) {
	for i := 1; i <= 12; i++ {
		path := fmt.Sprintf("/%d", i)
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()

		Handler(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: expected status 200, got %d", path, rec.Code)
		}

		if got := rec.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
			t.Errorf("GET %s: expected Content-Type text/plain; charset=utf-8, got %q", path, got)
		}

		if got := rec.Header().Get("Cache-Control"); got != cacheControlHeader {
			t.Errorf("GET %s: expected Cache-Control %q, got %q", path, cacheControlHeader, got)
		}

		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("GET %s: expected X-Content-Type-Options nosniff, got %q", path, got)
		}

		expected, err := os.ReadFile(filepath.Join("..", "programs", fmt.Sprintf("%d.go", i)))
		if err != nil {
			t.Fatalf("failed to read programs/%d.go: %v", i, err)
		}

		if !bytes.Equal(rec.Body.Bytes(), expected) {
			t.Errorf("GET %s: response body does not match programs/%d.go", path, i)
		}
	}
}

func TestInvalidRoutesAndPathTraversal(t *testing.T) {
	invalidPaths := []string{
		"/",
		"/0",
		"/13",
		"/01",
		"/1/",
		"/1/extra",
		"/../programs/1.go",
		"/..%2Fprograms%2F1.go",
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

func TestUnsupportedMethods(t *testing.T) {
	methods := []string{
		http.MethodPost,
		http.MethodPut,
		http.MethodDelete,
		http.MethodPatch,
		http.MethodHead,
		http.MethodOptions,
	}

	for _, method := range methods {
		req := httptest.NewRequest(method, "/1", nil)
		rec := httptest.NewRecorder()

		Handler(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s /1: expected status 405, got %d", method, rec.Code)
		}
		if allow := rec.Header().Get("Allow"); allow != http.MethodGet {
			t.Errorf("%s /1: expected Allow header GET, got %q", method, allow)
		}
	}
}
