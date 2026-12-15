package app

import (
	"embed"
	"html/template"
)

//go:embed view/pages/layout.gohtml
var templatesFS embed.FS

// parseTemplates membangun template layout dashboard.
func parseTemplates(fmap template.FuncMap) (*template.Template, error) {
	return template.New("root").Funcs(fmap).ParseFS(templatesFS, "view/pages/layout.gohtml")
}
