// Package docs menyediakan halaman dokumentasi berbasis file Markdown.
package docs

import "html/template"

// DocSection adalah grup navigasi di sidebar kiri.
type DocSection struct {
	Key   string    `json:"key"`
	Title string    `json:"title"`
	Items []DocItem `json:"items"`
}

// DocItem adalah satu halaman dokumentasi.
type DocItem struct {
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Href        string `json:"href"`
}

// DocSearchResult adalah hasil pencarian halaman dokumentasi.
type DocSearchResult struct {
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Section     string `json:"section"`
	Href        string `json:"href"`
}

// DocHeading adalah item TOC di panel kanan.
type DocHeading struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Level int    `json:"level"`
}

// DocPage adalah konten halaman dokumentasi yang dirender.
type DocPage struct {
	Slug        string        `json:"slug"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Section     string        `json:"section"`
	HTML        template.HTML `json:"-"`
	Headings    []DocHeading  `json:"headings"`
	Prev        *DocItem      `json:"prev,omitempty"`
	Next        *DocItem      `json:"next,omitempty"`
}

// DocCatalog adalah data lengkap yang dikirim ke frontend.
type DocCatalog struct {
	Sections []DocSection `json:"sections"`
	Current  DocPageView  `json:"current"`
}

// DocPageView adalah representasi halaman untuk JSON/SSR.
type DocPageView struct {
	Slug        string        `json:"slug"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Section     string        `json:"section"`
	HTML        template.HTML `json:"html"`
	Headings    []DocHeading  `json:"headings"`
	Prev        *DocItem      `json:"prev,omitempty"`
	Next        *DocItem      `json:"next,omitempty"`
}
