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
	want := "/docs/id/" + DefaultSlug("id")
	if loc != want {
		t.Fatalf("location = %q, want %q", loc, want)
	}
}

func TestDocsIndexRedirectsToPreferredLanguage(t *testing.T) {
	h := NewHandler()
	req := httptest.NewRequest(http.MethodGet, "/docs", nil)
	req.AddCookie(&http.Cookie{Name: "gatra_lang", Value: "en"})
	w := httptest.NewRecorder()

	h.docsIndex(w, req)

	if got, want := w.Header().Get("Location"), "/docs/en/"+DefaultSlug("en"); got != want {
		t.Fatalf("redirect location = %q, want %q", got, want)
	}
}

func TestDocsPageNotFound(t *testing.T) {
	h := NewHandler()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /docs/{lang}/{slug}", h.docsPage)
	req := httptest.NewRequest(http.MethodGet, "/docs/id/does-not-exist", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Result().StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Result().StatusCode)
	}
}

func TestDocsPageOK(t *testing.T) {
	h := NewHandler().WithBaseURL("https://example.test")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /docs/{lang}/{slug}", h.docsPage)
	slug := DefaultSlug("en")
	req := httptest.NewRequest(http.MethodGet, "/docs/en/"+slug, nil)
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
	doc, ok := FindPage("en", slug)
	if !ok {
		t.Fatalf("missing docs page for %q", slug)
	}
	if !strings.Contains(body, `<article class="docs-prose mt-10">`+string(doc.HTML)+`</article>`) {
		t.Fatalf("rendered document content is missing from the HTML response")
	}
	if !strings.Contains(body, `window.__INITIAL_DATA__`) {
		t.Fatalf("missing initial data")
	}
	if !strings.Contains(body, `/static/js/docs.js`) {
		t.Fatalf("missing docs bundle script")
	}
	if !strings.Contains(body, `<html lang="en">`) {
		t.Fatalf("missing English document language")
	}
	if !strings.Contains(body, `<link rel="icon" type="image/svg+xml" href="/static/favicon.svg" />`) {
		t.Fatalf("missing favicon")
	}
	if !strings.Contains(body, `<meta property="og:image" content="https://example.test/static/og-image.png" />`) {
		t.Fatal("missing Open Graph image")
	}
	if !strings.Contains(body, `hreflang="id" href="/docs/id/`+slug+`"`) {
		t.Fatalf("missing Indonesian alternate URL")
	}
	if !strings.Contains(body, `hreflang="x-default" href="/docs/id/`+slug+`"`) {
		t.Fatalf("missing default alternate URL")
	}
	if got := res.Header.Get("Set-Cookie"); !strings.Contains(got, "gatra_lang=en") {
		t.Fatalf("language cookie = %q", got)
	}
}

func TestDocsAPI(t *testing.T) {
	h := NewHandler()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/docs/{lang}/{slug}", h.docsAPI)
	req := httptest.NewRequest(http.MethodGet, "/api/docs/en/"+DefaultSlug("en"), nil)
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
	if !strings.Contains(body, `"lang":"en"`) || !strings.Contains(body, `"current"`) || !strings.Contains(body, `"sections"`) {
		t.Fatalf("unexpected body: %s", body[:120])
	}
}

func TestDocsSearchAPI(t *testing.T) {
	h := NewHandler()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/docs/{lang}/search", h.docsSearchAPI)
	req := httptest.NewRequest(http.MethodGet, "/api/docs/id/search?q=Gatra", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Result().StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Result().StatusCode)
	}
	if !strings.Contains(w.Body.String(), `"results"`) {
		t.Fatalf("unexpected search body: %s", w.Body.String())
	}
}

func TestLegacyDocsPageRedirectsToPreferredLocale(t *testing.T) {
	h := NewHandler()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /docs/{slug}", h.docsLegacyPage)
	req := httptest.NewRequest(http.MethodGet, "/docs/introduction", nil)
	req.AddCookie(&http.Cookie{Name: "gatra_lang", Value: "en"})
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if got, want := w.Header().Get("Location"), "/docs/en/introduction"; got != want {
		t.Fatalf("redirect location = %q, want %q", got, want)
	}
}

func TestLegacyDocsAPIReturnsPreferredLanguage(t *testing.T) {
	h := NewHandler()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/docs/{slug}", h.docsLegacyAPI)
	req := httptest.NewRequest(http.MethodGet, "/api/docs/introduction", nil)
	req.AddCookie(&http.Cookie{Name: "gatra_lang", Value: "en"})
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Result().StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Result().StatusCode)
	}
	if !strings.Contains(w.Body.String(), `"lang":"en"`) {
		t.Fatalf("response does not use English: %s", w.Body.String())
	}
}

func TestDocsPageRejectsUnsupportedLanguage(t *testing.T) {
	h := NewHandler()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /docs/{lang}/{slug}", h.docsPage)
	req := httptest.NewRequest(http.MethodGet, "/docs/fr/introduction", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Result().StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Result().StatusCode)
	}
}
