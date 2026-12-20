package docs

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"

	"github.com/gatralaya/framework/internal/framework/core"
)

// Handler menangani halaman dokumentasi.
type Handler struct {
	page    *template.Template
	baseURL string
}

// NewHandler membuat handler docs.
func NewHandler() *Handler {
	return &Handler{page: parsePage()}
}

// WithBaseURL configures absolute URLs used by rendered page metadata.
func (h *Handler) WithBaseURL(baseURL string) *Handler {
	h.baseURL = baseURL
	return h
}

// docsIndex meredirect ke halaman docs bawaan.
func (h *Handler) docsIndex(w http.ResponseWriter, r *http.Request) {
	language := framework.Resolve(r)
	if !isDocsLanguage(language) {
		language = defaultDocsLanguage
	}
	http.Redirect(w, r, docsPath(language, DefaultSlug(language)), http.StatusFound)
}

// docsLegacyPage mempertahankan URL lama dan mengalihkannya ke URL berbahasa.
func (h *Handler) docsLegacyPage(w http.ResponseWriter, r *http.Request) {
	language := framework.Resolve(r)
	if !isDocsLanguage(language) {
		language = defaultDocsLanguage
	}
	slug := r.PathValue("slug")
	if _, ok := FindPage(language, slug); !ok {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, docsPath(language, slug), http.StatusFound)
}

// docsPage merender konten dokumentasi di server sebelum React mengambil alih UI.
func (h *Handler) docsPage(w http.ResponseWriter, r *http.Request) {
	language := r.PathValue("lang")
	if !isDocsLanguage(language) {
		http.NotFound(w, r)
		return
	}
	slug := r.PathValue("slug")
	if slug == "" {
		slug = DefaultSlug(language)
	}
	doc, ok := FindPage(language, slug)
	if !ok {
		http.NotFound(w, r)
		return
	}
	h.render(w, r, language, doc)
}

func (h *Handler) render(w http.ResponseWriter, r *http.Request, language string, doc DocPage) {
	userID, _ := framework.CurrentUser(r)
	http.SetCookie(w, &http.Cookie{
		Name:     "gatra_lang",
		Value:    language,
		Path:     "/",
		MaxAge:   31536000,
		SameSite: http.SameSiteLaxMode,
	})
	view := PageView(doc)
	initial := map[string]any{
		"path":     docsPath(language, doc.Slug),
		"lang":     language,
		"menu":     framework.MenuForUser(userID),
		"brand":    framework.Brand(),
		"sections": Catalog(language),
		"current":  view,
	}
	data, err := json.Marshal(initial)
	if err != nil {
		log.Printf("docs marshal initial: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	title := doc.Title + " — " + framework.T(language, "docs.brand")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	page := struct {
		Title       string
		Description string
		Sections    []DocSection
		Current     DocPageView
		Language    string
		Slug        string
		Brand       framework.BrandConfig
		OGImage     string
		InitialData template.JS
		framework.PageData
	}{
		Title:       title,
		Description: doc.Description,
		Sections:    Catalog(language),
		Current:     view,
		Language:    language,
		Slug:        doc.Slug,
		Brand:       framework.Brand(),
		OGImage:     framework.OGImageURL(h.baseURL),
		InitialData: template.JS(data),
		PageData:    framework.PageData{Lang: language},
	}
	if err := h.page.ExecuteTemplate(w, "index.gohtml", page); err != nil {
		log.Printf("render docs page: %v", err)
	}
}

// docsAPI mengembalikan data halaman docs sebagai JSON.
func (h *Handler) docsAPI(w http.ResponseWriter, r *http.Request) {
	language := r.PathValue("lang")
	h.docsAPIForLanguage(w, r, language)
}

// docsSearchAPI mencari halaman dokumentasi dalam bahasa yang dipilih.
func (h *Handler) docsSearchAPI(w http.ResponseWriter, r *http.Request) {
	language := r.PathValue("lang")
	if !isDocsLanguage(language) {
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.docs_not_found"))
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{
		"results": Search(language, r.URL.Query().Get("q")),
	})
}

// docsLegacyAPI mempertahankan endpoint API lama dengan bahasa pilihan pengguna.
func (h *Handler) docsLegacyAPI(w http.ResponseWriter, r *http.Request) {
	language := framework.Resolve(r)
	if !isDocsLanguage(language) {
		language = defaultDocsLanguage
	}
	h.docsAPIForLanguage(w, r, language)
}

func (h *Handler) docsAPIForLanguage(w http.ResponseWriter, r *http.Request, language string) {
	if !isDocsLanguage(language) {
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.docs_not_found"))
		return
	}
	slug := r.PathValue("slug")
	doc, ok := FindPage(language, slug)
	if !ok {
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(language, "err.docs_not_found"))
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{
		"lang":     language,
		"sections": Catalog(language),
		"current":  PageView(doc),
	})
}

func docsPath(language, slug string) string {
	return "/docs/" + language + "/" + slug
}
