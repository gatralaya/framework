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
	if got := strings.Count(html, `href="/docs/en/quickstart"`); got < 2 {
		t.Errorf("expected hero and footer CTAs to link to the quickstart, got %d", got)
	}
}

func TestLandingHeaderDocumentationAfterQuickstart(t *testing.T) {
	html := renderLanding(t)
	quickstart := strings.Index(html, `href="#mulai"`)
	documentation := strings.Index(html, `href="/docs"`)

	if quickstart == -1 || documentation == -1 {
		t.Fatalf("expected header to contain Quickstart and Documentation links")
	}
	if documentation < quickstart {
		t.Errorf("expected Documentation to appear after Quickstart in header")
	}
}

func TestLandingFeatureIconsAreCenteredAboveText(t *testing.T) {
	html := renderLanding(t)
	if got := strings.Count(html, `flex flex-col items-center text-center`); got != 9 {
		t.Errorf("expected 9 centered feature card layouts, got %d", got)
	}
	if got := strings.Count(html, `mb-3 flex h-9 w-9`); got != 9 {
		t.Errorf("expected 9 feature icons above card text, got %d", got)
	}
}

func TestLandingShowsAgenticAndHotReloadFeatures(t *testing.T) {
	html := renderLandingWithLocales(t, "en")
	for _, want := range []string{
		"Hot reload development",
		"Ready for agentic development",
		`href="/docs/en/agentic-development"`,
		"feature-builder",
		"AGENTS.md",
		"Module generator",
		"make module name=orders",
		`href="/docs/en/module-generator"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("expected landing to contain %q", want)
		}
	}

	htmlID := renderLandingWithLocales(t, "id")
	for _, want := range []string{
		"Hot reload development",
		"Siap untuk agentic development",
		`href="/docs/id/agentic-development"`,
		"Generator modul",
		"make module name=orders",
		`href="/docs/id/module-generator"`,
	} {
		if !strings.Contains(htmlID, want) {
			t.Errorf("expected id landing to contain %q", want)
		}
	}
}

func TestLandingShowsBackgroundWorkModules(t *testing.T) {
	cases := []struct {
		lang  string
		wants []string
	}{
		{
			lang: "en",
			wants: []string{
				"Job queue",
				"Interval scheduler",
				"Transactional email",
				`href="/docs/en/job"`,
				`href="/docs/en/scheduler"`,
				`href="/docs/en/mailer"`,
			},
		},
		{
			lang: "id",
			wants: []string{
				"Antrean job",
				"Penjadwal interval",
				"Email transaksional",
				`href="/docs/id/job"`,
				`href="/docs/id/scheduler"`,
				`href="/docs/id/mailer"`,
			},
		},
	}

	for _, tc := range cases {
		html := renderLandingWithLocales(t, tc.lang)
		for _, want := range tc.wants {
			if !strings.Contains(html, want) {
				t.Errorf("%s landing missing %q", tc.lang, want)
			}
		}
		if got := strings.Count(html, `class="card rounded-none p-4"`); got != 9 {
			t.Errorf("%s landing expected 9 equal feature cards, got %d", tc.lang, got)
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
