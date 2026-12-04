package app

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"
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
		"safe":  func(s string) template.HTML { return template.HTML(s) },
		"upper": strings.ToUpper,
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
		// Cek apakah user sudah login; User nil saat tamu agar {{if .User}} falsy.
		_, loggedIn := CurrentUser(r)
		var user *struct{ Email string }
		if loggedIn {
			// Kita tidak punya akses langsung ke auth service di sini,
			// jadi pakai placeholder inisial "U".
			user = &struct{ Email string }{Email: "u"}
		}

		data := struct {
			Title string
			PageData
			User *struct {
				Email string
			}
		}{
			Title:    T(lang, "landing.title"),
			PageData: PageData{Lang: lang},
			User:     user,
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
			Body: template.HTML(`<div class="h-dvh overflow-hidden">
  <div class="flex h-full flex-col md:grid md:grid-cols-[clamp(240px,22vw,300px)_minmax(0,1fr)_clamp(240px,22vw,300px)] md:grid-rows-[minmax(0,1fr)]">
    <header class="flex h-16 shrink-0 items-center justify-between border-b border-slate-200/70 bg-white/60 px-5 backdrop-blur-md md:hidden dark:border-slate-800/70 dark:bg-slate-950/60">
      <div class="h-8 w-8 animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"></div>
      <div class="flex items-center gap-2">
        <div class="h-7 w-24 animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"></div>
        <div class="h-7 w-14 animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"></div>
        <div class="h-8 w-8 shrink-0 animate-pulse rounded-full bg-slate-200 dark:bg-slate-800"></div>
      </div>
    </header>
    <aside class="flex min-h-0 flex-col border-b border-slate-200/70 md:border-b-0 md:border-r dark:border-slate-800/70">
      <div class="hidden h-16 shrink-0 items-center border-b border-slate-200/70 bg-white/60 px-5 backdrop-blur-md md:flex dark:border-slate-800/70 dark:bg-slate-950/60">
        <div class="h-8 w-8 animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"></div>
      </div>
      <div class="flex shrink-0 gap-1 overflow-x-auto p-3 md:min-h-0 md:flex-1 md:flex-col md:overflow-y-auto md:p-4">
        <div class="h-9 w-32 shrink-0 animate-pulse rounded-none bg-slate-200 md:w-full dark:bg-slate-800"></div>
        <div class="h-9 w-32 shrink-0 animate-pulse rounded-none bg-slate-200 md:w-full dark:bg-slate-800"></div>
      </div>
    </aside>
    <section class="flex min-h-0 min-w-0 flex-1 flex-col">
      <div class="flex h-16 shrink-0 items-center justify-between gap-2 border-b border-slate-200/70 bg-white/60 px-6 backdrop-blur-md dark:border-slate-800/70 dark:bg-slate-950/60">
        <div class="flex min-w-0 items-center gap-2">
          <div class="h-4 w-24 shrink-0 animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"></div>
          <div class="h-5 w-28 animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"></div>
        </div>
        <div class="hidden shrink-0 items-center gap-2 md:flex">
          <div class="h-7 w-24 animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"></div>
        </div>
      </div>
      <div class="min-h-0 flex-1 overflow-y-auto px-6 py-10">
        <div class="mx-auto w-full max-w-md">
          <div class="h-72 w-full animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"></div>
        </div>
      </div>
    </section>
    <aside aria-label="Kontrol aplikasi" class="hidden min-h-0 flex-col border-l border-slate-200/70 md:flex dark:border-slate-800/70">
      <div class="flex h-16 shrink-0 items-center justify-end gap-2 border-b border-slate-200/70 bg-white/60 px-4 backdrop-blur-md dark:border-slate-800/70 dark:bg-slate-950/60">
        <div class="h-7 w-14 animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"></div>
        <div class="h-8 w-8 shrink-0 animate-pulse rounded-full bg-slate-200 dark:bg-slate-800"></div>
      </div>
    </aside>
  </div>
</div>`),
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
	a.Mux().Handle("GET /static/", noCache(http.StripPrefix("/static/", http.FileServer(http.Dir("static")))))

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
