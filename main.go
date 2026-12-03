// Program utama server Gatra Framework.
package main

import (
	"fmt"
	"log"
	"net/http"

	"html/template"

	"github.com/gatralaya/framework/internal/core/app"
	"github.com/gatralaya/framework/internal/core/config"
	"github.com/gatralaya/framework/internal/core/web"

	// Modul mendaftarkan diri sendiri via init() + app.RegisterModule.
	// Urutan import menentukan prioritas rute.
	_ "github.com/gatralaya/framework/internal/modules/auth"
	_ "github.com/gatralaya/framework/internal/modules/tasks"
)

// noCache menyetel Cache-Control: no-cache agar konten selalu diverifikasi ulang.
func noCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}

func main() {
	cfg := config.Default()
	log.Printf("🔧 Mode: %s | Database: %s | Port: %s", cfg.Env, cfg.DatabaseURL, cfg.Port)

	a, err := app.New(cfg)
	if err != nil {
		log.Fatalf("⚠️ Gagal inisialisasi aplikasi: %v", err)
	}

	// Pasang semua modul yang terdaftar via init() (urutan import = prioritas rute).
	a.MountModules()

	// Template SSR.
	tmpl, err := template.ParseFiles("internal/core/templates/layout.html")
	if err != nil {
		log.Fatalf("⚠️ Gagal parse template: %v", err)
	}

	// Route root dan health.
	a.Mux().HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, "Gatra Framework siap. Lihat /app, /auth dan /tasks.")
	})
	a.Mux().HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// Halaman aplikasi (SSR shell yang di-hidrate React).
	a.Mux().HandleFunc("GET /app", func(w http.ResponseWriter, r *http.Request) {
		page := web.Page{
			Title:       "Gatra Framework",
			Body:        template.HTML(`<div class="animate-pulse">Memuat…</div>`),
			InitialData: web.InitialData{"env": cfg.Env},
		}
		if err := web.RenderLayout(w, tmpl, page); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	// Berkas statis (CSS dan bundle JS). no-cache = browser selalu revalidasi
	// ke server (If-Modified-Since), sehingga rebuild CSS/JS langsung terlihat.
	a.Mux().Handle("GET /static/", noCache(http.StripPrefix("/static/", http.FileServer(http.Dir("internal/core/static")))))

	// Start menangani graceful shutdown secara internal.
	if err := a.Start(); err != nil {
		log.Fatalf("⚠️ Server berhenti: %v", err)
	}
}
