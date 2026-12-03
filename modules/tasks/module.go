// Package tasks menyediakan CRUD tugas milik pengguna.
package tasks

import (
	"github.com/gatralaya/gatra/core/app"
	"github.com/gatralaya/gatra/core/router"
)

// Register memasang rute tasks dan menjalankan migrasi.
func Register(a *app.App) {
	repo := NewRepository(a.DB().DB)
	if err := repo.RunMigrations(); err != nil {
		panic("tasks migrations: " + err.Error())
	}

	service := NewService(repo)
	handler := NewHandler(service)

	a.RegisterMount(router.Group{
		Prefix: "",
		Routes: handler.Routes(),
	})
}
