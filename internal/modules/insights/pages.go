// Package insights — wrapper halaman dan aset embed.
package insights

import (
	"embed"
	"html/template"
)

//go:embed view/pages
var pageFS embed.FS

func parsePage() *template.Template {
	return template.Must(template.ParseFS(pageFS, "view/pages/*.gohtml"))
}
