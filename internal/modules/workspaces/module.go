// Package workspaces menyediakan pengelolaan workspace, anggota, dan undangan.
package workspaces

import "github.com/gatralaya/framework/internal/framework"

func init() {
	framework.RegisterModuleNamed("workspaces", Register)
}

// Register memasang rute workspace dan menjalankan migrasi.
func Register(a *framework.App) {
	repo := NewRepository(a.DB().DB)
	if err := repo.RunMigrations(); err != nil {
		panic("workspaces migrations: " + err.Error())
	}

	service := NewService(repo)
	handler := NewHandler(service, a.Config().BaseURL)

	framework.RegisterMenu(framework.MenuItem{
		Key:      "workspaces",
		Href:     "/workspaces",
		LabelKey: "app.menu.workspaces",
		DescKey:  "app.dashboard.workspaces_desc",
	})

	a.RegisterMount(framework.Group{
		Prefix: "",
		Routes: routes(handler),
	})
}
