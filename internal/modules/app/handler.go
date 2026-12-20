package app

import (
	"html/template"
	"log"
	"net/http"

	"github.com/gatralaya/framework/internal/framework/core"
)

// Handler menangani dashboard app.
type Handler struct {
	tmpl *template.Template
	cfg  framework.Config
}

func NewHandler(tmpl *template.Template, cfg framework.Config) *Handler {
	return &Handler{tmpl: tmpl, cfg: cfg}
}

// App merender dashboard /app (SSR shell yang di-hidrate React).
func (h *Handler) App(w http.ResponseWriter, r *http.Request) {
	lang := framework.Resolve(r)
	userID, ok, err := framework.ResolveCurrentUser(r)
	if err != nil {
		log.Printf("app session validation: %v", err)
		http.Error(w, framework.T(lang, "err.user_failed"), http.StatusInternalServerError)
		return
	}
	if !ok {
		framework.ExpireSessionCookie(w)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	menu := framework.MenuForUser(userID)
	page := framework.Page{
		Title:    framework.T(lang, "app.title"),
		OGImage:  framework.OGImageURL(h.cfg.BaseURL),
		PageData: framework.PageData{Lang: lang},
		Body:     template.HTML(dashboardSkeleton(navSkeleton(appSkeleton), menu)),
		InitialData: framework.InitialData{
			"env":   h.cfg.Env,
			"lang":  lang,
			"path":  r.URL.RequestURI(),
			"menu":  menu,
			"brand": framework.Brand(),
		},
	}
	if err := framework.RenderLayout(w, h.tmpl, page); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
