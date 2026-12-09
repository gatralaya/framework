// Program utama server Gatra Framework.
package main

import (
	"log"

	"github.com/gatralaya/framework/internal/framework"
)

func main() {
	cfg := framework.Default()
	log.Printf("🔧 Mode: %s | Database: %s | Port: %s", cfg.Env, cfg.DatabaseURL, cfg.Port)

	if err := framework.Run(cfg); err != nil {
		log.Fatalf("⚠️ Server berhenti: %v", err)
	}
}
