package index

import (
	"embed"
	"html/template"
)

//go:embed view/pages/layout.gohtml view/pages/landing.gohtml
var templatesFS embed.FS

// parseTemplates membangun template SSR root (layout + landing) dengan fungsi template.
func parseTemplates(fmap template.FuncMap) (*template.Template, error) {
	return template.New("root").Funcs(fmap).ParseFS(templatesFS, "view/pages/layout.gohtml", "view/pages/landing.gohtml")
}
