// Package plan — wrapper halaman dan aset embed.
package sprints

import (
	"embed"
	"html/template"
)

//go:embed view/pages
var planPageFS embed.FS

func parsePlanPage() *template.Template {
	return template.Must(template.ParseFS(planPageFS, "view/pages/*.gohtml"))
}
