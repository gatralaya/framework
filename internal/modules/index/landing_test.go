package index

import (
	"bytes"
	"html/template"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework"
)

func TestLandingBrandIconUsesCurrentColorMask(t *testing.T) {
	html := renderLanding(t)

	if strings.Count(html, "background-color:currentColor") != 2 {
		t.Errorf("expected both landing brand icons to use currentColor mask")
	}
	if strings.Contains(html, `<img src="/static/favicon.svg"`) {
		t.Errorf("expected configured brand icons to render as masks, not images")
	}
}

func TestLandingLinksToQuickstart(t *testing.T) {
	html := renderLanding(t)
	if strings.Count(html, `href="/docs/quickstart"`) != 2 {
		t.Errorf("expected hero and footer CTAs to link to the quickstart")
	}
}

func TestLandingShowsAgenticAndHotReloadFeatures(t *testing.T) {
	html := renderLandingWithLocales(t, "en")
	for _, want := range []string{
		"Hot reload development",
		"Ready for agentic development",
		`href="/docs/agentic-development"`,
		"feature-builder",
		"AGENTS.md",
		"Module generator",
		"make module name=orders",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("expected landing to contain %q", want)
		}
	}

	htmlID := renderLandingWithLocales(t, "id")
	for _, want := range []string{
		"Hot reload development",
		"Siap untuk agentic development",
		`href="/docs/agentic-development"`,
		"Generator modul",
		"make module name=orders",
	} {
		if !strings.Contains(htmlID, want) {
			t.Errorf("expected id landing to contain %q", want)
		}
	}
}

func renderLanding(t *testing.T) string {
	t.Helper()
	return renderLandingWithLocales(t, "en")
}

func renderLandingWithLocales(t *testing.T, lang string) string {
	t.Helper()

	if err := framework.Load("../../../locales"); err != nil {
		t.Fatal(err)
	}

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
		Year    int
	}{
		Title:    "Test",
		Desc:     "Test",
		PageData: framework.PageData{Lang: lang},
		Brand:    framework.BrandConfig{Name: "Gatra", Icon: "/static/favicon.svg"},
		BaseURL:  "https://example.test",
		Year:     2026,
	}

	var output bytes.Buffer
	if err := tmpl.ExecuteTemplate(&output, "landing.gohtml", data); err != nil {
		t.Fatal(err)
	}

	return output.String()
}
