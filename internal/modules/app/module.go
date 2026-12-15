// Package app menyediakan dashboard privat untuk pengguna yang sudah login.
package app

import (
	"html/template"

	"github.com/gatralaya/framework/internal/framework/core"
)

func init() {
	framework.RegisterModuleNamed("app", Register)
}

// Register memasang dashboard app untuk pengguna yang sudah login.
func Register(a *framework.App) {
	tmpl, err := parseTemplates(template.FuncMap{})
	if err != nil {
		panic("app: parse templates: " + err.Error())
	}
	h := NewHandler(tmpl, a.Config())

	a.RegisterMount(framework.Group{
		Routes: rootRoutes(h),
	})
	a.RegisterUserMount(framework.Group{
		Routes: userRoutes(h),
	})
}
