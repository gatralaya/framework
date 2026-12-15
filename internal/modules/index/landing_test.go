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

	if !strings.Contains(html, `data-back-to-top`) {
		t.Errorf("expected floating back-to-top button")
	}
	if !strings.Contains(html, `window.scrollTo({ top: 0, behavior: "smooth" })`) {
		t.Errorf("expected back-to-top button to scroll to top smoothly")
	}
	if strings.Count(html, `class="h-4 w-4 shrink-0"`) < 4 {
		t.Errorf("expected relevant Tabler icons on quickstart and app CTA buttons")
	}
	if strings.Count(html, `href="#aplikasi"`) != 2 {
		t.Errorf("expected potential links in desktop and mobile headers")
	}
	if strings.Count(html, `class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg`) != 3 {
		t.Errorf("expected relevant Tabler icons on all three application potential cards")
	}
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

func TestLandingVersionPillIsInFooter(t *testing.T) {
	html := renderLanding(t)
	headerEnd := strings.Index(html, "</header>")
	footerStart := strings.Index(html, "<footer")
	footerEnd := strings.Index(html, "</footer>")
	if headerEnd == -1 || footerStart == -1 || footerEnd == -1 {
		t.Fatal("expected landing header and footer")
	}

	if strings.Contains(html[:headerEnd], "vdev") {
		t.Fatal("version pill should not appear in the header")
	}
	footer := html[footerStart:footerEnd]
	brandStart := strings.Index(footer, `<a href="/"`)
	if brandStart == -1 {
		t.Fatal("expected footer brand link")
	}
	brandEnd := strings.Index(footer[brandStart:], "</a>")
	if brandEnd == -1 {
		t.Fatal("expected footer brand link to close")
	}
	brand := footer[brandStart : brandStart+brandEnd]
	if strings.Count(html, "vdev") != 1 ||
		!strings.Contains(brand, `title="Version dev"`) ||
		!strings.Contains(brand, "dark:bg-white dark:text-slate-950") {
		t.Fatal("expected one theme-aware app version pill beside the footer brand")
	}
}

func TestLandingDesktopCarouselDoesNotCropPreviewImages(t *testing.T) {
	html := renderLanding(t)
	if !strings.Contains(html, `class="relative aspect-[1440/1000] max-md:aspect-[390/844]"`) {
		t.Fatal("landing carousel should use the desktop capture aspect ratio")
	}
	if strings.Contains(html, `object-fit: cover`) {
		t.Fatal("landing carousel previews must not crop desktop images")
	}
	if got := strings.Count(html, `object-fit: contain`); got != 10 {
		t.Fatalf("expected every carousel preview to use contain, got %d", got)
	}
}

func TestLandingHeaderMobileLogoMatchesHamburgerHeight(t *testing.T) {
	html := renderLanding(t)
	headerStart := strings.Index(html, "<header")
	headerEnd := strings.Index(html, "</header>")
	if headerStart == -1 || headerEnd == -1 {
		t.Fatal("expected landing header")
	}
	header := html[headerStart:headerEnd]

	if !strings.Contains(header, `data-mobile-nav-toggle`) || !strings.Contains(header, `h-8 w-8 shrink-0`) {
		t.Fatal("expected the hamburger control to use a 32px square")
	}
	if !strings.Contains(header, `class="flex h-8 w-8 shrink-0 items-center justify-center`) {
		t.Fatal("expected the logo wrapper to use the same 32px square")
	}
	if !strings.Contains(header, `class="inline-block h-6 w-6 shrink-0"`) {
		t.Fatal("expected the logo glyph to use a 24px visual size")
	}
	if !strings.Contains(header, `data-mobile-nav-open-icon xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" class="h-8 w-8"`) {
		t.Fatal("expected the hamburger icon to use the same 32px size")
	}
}

func TestLandingHeaderBrandTitleIsDesktopOnly(t *testing.T) {
	html := renderLanding(t)
	headerStart := strings.Index(html, "<header")
	headerEnd := strings.Index(html, "</header>")
	if headerStart == -1 || headerEnd == -1 {
		t.Fatal("expected landing header")
	}
	header := html[headerStart:headerEnd]
	titleStart := strings.Index(header, `class="hidden text-sm font-semibold tracking-tight text-slate-900 dark:text-white md:inline"`)
	if titleStart == -1 {
		t.Fatal("expected the Gatra Framework brand title to appear only on desktop")
	}
	titleEnd := strings.Index(header[titleStart:], "</span>")
	if titleEnd == -1 || !strings.Contains(header[titleStart:titleStart+titleEnd], "Gatra Framework") {
		t.Fatal("expected the desktop brand title to read Gatra Framework")
	}
}

func TestLandingHeaderMobileNavigationHasIcons(t *testing.T) {
	html := renderLanding(t)
	headerStart := strings.Index(html, "<header")
	headerEnd := strings.Index(html, "</header>")
	if headerStart == -1 || headerEnd == -1 {
		t.Fatal("expected landing header")
	}
	header := html[headerStart:headerEnd]
	mobileStart := strings.Index(header, `id="mobile-navigation"`)
	if mobileStart == -1 {
		t.Fatal("expected mobile navigation")
	}
	mobile := header[mobileStart:]
	for _, link := range []string{`href="#fitur"`, `href="#aplikasi"`, `href="#mulai"`, `href="/pricing"`} {
		pos := strings.Index(mobile, link)
		if pos == -1 {
			t.Fatalf("expected mobile navigation link %q", link)
		}
		prefix := mobile[pos:]
		tagEnd := strings.Index(prefix, ">")
		if tagEnd == -1 {
			t.Fatalf("expected complete mobile navigation link %q", link)
		}
		tag := prefix[:tagEnd]
		if !strings.Contains(tag, `flex items-center gap-2`) {
			t.Fatalf("expected mobile navigation link %q to use icon layout", link)
		}
	}
}

func TestLandingFooterIncludesMadeInLocation(t *testing.T) {
	for _, tc := range []struct {
		lang     string
		location string
	}{
		{lang: "id", location: "Dibuat di Tulungagung, Jawa Timur, Indonesia."},
		{lang: "en", location: "Made in Tulungagung, East Java, Indonesia."},
	} {
		html := renderLandingWithLocales(t, tc.lang)
		if !strings.Contains(html, tc.location) {
			t.Errorf("%s landing footer missing location %q", tc.lang, tc.location)
		}
	}
}

func TestLandingFooterNotePrecedesCopyright(t *testing.T) {
	html := renderLandingWithLocales(t, "id")
	footerStart := strings.Index(html, "<footer")
	footerEnd := strings.Index(html, "</footer>")
	if footerStart == -1 || footerEnd == -1 {
		t.Fatal("expected landing footer")
	}
	footer := html[footerStart:footerEnd]
	note := strings.Index(footer, "Dirancang untuk membangun aplikasi modular yang andal dan mudah dikembangkan.")
	copyright := strings.Index(footer, "© 2026 Gatra Framework. Hak cipta dilindungi")
	if note == -1 || copyright == -1 || note >= copyright {
		t.Fatal("expected the footer note to precede copyright")
	}
	if !strings.Contains(html, `sm:flex-row sm:items-center sm:justify-between`) {
		t.Fatal("expected footer note and copyright on opposite sides at desktop")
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

func TestLandingHeroUsesLocalizedHeadlineAndSubtitle(t *testing.T) {
	tests := []struct {
		lang     string
		expected []string
	}{
		{
			lang: "id",
			expected: []string{
				"Satu Ruang Kerja untuk Seluruh Alur Bisnis Anda.",
				"Mulai dari Tasks siap pakai. Kembangkan ke CRM, operasional, layanan, dan kebutuhan lain dalam satu platform.",
			},
		},
		{
			lang: "en",
			expected: []string{
				"One Workspace for Your Entire Business Workflow.",
				"Start with ready-to-use Tasks. Grow into CRM, operations, support, and more—on one platform.",
			},
		},
	}

	for _, tc := range tests {
		html := renderLandingWithLocales(t, tc.lang)
		for _, want := range tc.expected {
			if !strings.Contains(html, want) {
				t.Errorf("%s landing hero missing %q", tc.lang, want)
			}
		}
		if !strings.Contains(html, `class="gradient-text mx-auto mt-4 max-w-4xl`) {
			t.Errorf("%s landing hero subtitle is not styled as the gradient subtitle", tc.lang)
		}
	}
}

func TestLandingUsesOnePrimaryBusinessFoundationPositioning(t *testing.T) {
	for _, lang := range []string{"id", "en"} {
		html := renderLandingWithLocales(t, lang)
		for _, conflicting := range []string{
			"Task Management at the Core",
			"Manajemen Tugas sebagai Inti",
			"Satu aplikasi, banyak kemungkinan",
			"One app, many possibilities",
		} {
			if strings.Contains(html, conflicting) {
				t.Errorf("%s landing contains conflicting legacy positioning %q", lang, conflicting)
			}
		}
	}

	id := renderLandingWithLocales(t, "id")
	for _, want := range []string{
		"Satu fondasi, berbagai aplikasi bisnis",
		"Satu Ruang Kerja untuk Seluruh Alur Bisnis Anda.",
		"Baca quickstart",
	} {
		if !strings.Contains(id, want) {
			t.Errorf("Indonesian landing missing primary positioning %q", want)
		}
	}

	en := renderLandingWithLocales(t, "en")
	for _, want := range []string{
		"One foundation, many business applications",
		"One Workspace for Your Entire Business Workflow.",
		"Read the quickstart",
	} {
		if !strings.Contains(en, want) {
			t.Errorf("English landing missing primary positioning %q", want)
		}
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

func TestLandingExplainsBusinessApplicationsAndBenefits(t *testing.T) {
	id := renderLandingWithLocales(t, "id")
	for _, want := range []string{
		"Potensi pengembangan",
		"Dari Tasks menjadi aplikasi bisnis",
		"Kelola prospek sampai penjualan",
		"Ubah permintaan menjadi penyerahan",
		"Pantau tiket sampai selesai",
	} {
		if !strings.Contains(id, want) {
			t.Errorf("Indonesian landing missing business narrative %q", want)
		}
	}

	en := renderLandingWithLocales(t, "en")
	for _, want := range []string{
		"Application potential",
		"From Tasks to business applications",
		"Manage leads through sales",
		"Turn requests into deliveries",
		"Track tickets through resolution",
	} {
		if !strings.Contains(en, want) {
			t.Errorf("English landing missing business narrative %q", want)
		}
	}
}

func TestLandingCTAsFillMobileWidthAndStack(t *testing.T) {
	html := renderLanding(t)

	if got := strings.Count(html, "btn-primary inline-flex w-full"); got != 2 {
		t.Errorf("expected both primary CTA buttons to fill the mobile column, got %d", got)
	}
	if got := strings.Count(html, "class=\"btn inline-flex w-full"); got != 2 {
		t.Errorf("expected both secondary CTA buttons to fill the mobile column, got %d", got)
	}
	for _, want := range []string{
		"mx-auto mt-6 flex w-full max-w-sm flex-col items-stretch",
		"relative mx-auto mt-8 flex w-full max-w-sm flex-col items-stretch",
		`class="btn btn-primary inline-flex w-full h-12`,
		`class="btn inline-flex w-full h-12`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("expected mobile CTA layout to stack within a constrained full-width container containing %q", want)
		}
	}
	if !strings.Contains(html, "p-6 text-center dark:border-slate-800") {
		t.Error("expected the bottom CTA card to use compact mobile padding")
	}
}

func TestLandingCarouselFollowsAuthenticatedNavigationOrder(t *testing.T) {
	type slide struct {
		name string
		alt  string
	}
	idSlides := []slide{
		{"dashboard", "Pratinjau dashboard workspace Gatra Framework"},
		{"workspaces", "Pratinjau halaman Workspaces Gatra Framework"},
		{"tasks-backlog", "Pratinjau backlog Tasks Gatra Framework"},
		{"tasks-board", "Pratinjau board Tasks Gatra Framework dalam workspace"},
		{"tasks-list", "Pratinjau tampilan daftar Tasks Gatra Framework dalam workspace"},
		{"tasks-archive", "Pratinjau arsip Tasks Gatra Framework dalam workspace"},
		{"sprints", "Pratinjau halaman Sprint Gatra Framework"},
		{"plan", "Pratinjau halaman Rencana Gatra Framework"},
		{"insights", "Pratinjau halaman Wawasan Gatra Framework"},
		{"usage", "Pratinjau halaman Penggunaan Gatra Framework"},
	}
	enSlides := []slide{
		{"dashboard", "Preview of the Gatra Framework workspace dashboard"},
		{"workspaces", "Preview of the Gatra Framework Workspaces page"},
		{"tasks-backlog", "Preview of the Gatra Framework Tasks backlog"},
		{"tasks-board", "Preview of the Gatra Framework Tasks board in a workspace"},
		{"tasks-list", "Preview of the Gatra Framework Tasks list in a workspace"},
		{"tasks-archive", "Preview of the Gatra Framework Tasks archive in a workspace"},
		{"sprints", "Preview of the Gatra Framework Sprints page"},
		{"plan", "Preview of the Gatra Framework Plan page"},
		{"insights", "Preview of the Gatra Framework Insights page"},
		{"usage", "Preview of the Gatra Framework Usage page"},
	}
	for _, test := range []struct {
		lang         string
		carouselRole string
		slideRole    string
		slides       []slide
	}{
		{lang: "id", carouselRole: "karusel", slideRole: "slide", slides: idSlides},
		{lang: "en", carouselRole: "carousel", slideRole: "slide", slides: enSlides},
	} {
		t.Run(test.lang, func(t *testing.T) {
			html := renderLandingWithLocales(t, test.lang)
			previousIndex := -1
			for _, slide := range test.slides {
				desktopSrc := `src="/static/images/captures/` + slide.name + `-desktop.webp"`
				mobileSrc := `srcset="/static/images/captures/` + slide.name + `-mobile.webp"`
				position := strings.Index(html, desktopSrc)
				if position == -1 || position <= previousIndex {
					t.Fatalf("expected %s preview after the preceding navigation item", slide.name)
				}
				if !strings.Contains(html, mobileSrc) || !strings.Contains(html, `alt="`+slide.alt+`"`) {
					t.Errorf("expected localized desktop/mobile preview for %s with alt %q", slide.name, slide.alt)
				}
				previousIndex = position
			}

			count := len(test.slides)
			for _, check := range []struct {
				fragment string
				want     int
			}{
				{`aria-roledescription="` + test.slideRole + `"`, count},
				{`object-fit: contain`, count},
				{`width="1440"`, count},
				{`height="1000"`, count},
				{`blur-xl`, count},
				{`loading="eager"`, count},
			} {
				if got := strings.Count(html, check.fragment); got != check.want {
					t.Errorf("expected %d occurrences of %q, got %d", check.want, check.fragment, got)
				}
			}
			for _, want := range []string{
				`data-preview-carousel`,
				`data-preview-slide`,
				`aspect-[1440/1000]`,
				`max-md:aspect-[390/844]`,
				`data-carousel-previous aria-label=`,
				`data-carousel-next aria-label=`,
				`data-carousel-toggle`,
				`data-interval="1000"`,
				`data-preview-loader`,
				`Promise.all(preloadSources.map(preloadImage))`,
				`aria-roledescription="` + test.carouselRole + `"`,
				`prefers-reduced-motion: reduce`,
				`transition: opacity 500ms ease-in-out`,
			} {
				if !strings.Contains(html, want) {
					t.Errorf("expected landing preview carousel to include %q", want)
				}
			}
			if !strings.Contains(html, `src="/static/images/captures/dashboard-desktop.webp"`) ||
				!strings.Contains(html, `fetchpriority="high"`) ||
				!strings.Contains(html, "text-center") ||
				!strings.Contains(html, `class="relative mx-auto mt-10 w-full max-w-4xl sm:mt-12"`) ||
				!strings.Contains(html, "max-w-screen-2xl") {
				t.Fatal("expected the first dashboard preview and centered carousel below the hero")
			}
		})
	}
}

func TestLandingFooterUsesLocalizedLatestDocs(t *testing.T) {
	html := renderLandingWithLocales(t, "en")
	for _, want := range []string{
		"Foundation",
		`href="/docs/en/modules"`,
		`href="/docs/en/frontend"`,
		`href="/docs/en/deployment"`,
		`href="/docs/en/collectionstore"`,
		`href="/docs/en/agentic-development"`,
		`href="/docs/en/module-generator"`,
		`href="/docs/en/job"`,
		`href="/docs/en/scheduler"`,
		`href="/docs/en/mailer"`,
		`href="/docs/en/licensing-commercial-use"`,
		"Add features easily",
		"Features stay colocated",
		"Fast and interactive",
		"One app deployment",
		"Data stays isolated",
		"Job queue",
		"Interval scheduler",
		"Transactional email",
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
		"Fondasi",
		`href="/docs/id/modules"`,
		`href="/docs/id/frontend"`,
		`href="/docs/id/deployment"`,
		`href="/docs/id/collectionstore"`,
		`href="/docs/id/agentic-development"`,
		`href="/docs/id/module-generator"`,
		`href="/docs/id/job"`,
		`href="/docs/id/scheduler"`,
		`href="/docs/id/mailer"`,
		`href="/docs/id/licensing-commercial-use"`,
		"Tambah fitur mudah",
		"Fitur tetap terpisah",
		"Cepat dan interaktif",
		"Jalankan satu aplikasi",
		"Data pengguna terpisah",
		"Antrean job",
		"Penjadwal interval",
		"Email transaksional",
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
	if got := strings.Count(header, `fill="currentColor" class="h-4 w-4 shrink-0"`); got != 6 {
		t.Fatalf("expected 6 filled desktop and mobile navigation icons, got %d", got)
	}
	for _, href := range []string{`href="#fitur"`, `href="#mulai"`, `href="/pricing"`} {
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
	for _, href := range []string{`href="#fitur"`, `href="#mulai"`, `href="/pricing"`} {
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

func TestLandingHighlightsTaskManagementFeatures(t *testing.T) {
	html := renderLandingWithLocales(t, "en")
	for _, want := range []string{
		"Start with tasks, grow into operations",
		"Task management",
		"Subtasks and collaboration",
		"Workspaces",
		"Sprints and backlog",
		"Planning and timeline",
		"Sign in with email",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("expected landing to contain %q", want)
		}
	}

	htmlID := renderLandingWithLocales(t, "id")
	for _, want := range []string{
		"Mulai dari tugas, lanjutkan ke operasional",
		"Manajemen tugas",
		"Subtask dan kolaborasi",
		"Workspace",
		"Sprint dan backlog",
		"Rencana dan timeline",
		"Masuk dengan email",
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
		Brand:    framework.BrandConfig{Name: "Gatra Framework", Icon: "/static/favicon.svg"},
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
