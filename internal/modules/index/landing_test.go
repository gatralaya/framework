package index

import (
	"bytes"
	"html/template"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework/core"
)

func TestLandingBrandIconUsesCurrentColorMask(t *testing.T) {
	html := renderLanding(t)

	if strings.Count(html, "background-color:currentColor") != 2 {
		t.Errorf("expected both landing brand icons to use currentColor mask")
	}
	if strings.Contains(html, `<img src="/static/favicon.svg"`) {
		t.Errorf("expected configured brand icons to render as masks, not images")
	}
	if !strings.Contains(html, `<meta property="og:image" content="https://example.test/static/og-image.png" />`) {
		t.Fatal("landing page is missing the Open Graph image")
	}
}

func TestAppLayoutIncludesFavicon(t *testing.T) {
	tmpl, err := parseTemplates(template.FuncMap{
		"safe":  func(s string) template.HTML { return template.HTML(s) },
		"upper": strings.ToUpper,
	})
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	if err := framework.RenderLayout(recorder, tmpl, framework.Page{
		Title:       "App",
		OGImage:     "https://example.test/static/og-image.png",
		PageData:    framework.PageData{Lang: "en"},
		InitialData: framework.InitialData{},
	}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(recorder.Body.String(), `<link rel="icon" type="image/svg+xml" href="/static/favicon.svg" />`) {
		t.Fatal("app layout is missing favicon")
	}
	if !strings.Contains(recorder.Body.String(), `<meta property="og:image" content="https://example.test/static/og-image.png" />`) {
		t.Fatal("app layout is missing the configured Open Graph image")
	}
}

func TestLandingLinksToQuickstart(t *testing.T) {
	html := renderLanding(t)
	if got := strings.Count(html, `href="/docs/en/quickstart"`); got < 2 {
		t.Errorf("expected hero and footer CTAs to link to the quickstart, got %d", got)
	}
}

func TestLandingThemeToggleIsPlain(t *testing.T) {
	html := renderLanding(t)

	start := strings.Index(html, "data-theme-toggle")
	if start < 0 {
		t.Fatal("landing theme toggle is missing")
	}
	end := strings.Index(html[start:], "</button>")
	if end < 0 {
		t.Fatal("landing theme toggle button is unclosed")
	}
	toggle := html[start : start+end]
	if !strings.Contains(toggle, `border-0 bg-transparent shadow-none`) {
		t.Fatal("landing theme toggle is not plain")
	}
	if got := strings.Count(toggle, `fill="currentColor"`); got != 2 || strings.Contains(toggle, `stroke="currentColor"`) {
		t.Fatal("theme toggle should use filled icons")
	}
	if !strings.Contains(toggle, `class="h-4 w-4 dark:hidden"`) || !strings.Contains(toggle, `class="hidden h-4 w-4 dark:block"`) {
		t.Fatal("theme toggle icons should both be 16 by 16 pixels")
	}
	for _, old := range []string{"border-slate-200", "bg-white/70", "shadow-sm", "backdrop-blur"} {
		if strings.Contains(toggle, old) {
			t.Fatalf("landing theme toggle still contains old style %q", old)
		}
	}
}

func TestLandingLanguageSwitchIsLeftOfThemeToggle(t *testing.T) {
	html := renderLanding(t)

	languageSwitch := strings.Index(html, `hreflang="id"`)
	themeToggle := strings.Index(html, "data-theme-toggle")
	if languageSwitch == -1 || themeToggle == -1 {
		t.Fatal("expected landing language and theme controls")
	}
	if languageSwitch > themeToggle {
		t.Error("expected ID/EN controls to appear left of the theme switcher")
	}
}

func TestLandingHeaderControlsHaveVisuallyConsistentSpacing(t *testing.T) {
	html := renderLanding(t)
	if !strings.Contains(html, `flex items-center gap-1.5`) {
		t.Error("expected landing header controls to use 6px spacing")
	}
	start := strings.Index(html, "data-theme-toggle")
	if start < 0 {
		t.Fatal("landing theme toggle is missing")
	}
	end := strings.Index(html[start:], "</button>")
	if end < 0 {
		t.Fatal("landing theme toggle is unclosed")
	}
	if !strings.Contains(html[start:start+end], "ml-2") {
		t.Error("expected extra spacing before the theme toggle when the login control is an icon")
	}
}

func TestLandingLanguageSwitchIsCompact(t *testing.T) {
	html := renderLanding(t)

	if !strings.Contains(html, `inline-flex h-6 items-center gap-0.25`) {
		t.Fatal("landing language switch is not compact")
	}
	if strings.Count(html, `class="inline-flex h-full items-center justify-center rounded-none px-1.5`) != 2 {
		t.Fatal("landing language switch buttons do not have compact padding")
	}
}

func TestLandingCTAsFillMobileWidthAndStack(t *testing.T) {
	html := renderLanding(t)

	if got := strings.Count(html, "btn-primary w-full"); got != 2 {
		t.Errorf("expected both primary CTA buttons to fill the mobile column, got %d", got)
	}
	if got := strings.Count(html, "class=\"btn w-full"); got != 2 {
		t.Errorf("expected both secondary CTA buttons to fill the mobile column, got %d", got)
	}
	for _, want := range []string{
		"mx-auto mt-6 flex w-full max-w-sm flex-col items-stretch",
		"relative mx-auto mt-8 flex w-full max-w-sm flex-col items-stretch",
		`class="btn btn-primary w-full h-12`,
		`class="btn w-full h-12`,
		`class="flex h-12 w-full items-center justify-center`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("expected mobile CTA layout to stack within a constrained full-width container containing %q", want)
		}
	}
	if !strings.Contains(html, "p-6 text-center dark:border-slate-800") {
		t.Error("expected the bottom CTA card to use compact mobile padding")
	}
}

func TestLandingShowsLocalizedWorkspacePreviewsBelowCenteredHero(t *testing.T) {
	tests := []struct {
		lang          string
		alt           string
		archiveAlt    string
		listAlt       string
		workspacesAlt string
		dashboardAlt  string
		carouselRole  string
		slideRole     string
	}{
		{
			lang:          "id",
			alt:           "Pratinjau board Tasks Gatra Framework dalam workspace",
			archiveAlt:    "Pratinjau arsip Tasks Gatra Framework dalam workspace",
			listAlt:       "Pratinjau tampilan daftar Tasks Gatra Framework dalam workspace",
			workspacesAlt: "Pratinjau halaman Workspaces Gatra Framework",
			dashboardAlt:  "Pratinjau dashboard workspace Gatra Framework",
			carouselRole:  "karusel",
			slideRole:     "slide",
		},
		{
			lang:          "en",
			alt:           "Preview of the Gatra Framework Tasks board in a workspace",
			archiveAlt:    "Preview of the Gatra Framework Tasks archive in a workspace",
			listAlt:       "Preview of the Gatra Framework Tasks list in a workspace",
			workspacesAlt: "Preview of the Gatra Framework Workspaces page",
			dashboardAlt:  "Preview of the Gatra Framework workspace dashboard",
			carouselRole:  "carousel",
			slideRole:     "slide",
		},
	}

	for _, test := range tests {
		t.Run(test.lang, func(t *testing.T) {
			html := renderLandingWithLocales(t, test.lang)
			if !strings.Contains(html, `src="/static/images/tasks-board-preview.webp"`) ||
				!strings.Contains(html, `alt="`+test.alt+`"`) {
				t.Fatalf("expected localized landing preview image with alt %q", test.alt)
			}
			firstPreview := strings.Index(html, `src="/static/images/tasks-board-preview.webp"`)
			secondPreview := strings.Index(html, `src="/static/images/tasks-archive-preview.webp"`)
			thirdPreview := strings.Index(html, `src="/static/images/tasks-list-preview.webp"`)
			fourthPreview := strings.Index(html, `src="/static/images/workspaces-preview.webp"`)
			fifthPreview := strings.Index(html, `src="/static/images/dashboard-preview.webp"`)
			if secondPreview == -1 || secondPreview < firstPreview ||
				!strings.Contains(html, `alt="`+test.archiveAlt+`"`) {
				t.Fatalf("expected localized archive preview as the second landing image with alt %q", test.archiveAlt)
			}
			if thirdPreview == -1 || thirdPreview < secondPreview ||
				!strings.Contains(html, `alt="`+test.listAlt+`"`) {
				t.Fatalf("expected localized list preview as the third landing image with alt %q", test.listAlt)
			}
			if fourthPreview == -1 || fourthPreview < thirdPreview ||
				!strings.Contains(html, `alt="`+test.workspacesAlt+`"`) {
				t.Fatalf("expected localized Workspaces preview as the fourth landing image with alt %q", test.workspacesAlt)
			}
			if fifthPreview == -1 || fifthPreview < fourthPreview ||
				!strings.Contains(html, `alt="`+test.dashboardAlt+`"`) {
				t.Fatalf("expected localized dashboard preview as the fifth landing image with alt %q", test.dashboardAlt)
			}
			if got := strings.Count(html, `object-fit: cover`); got != 5 {
				t.Fatalf("expected all five carousel images to fill their frames, got %d", got)
			}
			if got := strings.Count(html, `width="1408"`); got != 5 {
				t.Fatalf("expected all five carousel images to share the frame width, got %d", got)
			}
			if got := strings.Count(html, `height="731"`); got != 5 {
				t.Fatalf("expected all five carousel images to share the frame height, got %d", got)
			}
			if got := strings.Count(html, `blur-xl`); got != 5 {
				t.Fatalf("expected the preview glow to remain on all five slides, got %d", got)
			}
			for _, want := range []string{
				`data-preview-carousel`,
				`data-preview-slide`,
				`aspect-ratio: 1408 / 731`,
				`data-carousel-previous aria-label=`,
				`data-carousel-next aria-label=`,
				`data-carousel-toggle`,
				`data-interval="6000"`,
				`aria-roledescription="` + test.carouselRole + `"`,
				`aria-roledescription="` + test.slideRole + `"`,
				`prefers-reduced-motion: reduce`,
				`transition: opacity 500ms ease-in-out`,
			} {
				if !strings.Contains(html, want) {
					t.Errorf("expected landing preview carousel to include %q", want)
				}
			}
			if !strings.Contains(html, "text-center") {
				t.Fatal("expected landing hero content to be centered")
			}
			if !strings.Contains(html, `class="relative mx-auto mt-10 w-full max-w-4xl sm:mt-12"`) {
				t.Fatal("expected landing preview to be centered below the hero content")
			}
			if !strings.Contains(html, "max-w-screen-2xl") {
				t.Fatal("expected the landing header and hero to use the wider desktop container")
			}
		})
	}
}

func TestLandingFooterUsesLocalizedLatestDocs(t *testing.T) {
	html := renderLandingWithLocales(t, "en")
	for _, want := range []string{
		`href="/docs/en/agentic-development"`,
		`href="/docs/en/module-generator"`,
		`href="/docs/en/job"`,
		`href="/docs/en/scheduler"`,
		`href="/docs/en/mailer"`,
		`href="/docs/en/tasks-module"`,
		`href="/docs/en/workspaces-module"`,
		`href="/docs/en/licensing-commercial-use"`,
		"Module generator",
		"Job queue",
		"Interval scheduler",
		"Transactional email",
		"Tasks management",
		"Workspace",
		"License",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("expected English landing footer to contain %q", want)
		}
	}
	assertLandingLicenseInResources(t, html, "License", `/docs/en/licensing-commercial-use`)
	assertFooterHasNoDuplicateLinks(t, html)

	htmlID := renderLandingWithLocales(t, "id")
	for _, want := range []string{
		`href="/docs/id/agentic-development"`,
		`href="/docs/id/module-generator"`,
		`href="/docs/id/job"`,
		`href="/docs/id/scheduler"`,
		`href="/docs/id/mailer"`,
		`href="/docs/id/tasks-module"`,
		`href="/docs/id/workspaces-module"`,
		`href="/docs/id/licensing-commercial-use"`,
		"Generator modul",
		"Antrean job",
		"Penjadwal interval",
		"Email transaksional",
		"Manajemen tugas",
		"Workspace",
		"Lisensi",
	} {
		if !strings.Contains(htmlID, want) {
			t.Errorf("expected Indonesian landing footer to contain %q", want)
		}
	}
	assertLandingLicenseInResources(t, htmlID, "Lisensi", `/docs/id/licensing-commercial-use`)
	assertFooterHasNoDuplicateLinks(t, htmlID)
}

func assertLandingLicenseInResources(t *testing.T, html, label, href string) {
	t.Helper()
	const resourcesNav = `<nav aria-labelledby="footer-resources">`
	start := strings.Index(html, resourcesNav)
	if start == -1 {
		t.Fatal("expected footer resources navigation")
	}
	end := strings.Index(html[start:], "</nav>")
	if end == -1 {
		t.Fatal("expected footer resources navigation to close")
	}
	resources := html[start : start+end]
	if !strings.Contains(resources, `href="`+href+`"`) ||
		!strings.Contains(resources, label) {
		t.Fatalf("expected the %s link to appear in footer resources", label)
	}
}

func assertFooterHasNoDuplicateLinks(t *testing.T, html string) {
	t.Helper()
	footerStart := strings.Index(html, "<footer")
	footerEnd := strings.Index(html, "</footer>")
	if footerStart == -1 || footerEnd == -1 {
		t.Fatal("expected landing to render a footer")
	}
	footer := html[footerStart:footerEnd]

	seen := make(map[string]bool)
	for _, part := range strings.Split(footer, "<a ") {
		if len(part) == 0 {
			continue
		}
		start := strings.Index(part, `href="`)
		if start == -1 {
			continue
		}
		start += len(`href="`)
		end := strings.Index(part[start:], `"`)
		if end == -1 {
			continue
		}
		href := part[start : start+end]
		if seen[href] {
			t.Errorf("expected footer to have no duplicate links, found duplicate %q", href)
		}
		seen[href] = true
	}
}

func TestLandingHeaderDoesNotContainDocumentation(t *testing.T) {
	html := renderLanding(t)
	headerStart := strings.Index(html, "<header")
	headerEnd := strings.Index(html, "</header>")
	if headerStart == -1 || headerEnd == -1 {
		t.Fatal("expected landing header")
	}
	header := html[headerStart:headerEnd]
	if strings.Contains(header, `href="/docs"`) {
		t.Error("expected Documentation link to be removed from landing header")
	}
}

func TestLandingHeaderNavigationUsesFilledTablerIcons(t *testing.T) {
	html := renderLanding(t)
	headerStart := strings.Index(html, "<header")
	headerEnd := strings.Index(html, "</header>")
	if headerStart == -1 || headerEnd == -1 {
		t.Fatal("expected landing header")
	}
	header := html[headerStart:headerEnd]
	if got := strings.Count(header, `fill="currentColor" class="h-4 w-4 shrink-0"`); got != 4 {
		t.Fatalf("expected 4 filled navigation icons, got %d", got)
	}
	for _, href := range []string{`href="#fitur"`, `href="#modul"`, `href="#mulai"`, `href="/pricing"`} {
		if !strings.Contains(header, href) {
			t.Errorf("landing header missing navigation link %q", href)
		}
	}
}

func TestLandingMobileNavigationIncludesAllPrimaryLinks(t *testing.T) {
	html := renderLanding(t)
	if !strings.Contains(html, `data-mobile-nav-toggle`) ||
		!strings.Contains(html, `aria-controls="mobile-navigation"`) ||
		!strings.Contains(html, `aria-expanded="false"`) {
		t.Fatal("expected an accessible mobile navigation toggle")
	}
	toggleIndex := strings.Index(html, `data-mobile-nav-toggle`)
	brandIndex := strings.Index(html, `<a href="/" aria-label=`)
	if brandIndex == -1 || toggleIndex > brandIndex {
		t.Fatal("expected the mobile navigation toggle to appear before the brand")
	}
	navStart := strings.Index(html, `<nav id="mobile-navigation"`)
	if navStart == -1 {
		t.Fatal("expected mobile navigation")
	}
	navEnd := strings.Index(html[navStart:], "</nav>")
	if navEnd == -1 {
		t.Fatal("expected mobile navigation to be closed")
	}
	nav := html[navStart : navStart+navEnd]
	for _, href := range []string{`href="#fitur"`, `href="#modul"`, `href="#mulai"`, `href="/pricing"`} {
		if !strings.Contains(nav, href) {
			t.Errorf("mobile navigation missing link %q", href)
		}
	}
}

func TestLandingHeaderLoginUsesPersonIcon(t *testing.T) {
	html := renderLanding(t)
	loginStart := strings.Index(html, `href="/login"`)
	if loginStart == -1 {
		t.Fatal("expected login link in landing header")
	}
	loginTagEnd := strings.Index(html[loginStart:], "</a>")
	if loginTagEnd == -1 {
		t.Fatal("expected login link to be closed")
	}
	loginTag := html[loginStart : loginStart+loginTagEnd+4]
	if !strings.Contains(loginTag, `<svg`) || !strings.Contains(loginTag, `fill="currentColor"`) || !strings.Contains(loginTag, `class="h-4 w-4"`) {
		t.Error("expected login link to contain a filled person icon")
	}
	if strings.Contains(loginTag, ">Sign in</a>") {
		t.Error("expected Sign in text to be replaced by an icon")
	}
}

func TestLandingFeatureIconsAreCenteredAboveText(t *testing.T) {
	html := renderLanding(t)
	if got := strings.Count(html, `flex flex-col items-center text-center`); got != 6 {
		t.Errorf("expected 6 centered feature card layouts, got %d", got)
	}
	if got := strings.Count(html, `mb-3 flex h-9 w-9`); got != 6 {
		t.Errorf("expected 6 feature icons above card text, got %d", got)
	}
}

func TestLandingHighlightsPerUserSQLiteAndAgenticDevelopment(t *testing.T) {
	html := renderLandingWithLocales(t, "en")
	for _, want := range []string{
		"One user, one SQLite database",
		"Each user's tenant data lives in its own SQLite file",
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
		"Satu pengguna, satu database SQLite",
		"Data tenant tiap pengguna disimpan dalam file SQLite tersendiri",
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
		if got := strings.Count(html, `class="card rounded-none p-4"`); got != 6 {
			t.Errorf("%s landing expected 6 equal feature cards, got %d", tc.lang, got)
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
		Page    string
		User    *struct{ Email string }
		Brand   framework.BrandConfig
		BaseURL string
		OGImage string
		Year    int
	}{
		Title:    "Test",
		Desc:     "Test",
		PageData: framework.PageData{Lang: lang},
		Page:     "landing",
		Brand:    framework.BrandConfig{Name: "Gatra", Icon: "/static/favicon.svg"},
		BaseURL:  "https://example.test",
		OGImage:  framework.OGImageURL("https://example.test"),
		Year:     2026,
	}

	var output bytes.Buffer
	if err := tmpl.ExecuteTemplate(&output, "landing.gohtml", data); err != nil {
		t.Fatal(err)
	}

	return output.String()
}
