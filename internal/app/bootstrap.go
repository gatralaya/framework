package app

import (
	"fmt"
	"html/template"
	"net/http"

	"github.com/gatralaya/framework/internal/core/config"
	"github.com/gatralaya/framework/internal/core/web"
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

	// Template SSR: layout.gohtml (shell aplikasi) + landing.gohtml (halaman depan).
	tmpl, err := template.ParseFiles("templates/layout.gohtml", "templates/landing.gohtml")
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
	a.Mux().HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		data := struct{ Title string }{Title: "Gatra — Fullstack Framework Go + React"}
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
		page := web.Page{
			Title:       "Gatra Framework",
			Body:        template.HTML(`<div class="flex min-h-screen items-center justify-center px-6"><div class="h-80 w-full max-w-xl animate-pulse rounded-2xl bg-slate-200 dark:bg-slate-800"></div></div>`),
			InitialData: web.InitialData{"env": cfg.Env},
		}
		if err := web.RenderLayout(w, tmpl, page); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	// Berkas statis (CSS dan bundle JS). no-cache = browser selalu revalidasi
	// ke server (If-Modified-Since), sehingga rebuild CSS/JS langsung terlihat.
	a.Mux().Handle("GET /static/", noCache(http.StripPrefix("/static/", http.FileServer(http.Dir("internal/core/static")))))
}

// noCache menyetel Cache-Control: no-cache agar konten selalu diverifikasi ulang.
func noCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}
