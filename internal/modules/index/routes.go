package index

import (
	"html/template"
	"net/http"
	"strings"

	"github.com/gatralaya/framework/internal/framework/core"
)

func init() {
	framework.RegisterModuleNamed("index", func(*framework.App) {})
	framework.RegisterPages(mountRoutes)
}

// mountRoutes memasang semua rute module index (halaman web inti + aset).
func mountRoutes(a *framework.App, cfg framework.Config) {
	tmpl, err := parseTemplates(template.FuncMap{
		"safe":  func(s string) template.HTML { return template.HTML(s) },
		"upper": strings.ToUpper,
	})
	if err != nil {
		panic("index: parse templates: " + err.Error())
	}
	h := NewHandler(tmpl, cfg)

	a.Mux().HandleFunc("GET /robots.txt", h.robots)
	a.Mux().HandleFunc("GET /sitemap.xml", h.sitemap)
	a.Mux().HandleFunc("GET /health", h.Health)
	a.Mux().HandleFunc("GET /", h.Landing)
	a.Mux().HandleFunc("GET /pricing", h.Pricing)
	a.Mux().HandleFunc("GET /app", h.App)
	a.RegisterUserMount(framework.Group{
		Routes: []framework.Route{
			{Method: "GET", Path: "/{username}/app", Handler: h.App},
		},
	})

	// Berkas statis (CSS dan bundle JS). no-cache = browser selalu revalidasi
	// ke server (If-Modified-Since), sehingga rebuild CSS/JS langsung terlihat.
	a.Mux().Handle("GET /static/", noCache(http.StripPrefix("/static/", http.FileServer(http.Dir("static")))))

	// Live-reload browser saat development (GATRA_DEV=1); no-op di produksi.
	framework.Mount(a.Mux())
}

// noCache menyetel Cache-Control: no-cache agar konten selalu diverifikasi ulang.
func noCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}
