package web

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
)

// InitialData adalah data awal yang disisipkan ke halaman SSR untuk di-hidrate React.
type InitialData map[string]any

// Page adalah argumen rendering halaman.
type Page struct {
	Title       string
	Body        template.HTML
	InitialData InitialData
}

// RenderLayout menampilkan layout.html sebagai SSR shell.
func RenderLayout(w http.ResponseWriter, tmpl *template.Template, page Page) error {
	if page.InitialData == nil {
		page.InitialData = InitialData{}
	}
	data, err := json.Marshal(page.InitialData)
	if err != nil {
		return fmt.Errorf("marshal initial data: %w", err)
	}
	// JSON aman untuk disisipkan ke dalam <script>.
	page.InitialData = nil
	_ = tmpl.ExecuteTemplate(w, "layout.html", struct {
		Title       string
		Body        template.HTML
		InitialData string
	}{
		Title:       page.Title,
		Body:        page.Body,
		InitialData: string(data),
	})
	return nil
}
