package docs

import "github.com/gatralaya/framework/internal/framework/core"

func init() {
	framework.RegisterModuleNamed("docs", Register)
}

// Register memasang rute docs.
func Register(a *framework.App) {
	framework.RegisterMenu(framework.MenuItem{
		Key:      "docs",
		Href:     "/docs",
		LabelKey: "app.menu.docs",
		DescKey:  "app.dashboard.docs_desc",
	})

	handler := NewHandler().WithBaseURL(a.Config().BaseURL)
	a.RegisterMount(framework.Group{
		Prefix: "",
		Routes: routes(handler),
	})
}
