package framework

import (
	"html/template"
	"net/http"
)

// InitialData adalah data awal yang disisipkan ke halaman SSR untuk di-hidrate React.
type InitialData map[string]any

// Page adalah argumen rendering halaman.
type Page struct {
	Title   string
	OGImage string
	PageData
	Body        template.HTML
	InitialData InitialData
}

// RenderLayout menampilkan layout.gohtml sebagai SSR shell.
// InitialData dirender html/template sebagai JSON murni di dalam
// <script type="application/json">, lalu dibaca JS biasa di halaman.
func RenderLayout(w http.ResponseWriter, tmpl *template.Template, page Page) error {
	if page.InitialData == nil {
		page.InitialData = InitialData{}
	}
	if page.Lang == "" {
		page.Lang = DefaultLang
	}
	if page.OGImage == "" {
		page.OGImage = OGImageURL("")
	}
	if _, ok := page.InitialData["lang"]; !ok {
		page.InitialData["lang"] = page.Lang
	}
	_ = tmpl.ExecuteTemplate(w, "layout.gohtml", page)
	return nil
}
