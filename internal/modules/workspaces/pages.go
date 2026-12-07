package workspaces

import (
	"embed"
	"html/template"
)

//go:embed view/pages
var pageFS embed.FS

// parsePage mem-parse wrapper HTML (SEO shell) di folder view/pages/.
func parsePage() *template.Template {
	return template.Must(template.ParseFS(pageFS, "view/pages/*.gohtml"))
}
