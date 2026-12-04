package tasks

import (
	"embed"
	"html/template"
)

//go:embed view/page
var pageFS embed.FS

// parsePage mem-parse wrapper HTML (SEO shell) di folder view/page/.
func parsePage() *template.Template {
	return template.Must(template.ParseFS(pageFS, "view/page/*.gohtml"))
}
