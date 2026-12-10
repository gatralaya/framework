package docs

import (
	"embed"
	"html/template"
)

//go:embed view/pages
var pageFS embed.FS

// parsePage mem-parse template halaman dokumentasi di folder view/pages/.
func parsePage() *template.Template {
	return template.Must(template.ParseFS(pageFS, "view/pages/*.gohtml"))
}
