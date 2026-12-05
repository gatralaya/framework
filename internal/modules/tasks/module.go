// Package tasks menyediakan CRUD tugas milik pengguna.
package tasks

import (
	"github.com/gatralaya/framework/internal/framework"
)

func init() {
	framework.RegisterModule(Register)
}

// Register memasang rute tasks dan menjalankan migrasi.
func Register(a *framework.App) {
	repo := NewRepository(a.DB().DB)
	if err := repo.RunMigrations(); err != nil {
		panic("tasks migrations: " + err.Error())
	}

	service := NewService(repo)
	handler := NewHandler(service)

	// Daftarkan fitur ke navigasi /app (otomatis dari nama modul).
	framework.RegisterMenu(framework.MenuItem{
		Key:      "tasks",
		Href:     "/tasks",
		LabelKey: "app.menu.tasks",
		DescKey:  "app.dashboard.tasks_desc",
	})

	a.RegisterMount(framework.Group{
		Prefix: "",
		Routes: routes(handler),
	})
}
