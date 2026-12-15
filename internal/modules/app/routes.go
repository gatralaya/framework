package app

import (
	"html/template"

	"github.com/gatralaya/framework/internal/framework/core"
)

func init() {
	framework.RegisterModuleNamed("app", Register)
}

// Register memasang hanya dashboard app.
func Register(a *framework.App) {
	tmpl, err := parseTemplates(template.FuncMap{})
	if err != nil {
		panic("app: parse templates: " + err.Error())
	}
	h := NewHandler(tmpl, a.Config())

	a.Mux().HandleFunc("GET /app", h.App)
	a.RegisterUserMount(framework.Group{
		Routes: []framework.Route{
			{Method: "GET", Path: "/{username}/app", Handler: h.App},
		},
	})
}
