// Program utama server Gatra Framework.
package main

import (
	"fmt"
	"log"
	"net/http"

	"html/template"

	"github.com/gatralaya/gatra/core/app"
	"github.com/gatralaya/gatra/core/config"
	"github.com/gatralaya/gatra/modules/auth"
	"github.com/gatralaya/gatra/modules/tasks"
	"github.com/gatralaya/gatra/core/web"
)

func main() {
	cfg := config.Default()
	log.Printf("🔧 Mode: %s | Database: %s | Port: %s", cfg.Env, cfg.DatabaseURL, cfg.Port)

	a, err := app.New(cfg)
	if err != nil {
		log.Fatalf("⚠️ Gagal inisialisasi aplikasi: %v", err)
	}

	// Daftarkan modul di sini. Urutan menentukan prioritas route.
	auth.Register(a)
	tasks.Register(a)

	// Template SSR.
	tmpl, err := template.ParseFiles("core/templates/layout.html")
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

	// Berkas statis (CSS dan bundle JS).
	a.Mux().Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("core/static"))))

	// Start menangani graceful shutdown secara internal.
	if err := a.Start(); err != nil {
		log.Fatalf("⚠️ Server berhenti: %v", err)
	}
}
