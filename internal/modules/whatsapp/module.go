// Package whatsapp menyediakan POC WhatsApp: OTP dan bot sederhana.
package whatsapp

import (
	"log"
	"os"
	"path/filepath"

	"github.com/gatralaya/framework/internal/framework/core"
)

func init() {
	framework.RegisterModuleNamed("whatsapp", Register)
}

// DefaultService is set during Register and can be used by other modules.
var DefaultService *Service

// Register memasang rute WhatsApp dan menjalankan migrasi SQLite.
func Register(a *framework.App) {
	dbPath := os.Getenv("WHATSAPP_DB_PATH")
	if dbPath == "" {
		// Di VM, installer men-set USER_DATABASE_DIR ke data dir persisten:
		// pakai itu agar sesi pairing tidak ikut terhapus saat release diganti.
		if userDataDir := os.Getenv("USER_DATABASE_DIR"); userDataDir != "" {
			dbPath = filepath.Join(userDataDir, "whatsapp.db")
		} else {
			dbPath = filepath.Join("data", "whatsapp.db")
		}
	}
	service, err := NewService(dbPath)
	if err != nil {
		panic("whatsapp service: " + err.Error())
	}
	DefaultService = service
	framework.RegisterCapacityProvider("whatsapp", func() any {
		return map[string]any{
			"active_clients": service.ActiveClientCount(),
		}
	})
	handler := NewHandler(service).WithControlDB(a.DB().DB)

	go service.RunCleanup()

	routes := Routes(handler)
	a.RegisterMount(framework.Group{
		Prefix: "",
		Routes: routes,
	})

	log.Printf("module=whatsapp status=registered db=%s", dbPath)
}
