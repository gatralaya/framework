package docs

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDocsIndexRedirect(t *testing.T) {
	h := NewHandler()
	req := httptest.NewRequest(http.MethodGet, "/docs", nil)
	w := httptest.NewRecorder()
	h.docsIndex(w, req)
	res := w.Result()
	if res.StatusCode != http.StatusFound {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusFound)
	}
	loc := res.Header.Get("Location")
	if !strings.HasPrefix(loc, "/docs/") {
		t.Fatalf("location = %q", loc)
	}
}

func TestDocsPageNotFound(t *testing.T) {
	h := NewHandler()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /docs/{slug}", h.docsPage)
	req := httptest.NewRequest(http.MethodGet, "/docs/does-not-exist", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Result().StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Result().StatusCode)
	}
}

func TestDocsPageOK(t *testing.T) {
	h := NewHandler()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /docs/{slug}", h.docsPage)
	req := httptest.NewRequest(http.MethodGet, "/docs/"+DefaultSlug(), nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	res := w.Result()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.StatusCode)
	}
	body := w.Body.String()
	if !strings.Contains(body, `id="app"`) {
		t.Fatalf("missing app mount")
	}
	if !strings.Contains(body, `window.__INITIAL_DATA__`) {
		t.Fatalf("missing initial data")
	}
	if !strings.Contains(body, `/static/js/docs.js`) {
		t.Fatalf("missing docs bundle script")
	}
}

func TestDocsAPI(t *testing.T) {
	h := NewHandler()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/docs/{slug}", h.docsAPI)
	req := httptest.NewRequest(http.MethodGet, "/api/docs/"+DefaultSlug(), nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Result().StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Result().StatusCode)
	}
	ct := w.Result().Header.Get("Content-Type")
	if !strings.Contains(ct, "application/json") {
		t.Fatalf("content-type = %q", ct)
	}
	body := w.Body.String()
	if !strings.Contains(body, `"current"`) || !strings.Contains(body, `"sections"`) {
		t.Fatalf("unexpected body: %s", body[:120])
	}
}
