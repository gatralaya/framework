package framework

import (
	"log"
	"net/http"
)

// PageMountFunc memasang halaman web inti (landing / dan dashboard /app).
// Modul index mendaftarkannya lewat init() (module khusus, bukan CRUD biasa).
type PageMountFunc func(a *App, cfg Config)

var pageMount PageMountFunc

// RegisterPages mendaftarkan pemasang halaman web inti.
func RegisterPages(fn PageMountFunc) { pageMount = fn }

// MountPages memasang halaman web inti bila sudah terdaftar.
func (a *App) MountPages(cfg Config) {
	if pageMount != nil {
		pageMount(a, cfg)
		return
	}

	mountOptionalIndexFallback(a)
}

// mountOptionalIndexFallback memasang hanya fallback root saat modul index
// tidak terdaftar. Route index dan fallback tidak pernah dipasang bersamaan.
func mountOptionalIndexFallback(a *App) {
	fallback := func(w http.ResponseWriter, r *http.Request) {
		lang := Resolve(r)
		_, ok, err := ResolveCurrentUser(r)
		if err != nil {
			log.Printf("optional index session validation: %v", err)
			http.Error(w, T(lang, "err.user_failed"), http.StatusInternalServerError)
			return
		}
		if !ok {
			ExpireSessionCookie(w)
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/app", http.StatusSeeOther)
	}

	a.Mux().HandleFunc("GET /", fallback)
	a.Mux().HandleFunc("GET /pricing", fallback)
	a.Mux().HandleFunc("GET /robots.txt", http.NotFound)
	a.Mux().HandleFunc("GET /sitemap.xml", http.NotFound)
}
