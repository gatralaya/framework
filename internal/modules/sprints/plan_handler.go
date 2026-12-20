// Package plan — handler halaman Plan.
package sprints

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"strings"

	"github.com/gatralaya/framework/internal/framework/core"
)

// Handler menangani halaman Plan.
type PlanHandler struct {
	page       *template.Template
	baseURL    string
	lookupUser func(email string) (string, bool)
}

// NewHandler membuat handler halaman Plan.
func NewPlanHandler(baseURL string) *PlanHandler {
	return &PlanHandler{page: parsePlanPage(), baseURL: baseURL}
}

func (h *PlanHandler) planResolveUserID(r *http.Request) (string, bool) {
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

func (h *PlanHandler) planPage(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.planResolveUserID(r)
	if !ok {
		framework.ExpireSessionCookie(w)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	lang := framework.Resolve(r)
	menu := framework.MenuForUser(userID)
	data, _ := json.Marshal(map[string]any{
		"path":  r.URL.RequestURI(),
		"lang":  lang,
		"menu":  menu,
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
	if err := h.page.ExecuteTemplate(w, "plan_index.gohtml", page); err != nil {
		log.Printf("render plan page: %v", err)
	}
}

func (h *PlanHandler) planRedirect(w http.ResponseWriter, r *http.Request) {
	target := "/" + r.PathValue("username") + "/sprints/plan"
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, target, http.StatusMovedPermanently)
}
