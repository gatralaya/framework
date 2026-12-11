package index

import (
	"html/template"
	"log"
	"net/http"
	"time"

	"github.com/gatralaya/framework/internal/framework/core"
)

// Handler menangani halaman web inti (landing, dashboard) dan endpoint health.
type Handler struct {
	tmpl *template.Template
	cfg  framework.Config
}

func NewHandler(tmpl *template.Template, cfg framework.Config) *Handler {
	return &Handler{tmpl: tmpl, cfg: cfg}
}

// Health mengembalikan status layanan.
func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

// Landing merender halaman depan statis (tanpa JS). Ganti bahasa lewat
// ?lang=<id|en> yang menulis cookie lalu render ulang.
func (h *Handler) Landing(w http.ResponseWriter, r *http.Request) {
	lang := framework.Resolve(r)
	if q := r.URL.Query().Get("lang"); framework.IsSupported(q) {
		lang = q
		framework.SetCookie(w, lang)
	}
	// Cek apakah user sudah login; User nil saat tamu agar {{if .User}} falsy.
	_, loggedIn := framework.CurrentUser(r)
	var user *struct{ Email string }
	if loggedIn {
		// Placeholder inisial "U" (detail user ada di dashboard /app).
		user = &struct{ Email string }{Email: "u"}
	}

	seo := framework.SEO()
	// SEO dari config meng-override teks i18n bawaan bila diisi.
	seoTitle := seo.Title
	if seoTitle == "" {
		seoTitle = framework.T(lang, "landing.title")
	}
	seoDesc := seo.Description
	if seoDesc == "" {
		seoDesc = framework.T(lang, "landing.meta_desc")
	}
	brand := framework.Brand()

	data := struct {
		Title   string
		Desc    string
		OGImage string
		framework.PageData
		Page string
		User *struct {
			Email string
		}
		Brand   framework.BrandConfig
		BaseURL string
		Year    int
	}{
		Title:    seoTitle,
		Desc:     seoDesc,
		OGImage:  framework.OGImageURL(h.cfg.BaseURL),
		PageData: framework.PageData{Lang: lang},
		Page:     "landing",
		User:     user,
		Brand:    brand,
		BaseURL:  h.cfg.BaseURL,
		Year:     time.Now().Year(),
	}
	if err := h.tmpl.ExecuteTemplate(w, "landing.gohtml", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Pricing merender halaman harga publik dalam SSR tanpa hydration React.
// Query lang=<id|en> menulis cookie bahasa lalu merender ulang halaman.
func (h *Handler) Pricing(w http.ResponseWriter, r *http.Request) {
	lang := framework.Resolve(r)
	if q := r.URL.Query().Get("lang"); framework.IsSupported(q) {
		lang = q
		framework.SetCookie(w, lang)
	}

	_, loggedIn := framework.CurrentUser(r)
	var user *struct{ Email string }
	if loggedIn {
		user = &struct{ Email string }{Email: "u"}
	}

	title := framework.T(lang, "pricing.title")
	desc := framework.T(lang, "pricing.meta_desc")
	data := struct {
		Title   string
		Desc    string
		OGImage string
		framework.PageData
		Page    string
		User    *struct{ Email string }
		Brand   framework.BrandConfig
		BaseURL string
		Year    int
	}{
		Title:    title,
		Desc:     desc,
		OGImage:  framework.OGImageURL(h.cfg.BaseURL),
		PageData: framework.PageData{Lang: lang},
		Page:     "pricing",
		User:     user,
		Brand:    framework.Brand(),
		BaseURL:  h.cfg.BaseURL,
		Year:     time.Now().Year(),
	}
	if err := h.tmpl.ExecuteTemplate(w, "pricing.gohtml", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// App merender dashboard /app (SSR shell yang di-hidrate React).
func (h *Handler) App(w http.ResponseWriter, r *http.Request) {
	lang := framework.Resolve(r)
	_, ok, err := framework.ResolveCurrentUser(r)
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
	page := framework.Page{
		Title:    framework.T(lang, "app.title"),
		OGImage:  framework.OGImageURL(h.cfg.BaseURL),
		PageData: framework.PageData{Lang: lang},
		Body:     template.HTML(navSkeleton(appSkeleton)),
		InitialData: framework.InitialData{
			"env":   h.cfg.Env,
			"lang":  lang,
			"path":  r.URL.RequestURI(),
			"menu":  framework.Menu(),
			"brand": framework.Brand(),
		},
	}
	if err := framework.RenderLayout(w, h.tmpl, page); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
