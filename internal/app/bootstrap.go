package app

import (
	"fmt"
	"html/template"
	"net/http"

	"github.com/gatralaya/framework/internal/core/config"
	"github.com/gatralaya/framework/internal/devreload"
	"github.com/gatralaya/framework/internal/i18n"
	"github.com/gatralaya/framework/internal/web"
)

// Run menjalankan orkestrasi penuh server: membuat aplikasi, memasang modul
// dan rute inti, lalu start dengan graceful shutdown.
func Run(cfg config.Config) error {
	a, err := New(cfg)
	if err != nil {
		return fmt.Errorf("inisialisasi aplikasi: %w", err)
	}

	// Pasang semua modul yang terdaftar via init() (urutan import = prioritas rute).
	a.MountModules()

	// Kata-kata UI dua bahasa (locales/id.json + locales/en.json).
	if err := i18n.Load("locales"); err != nil {
		return fmt.Errorf("load locale: %w", err)
	}

	// Template SSR: layout.gohtml (shell aplikasi) + landing.gohtml (halaman depan).
	// `safe` menandai HTML tepercaya dari locale (mis. <code> di dalam deskripsi).
	tmpl, err := template.New("root").Funcs(template.FuncMap{
		"safe": func(s string) template.HTML { return template.HTML(s) },
	}).ParseFiles("templates/layout.gohtml", "templates/landing.gohtml")
	if err != nil {
		return fmt.Errorf("parse template: %w", err)
	}

	mountCoreRoutes(a, tmpl, cfg)

	// Start menangani graceful shutdown secara internal.
	return a.Start()
}

// mountCoreRoutes memasang rute inti: root, health, halaman app, dan aset statis.
func mountCoreRoutes(a *App, tmpl *template.Template, cfg config.Config) {
	// Halaman depan: landing statis (tanpa JS, SEO langsung dari server).
	// Ganti bahasa lewat link /?lang=<id|en> yang menulis cookie lalu render ulang.
	a.Mux().HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		lang := i18n.Resolve(r)
		if q := r.URL.Query().Get("lang"); i18n.IsSupported(q) {
			lang = q
			i18n.SetCookie(w, lang)
		}
		data := struct {
			Title string
			i18n.PageData
		}{
			Title:    i18n.T(lang, "landing.title"),
			PageData: i18n.PageData{Lang: lang},
		}
		if err := tmpl.ExecuteTemplate(w, "landing.gohtml", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	a.Mux().HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// Halaman aplikasi (SSR shell yang di-hidrate React).
	a.Mux().HandleFunc("GET /app", func(w http.ResponseWriter, r *http.Request) {
		lang := i18n.Resolve(r)
		page := web.Page{
			Title:    i18n.T(lang, "app.title"),
			PageData: i18n.PageData{Lang: lang},
			Body:     template.HTML(`<div class="flex min-h-screen items-center justify-center px-6"><div class="h-80 w-full max-w-xl animate-pulse rounded-2xl bg-slate-200 dark:bg-slate-800"></div></div>`),
			InitialData: web.InitialData{
				"env":  cfg.Env,
				"lang": lang,
			},
		}
		if err := web.RenderLayout(w, tmpl, page); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	// Berkas statis (CSS dan bundle JS). no-cache = browser selalu revalidasi
	// ke server (If-Modified-Since), sehingga rebuild CSS/JS langsung terlihat.
	a.Mux().Handle("GET /static/", noCache(http.StripPrefix("/static/", http.FileServer(http.Dir("internal/static")))))

	// Live-reload browser saat development (GATRA_DEV=1); no-op di produksi.
	devreload.Mount(a.Mux())
}

// noCache menyetel Cache-Control: no-cache agar konten selalu diverifikasi ulang.
func noCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}
