package tasks

import (
	"embed"
	"html/template"
)

//go:embed page
var pageFS embed.FS

// parsePage mem-parse semua template HTML di folder page/.
func parsePage() *template.Template {
	return template.Must(template.ParseFS(pageFS, "page/*.html"))
}
