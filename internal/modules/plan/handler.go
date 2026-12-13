// Package plan — handler halaman Plan.
package plan

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"strings"

	"github.com/gatralaya/framework/internal/framework/core"
)

// Handler menangani halaman Plan.
type Handler struct {
	page       *template.Template
	baseURL    string
	lookupUser func(email string) (string, bool)
}

// NewHandler membuat handler halaman Plan.
func NewHandler(baseURL string) *Handler {
	return &Handler{page: parsePage(), baseURL: baseURL}
}

func (h *Handler) resolveUserID(r *http.Request) (string, bool) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		return "", false
	}
	username := r.PathValue("username")
	if username == "" {
		return userID, true
	}
	email := strings.TrimPrefix(username, "@")
	if h.lookupUser != nil {
		if id, found := h.lookupUser(email); found && id == userID {
			return userID, true
		}
	}
	return "", false
}

func (h *Handler) planPage(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.resolveUserID(r); !ok {
		framework.ExpireSessionCookie(w)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	lang := framework.Resolve(r)
	data, _ := json.Marshal(map[string]any{
		"path":  r.URL.RequestURI(),
		"lang":  lang,
		"menu":  framework.Menu(),
		"brand": framework.Brand(),
	})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	page := struct {
		InitialData template.JS
		OGImage     string
		framework.PageData
	}{
		InitialData: template.JS(data),
		OGImage:     framework.OGImageURL(h.baseURL),
		PageData:    framework.PageData{Lang: lang},
	}
	if err := h.page.ExecuteTemplate(w, "index.gohtml", page); err != nil {
		log.Printf("render plan page: %v", err)
	}
}
