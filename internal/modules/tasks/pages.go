package tasks

import (
	"embed"
	"html/template"
)

//go:embed app/page
var pageFS embed.FS

// parsePage mem-parse wrapper HTML (SEO shell) di folder app/page/.
func parsePage() *template.Template {
	return template.Must(template.ParseFS(pageFS, "app/page/*.gohtml"))
}
