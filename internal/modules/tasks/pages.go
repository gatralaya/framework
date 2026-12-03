package tasks

import (
	"embed"
	"html/template"
)

//go:embed page
var pageFS embed.FS

// parsePage mem-parse wrapper HTML (SEO shell) di folder page/.
func parsePage() *template.Template {
	return template.Must(template.ParseFS(pageFS, "page/*.gohtml"))
}
