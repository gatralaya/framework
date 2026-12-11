package index

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework/core"
)

func TestRobotsListsSitemapAndAllowsCrawling(t *testing.T) {
	handler := NewHandler(nil, framework.Config{BaseURL: "https://example.test/"})
	recorder := httptest.NewRecorder()
	handler.robots(recorder, httptest.NewRequest(http.MethodGet, "/robots.txt", nil))

	if got, want := recorder.Code, http.StatusOK; got != want {
		t.Fatalf("status = %d, want %d", got, want)
	}
	if got, want := recorder.Header().Get("Content-Type"), "text/plain; charset=utf-8"; got != want {
		t.Fatalf("content type = %q, want %q", got, want)
	}
	if got, want := recorder.Body.String(), "User-agent: Google-Extended\nAllow: /\n\nUser-agent: *\nAllow: /\n\nSitemap: https://example.test/sitemap.xml\n"; got != want {
		t.Fatalf("robots body = %q, want %q", got, want)
	}
}

func TestSitemapIncludesLandingAndLocalizedDocs(t *testing.T) {
	handler := NewHandler(nil, framework.Config{BaseURL: "https://example.test/"})
	recorder := httptest.NewRecorder()
	handler.sitemap(recorder, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))

	if got, want := recorder.Code, http.StatusOK; got != want {
		t.Fatalf("status = %d, want %d: %s", got, want, recorder.Body.String())
	}
	if got, want := recorder.Header().Get("Content-Type"), "application/xml; charset=utf-8"; got != want {
		t.Fatalf("content type = %q, want %q", got, want)
	}
	for _, want := range []string{
		`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`,
		"<loc>https://example.test/</loc>",
		"<loc>https://example.test/pricing</loc>",
		"<loc>https://example.test/docs/id/introduction</loc>",
		"<loc>https://example.test/docs/en/introduction</loc>",
		"</urlset>",
	} {
		if !strings.Contains(recorder.Body.String(), want) {
			t.Errorf("sitemap does not contain %q", want)
		}
	}
}
