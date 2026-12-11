package index

import (
	"encoding/xml"
	"log"
	"net/http"
	"strings"

	"github.com/gatralaya/framework/internal/modules/docs"
)

const sitemapNamespace = "http://www.sitemaps.org/schemas/sitemap/0.9"

type sitemapURLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	XMLNS   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Location string `xml:"loc"`
}

func (h *Handler) robots(w http.ResponseWriter, _ *http.Request) {
	baseURL := strings.TrimRight(h.cfg.BaseURL, "/")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("User-agent: Google-Extended\nAllow: /\n\nUser-agent: *\nAllow: /\n\nSitemap: " + baseURL + "/sitemap.xml\n"))
}

func (h *Handler) sitemap(w http.ResponseWriter, r *http.Request) {
	baseURL := strings.TrimRight(strings.TrimSpace(h.cfg.BaseURL), "/")
	if baseURL == "" {
		log.Printf("render sitemap: BASE_URL is empty")
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	urls := []sitemapURL{
		{Location: baseURL + "/"},
		{Location: baseURL + "/pricing"},
	}
	for _, language := range []string{"id", "en"} {
		for _, section := range docs.Catalog(language) {
			for _, item := range section.Items {
				urls = append(urls, sitemapURL{Location: baseURL + item.Href})
			}
		}
	}

	body, err := xml.Marshal(sitemapURLSet{
		XMLNS: sitemapNamespace,
		URLs:  urls,
	})
	if err != nil {
		log.Printf("render sitemap: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = w.Write(append([]byte(xml.Header), body...))
}
