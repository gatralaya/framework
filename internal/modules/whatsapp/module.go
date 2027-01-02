// Package whatsapp menyediakan POC WhatsApp: OTP dan bot sederhana.
package whatsapp

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/pkg/collectionstore"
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
	store := collectionstore.New(a.DB().DB)
	handler.lookupUser = func(email string) (string, bool) {
		result, err := store.Search(context.Background(), collectionstore.UsersCollection, collectionstore.SearchOptions{
			Filters: []collectionstore.Filter{{
				Field: "email_norm",
				Op:    collectionstore.OpEqual,
				Value: strings.ToLower(strings.TrimSpace(email)),
			}},
			Limit: 1,
		})
		if err != nil || len(result.Documents) == 0 {
			return "", false
		}
		return result.Documents[0].ID, true
	}

	go service.RunCleanup()

	routes := Routes(handler)
	a.RegisterMount(framework.Group{
		Prefix: "",
		Routes: routes,
	})
	a.RegisterUserMount(framework.Group{
		Prefix: "/{username}",
		Routes: routes,
	})

	log.Printf("module=whatsapp status=registered db=%s", dbPath)
}
