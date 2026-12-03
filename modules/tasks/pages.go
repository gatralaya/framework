package tasks

import (
	"embed"
	"html/template"
)

//go:embed page components
var pageFS embed.FS

// parsePage mem-parse wrapper page/ dan komponen components/.
func parsePage() *template.Template {
	return template.Must(template.ParseFS(pageFS, "page/*.html", "components/*.html"))
}
