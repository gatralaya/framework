// Program utama server Gatra Framework.
package main

import (
	"log"

	"github.com/gatralaya/framework/internal/framework"

	// Module index adalah module khusus (dashboard /app) — bukan modul CRUD biasa.
	_ "github.com/gatralaya/framework/internal/modules/index"
	// Modul mendaftarkan diri sendiri via init() + framework.RegisterModule.
	// Urutan import menentukan prioritas rute.
	_ "github.com/gatralaya/framework/internal/modules/auth"
	_ "github.com/gatralaya/framework/internal/modules/docs"
	_ "github.com/gatralaya/framework/internal/modules/jobs"
	_ "github.com/gatralaya/framework/internal/modules/mailer"
	_ "github.com/gatralaya/framework/internal/modules/scheduler"
	_ "github.com/gatralaya/framework/internal/modules/tasks"
	_ "github.com/gatralaya/framework/internal/modules/workspaces"
)

func main() {
	cfg := framework.Default()
	log.Printf("🔧 Mode: %s | Database: %s | Port: %s", cfg.Env, cfg.DatabaseURL, cfg.Port)

	if err := framework.Run(cfg); err != nil {
		log.Fatalf("⚠️ Server berhenti: %v", err)
	}
}
