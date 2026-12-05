package index

import (
	"bytes"
	"html/template"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework"
)

func TestLandingBrandIconUsesCurrentColorMask(t *testing.T) {
	tmpl, err := parseTemplates(template.FuncMap{
		"safe":  func(s string) template.HTML { return template.HTML(s) },
		"upper": strings.ToUpper,
	})
	if err != nil {
		t.Fatal(err)
	}

	data := struct {
		Title string
		Desc  string
		framework.PageData
		User    *struct{ Email string }
		Brand   framework.BrandConfig
		BaseURL string
		OGImage string
	}{
		Title:    "Test",
		Desc:     "Test",
		PageData: framework.PageData{Lang: "en"},
		Brand:    framework.BrandConfig{Name: "Gatra", Icon: "/static/favicon.svg"},
		BaseURL:  "https://example.test",
	}

	var output bytes.Buffer
	if err := tmpl.ExecuteTemplate(&output, "landing.gohtml", data); err != nil {
		t.Fatal(err)
	}

	html := output.String()
	if strings.Count(html, "background-color:currentColor") != 2 {
		t.Errorf("expected both landing brand icons to use currentColor mask")
	}
	if strings.Contains(html, `<img src="/static/favicon.svg"`) {
		t.Errorf("expected configured brand icons to render as masks, not images")
	}
}
