package docs

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"

	"github.com/gatralaya/framework/internal/framework"
)

// Handler menangani halaman dokumentasi.
type Handler struct {
	page *template.Template
}

// NewHandler membuat handler docs.
func NewHandler() *Handler {
	return &Handler{page: parsePage()}
}

// docsIndex meredirect ke halaman docs bawaan.
func (h *Handler) docsIndex(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/docs/"+DefaultSlug(), http.StatusFound)
}

// docsPage merender halaman dokumentasi (SSR shell + hidrasi React).
func (h *Handler) docsPage(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if slug == "" {
		slug = DefaultSlug()
	}
	doc, ok := FindPage(slug)
	if !ok {
		http.NotFound(w, r)
		return
	}
	h.render(w, r, doc)
}

func (h *Handler) render(w http.ResponseWriter, r *http.Request, doc DocPage) {
	lang := framework.Resolve(r)
	view := PageView(doc)
	initial := map[string]any{
		"path":     "/docs/" + doc.Slug,
		"lang":     lang,
		"menu":     framework.Menu(),
		"brand":    framework.Brand(),
		"sections": Catalog(),
		"current":  view,
	}
	data, err := json.Marshal(initial)
	if err != nil {
		log.Printf("docs marshal initial: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	title := doc.Title + " — " + framework.T(lang, "docs.brand")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	page := struct {
		Title       string
		Description string
		Sections    []DocSection
		Current     DocPageView
		InitialData template.JS
		framework.PageData
	}{
		Title:       title,
		Description: doc.Description,
		Sections:    Catalog(),
		Current:     view,
		InitialData: template.JS(data),
		PageData:    framework.PageData{Lang: lang},
	}
	if err := h.page.ExecuteTemplate(w, "index.gohtml", page); err != nil {
		log.Printf("render docs page: %v", err)
	}
}

// docsAPI mengembalikan data halaman docs sebagai JSON.
func (h *Handler) docsAPI(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	doc, ok := FindPage(slug)
	if !ok {
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.docs_not_found"))
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{
		"sections": Catalog(),
		"current":  PageView(doc),
	})
}
