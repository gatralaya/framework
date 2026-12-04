package app

import (
	"fmt"
	"html/template"
	"net/http"
)

// Run menjalankan orkestrasi penuh server: membuat aplikasi, memasang modul
// dan rute inti, lalu start dengan graceful shutdown.
func Run(cfg Config) error {
	a, err := New(cfg)
	if err != nil {
		return fmt.Errorf("inisialisasi aplikasi: %w", err)
	}

	// Pasang semua modul yang terdaftar via init() (urutan import = prioritas rute).
	a.MountModules()

	// Kata-kata UI dua bahasa (locales/id.json + locales/en.json).
	if err := Load("locales"); err != nil {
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
func mountCoreRoutes(a *App, tmpl *template.Template, cfg Config) {
	// Halaman depan: landing statis (tanpa JS, SEO langsung dari server).
	// Ganti bahasa lewat link /?lang=<id|en> yang menulis cookie lalu render ulang.
	a.Mux().HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		lang := Resolve(r)
		if q := r.URL.Query().Get("lang"); IsSupported(q) {
			lang = q
			SetCookie(w, lang)
		}
		data := struct {
			Title string
			PageData
		}{
			Title:    T(lang, "landing.title"),
			PageData: PageData{Lang: lang},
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
		lang := Resolve(r)
		page := Page{
			Title:    T(lang, "app.title"),
			PageData: PageData{Lang: lang},
			Body:     template.HTML(`<div class="flex min-h-screen items-center justify-center px-6"><div class="h-80 w-full max-w-xl animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"></div></div>`),
			InitialData: InitialData{
				"env":  cfg.Env,
				"lang": lang,
			},
		}
		if err := RenderLayout(w, tmpl, page); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	// Berkas statis (CSS dan bundle JS). no-cache = browser selalu revalidasi
	// ke server (If-Modified-Since), sehingga rebuild CSS/JS langsung terlihat.
	a.Mux().Handle("GET /static/", noCache(http.StripPrefix("/static/", http.FileServer(http.Dir("internal/static")))))

	// Live-reload browser saat development (GATRA_DEV=1); no-op di produksi.
	Mount(a.Mux())
}

// noCache menyetel Cache-Control: no-cache agar konten selalu diverifikasi ulang.
func noCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}
