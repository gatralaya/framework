// Package workspaces menyediakan pengelolaan workspace, anggota, dan undangan.
package workspaces

import "github.com/gatralaya/framework/internal/framework/core"

func init() {
	framework.RegisterModuleNamed("workspaces", Register)
}

// Register memasang rute workspace pada namespace pengguna.
func Register(a *framework.App) {
	controlRepo := NewRepository(a.DB().DB).WithUserDB(a.DB().DB)
	controlService := NewService(controlRepo)
	handler := NewHandler(controlService, a.Config().BaseURL, a.TenantDatabases()).WithControlDB(a.DB().DB)

	framework.RegisterMenu(framework.MenuItem{
		Key:      "workspaces",
		Href:     "/workspaces",
		LabelKey: "app.menu.workspaces",
		DescKey:  "app.dashboard.workspaces_desc",
	})

	a.RegisterUserMount(framework.Group{
		Prefix: "/{username}",
		Routes: routes(handler),
	})
}
