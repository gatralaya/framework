// Program utama server Gatra Framework.
package main

import (
	"log"

	"github.com/gatralaya/framework/internal/core/app"
	"github.com/gatralaya/framework/internal/core/config"

	// Modul mendaftarkan diri sendiri via init() + app.RegisterModule.
	// Urutan import menentukan prioritas rute.
	_ "github.com/gatralaya/framework/internal/modules/auth"
	_ "github.com/gatralaya/framework/internal/modules/tasks"
)

func main() {
	cfg := config.Default()
	log.Printf("🔧 Mode: %s | Database: %s | Port: %s", cfg.Env, cfg.DatabaseURL, cfg.Port)

	if err := app.Run(cfg); err != nil {
		log.Fatalf("⚠️ Server berhenti: %v", err)
	}
}
