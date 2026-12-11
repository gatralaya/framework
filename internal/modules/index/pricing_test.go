package index

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework/core"
)

func TestPricingHandlerSupportsLocalesAndSetsCookie(t *testing.T) {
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
	handler := NewHandler(tmpl, framework.Config{BaseURL: "https://example.test"})

	for _, lang := range []string{"id", "en"} {
		t.Run(lang, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/pricing?lang="+lang, nil)
			handler.Pricing(recorder, request)

			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
			}
			serverTiming := recorder.Header().Get("Server-Timing")
			for _, metric := range []string{"app;dur=", "session;dur=", "template;dur="} {
				if !strings.Contains(serverTiming, metric) {
					t.Errorf("Server-Timing missing %q: %q", metric, serverTiming)
				}
			}
			cookies := recorder.Result().Cookies()
			found := false
			for _, cookie := range cookies {
				if cookie.Name == "gatra_lang" && cookie.Value == lang {
					found = true
				}
			}
			if !found {
				t.Fatalf("expected gatra_lang=%s cookie", lang)
			}
			html := recorder.Body.String()
			if !strings.Contains(html, `lang="`+lang+`"`) {
				t.Errorf("expected html lang=%s", lang)
			}
			for _, want := range []string{
				`data-pricing-toggle`,
				`id="cloud-panel"`,
				`id="self-hosted-panel"`,
				"pricing.faq",
				"mailto:commercial@gatralaya.com",
				"/docs/" + lang + "/licensing-commercial-use",
				"/docs/" + lang + "/quickstart",
			} {
				if want == "pricing.faq" {
					continue
				}
				if !strings.Contains(html, want) {
					t.Errorf("pricing %s missing %q", lang, want)
				}
			}
		})
	}
}

func TestPricingContainsCloudAndSelfHostedPlans(t *testing.T) {
	html := renderPricing(t, "en")

	for _, want := range []string{
		"Free",
		"Pay as you go",
		"TBD / Contact us",
		"Community",
		"Commercial Internal",
		"Commercial Resale/OEM",
		"Commercial SaaS",
		"Enterprise",
		"IDR 18 million/year",
		"From IDR 36 million/year",
		"Up to 5 customer legal entities",
		"From IDR 60 million/year",
		"Up to 25 customer organizations/tenants",
		"From IDR 120 million/year",
		"Custom quote",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("English pricing missing %q", want)
		}
	}
	if strings.Contains(html, `IDR 18,000,000`) {
		t.Fatal("pricing must use the documented IDR 18 million/year amount")
	}
}

func TestCommunityQuickstartCTAAlignsWithOtherPlanCTAs(t *testing.T) {
	html := renderPricing(t, "en")
	licenseLink := strings.Index(html, `href="/docs/en/licensing-commercial-use"`)
	quickstartLink := strings.Index(html, `href="/docs/en/quickstart"`)
	if licenseLink < 0 || quickstartLink < 0 {
		t.Fatal("expected Community license and quickstart links")
	}
	if licenseLink > quickstartLink {
		t.Error("expected the secondary license link above the primary quickstart CTA")
	}
}

func TestCloudPlanPricesDoNotRepeatPlanNames(t *testing.T) {
	html := renderPricing(t, "en")
	for _, duplicated := range []string{
		`<strong class="text-3xl">Free</strong>`,
		`<strong class="text-3xl">Pay as you go</strong>`,
	} {
		if strings.Contains(html, duplicated) {
			t.Errorf("cloud price should not repeat plan name: %q", duplicated)
		}
	}
	for _, want := range []string{
		`<strong class="text-3xl">No charge</strong>`,
		`<strong class="text-3xl">Usage-based</strong>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("cloud pricing missing distinct price label %q", want)
		}
	}
}

func TestPricingComparisonTablesUseCompactAspectColumns(t *testing.T) {
	html := renderPricing(t, "en")
	if !strings.Contains(html, `scope="col">Aspect</th>`) {
		t.Fatal("pricing comparison should label its aspect columns")
	}
	if got := strings.Count(html, `<thead class="bg-slate-200 dark:bg-slate-700">`); got != 2 {
		t.Errorf("expected both comparison table headers to contrast with their cells, got %d", got)
	}
	if strings.Contains(html, `scope="colgroup"`) {
		t.Fatal("pricing comparison should not use full-width aspect rows")
	}
	for _, want := range []string{
		`scope="col">Free</th>`,
		`scope="col">Pay as you go</th>`,
		`scope="col">SaaS</th>`,
		`scope="row">Included tokens</th>`,
		`px-3 py-2`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("comparison table missing plan heading %q", want)
		}
	}
}

func TestPricingComparisonTablesConstrainHorizontalScrollContainers(t *testing.T) {
	html := renderPricing(t, "en")
	container := `class="card block w-full min-w-0 overflow-x-auto rounded-none bg-white p-0 dark:bg-slate-900/80"`
	for _, want := range []string{
		`grid min-w-0 grid-cols-1 gap-8`,
		container,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("pricing comparison missing constrained horizontal scroll layout %q", want)
		}
	}
	if got := strings.Count(html, container); got != 2 {
		t.Errorf("expected matching backgrounds on both comparison tables, got %d containers", got)
	}
}

func TestPricingHeaderUsesSectionLinks(t *testing.T) {
	html := renderPricing(t, "en")
	headerStart := strings.Index(html, "<header")
	headerEnd := strings.Index(html, "</header>")
	if headerStart == -1 || headerEnd == -1 {
		t.Fatal("expected pricing header")
	}
	header := html[headerStart:headerEnd]
	for _, want := range []string{`href="#paket"`, `href="#perbandingan"`, `href="#faq"`} {
		if !strings.Contains(header, want) {
			t.Errorf("pricing header missing internal section link %q", want)
		}
	}
	if got := strings.Count(header, `fill="currentColor" class="h-4 w-4 shrink-0"`); got != 3 {
		t.Errorf("expected 3 filled pricing navigation icons, got %d", got)
	}
	if strings.Contains(header, `/docs/`) {
		t.Error("pricing header should use internal section links instead of documentation links")
	}
	for _, want := range []string{`id="paket"`, `id="perbandingan"`, `id="faq"`} {
		if !strings.Contains(html, want) {
			t.Errorf("pricing page missing section anchor %q", want)
		}
	}
	navStart := strings.Index(html, `<nav id="mobile-navigation"`)
	if navStart == -1 {
		t.Fatal("expected mobile pricing navigation")
	}
	navEnd := strings.Index(html[navStart:], "</nav>")
	if navEnd == -1 {
		t.Fatal("expected mobile pricing navigation")
	}
	mobileNav := html[navStart : navStart+navEnd]
	for _, want := range []string{`href="#paket"`, `href="#perbandingan"`, `href="#faq"`} {
		if !strings.Contains(mobileNav, want) {
			t.Errorf("mobile pricing navigation missing %q", want)
		}
	}
}

func TestPricingFAQAndBottomCardShareWidth(t *testing.T) {
	html := renderPricing(t, "en")
	faqStart := strings.Index(html, `<section id="faq"`)
	faqEnd := strings.Index(html[faqStart:], "</section>")
	if faqStart == -1 || faqEnd == -1 {
		t.Fatal("expected FAQ section")
	}
	faq := html[faqStart : faqStart+faqEnd]
	if !strings.Contains(faq, `class="mx-auto max-w-4xl"`) {
		t.Fatal("FAQ content should use the bottom card's max width")
	}
	if !strings.Contains(html, `class="card mx-auto max-w-4xl rounded-none`) {
		t.Fatal("expected bottom CTA card max width")
	}
}

func TestPricingFAQAndFinePrint(t *testing.T) {
	html := renderPricing(t, "en")
	if got := strings.Count(html, "<details"); got != 6 {
		t.Fatalf("expected 6 FAQ details, got %d", got)
	}
	if got := strings.Count(html, `d="m6 9 6 6 6-6"`); got != 6 {
		t.Fatalf("expected Tabler-style chevron icon for each FAQ, got %d", got)
	}
	for _, want := range []string{
		"Is there Gatra Cloud?",
		"What are Free tokens and Pay as you go?",
		"Is self-hosted Gatra free?",
		"Does a business have to pay IDR 18 million?",
		"When do I need Resale/OEM or a SaaS license?",
		"How do I request a commercial license or Cloud access?",
		"initial proposals for review",
		"not binding offers",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("pricing fine print/FAQ missing %q", want)
		}
	}
}

func TestPricingLandingNavigationAndFooter(t *testing.T) {
	html := renderLanding(t)
	if strings.Count(html, `href="/pricing"`) < 2 {
		t.Fatal("expected Pricing in landing header and footer")
	}

	pricingHTML := renderPricing(t, "en")
	for _, want := range []string{
		`aria-labelledby="footer-product"`,
		`aria-labelledby="footer-resources"`,
		`aria-labelledby="footer-account"`,
		`href="/pricing"`,
		`href="/docs/en/licensing-commercial-use"`,
		`href="mailto:commercial@gatralaya.com?subject=Gatra%20Sponsorship"`,
		"Become a sponsor",
	} {
		if !strings.Contains(pricingHTML, want) {
			t.Errorf("pricing shared footer missing %q", want)
		}
	}
}

func renderPricing(t *testing.T, lang string) string {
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
		Title   string
		Desc    string
		OGImage string
		framework.PageData
		Page    string
		User    *struct{ Email string }
		Brand   framework.BrandConfig
		BaseURL string
		Year    int
	}{
		Title:    framework.T(lang, "pricing.title"),
		Desc:     framework.T(lang, "pricing.meta_desc"),
		OGImage:  framework.OGImageURL("https://example.test"),
		PageData: framework.PageData{Lang: lang},
		Page:     "pricing",
		Brand:    framework.BrandConfig{Name: "Gatra", Icon: "/static/favicon.svg"},
		BaseURL:  "https://example.test",
		Year:     2026,
	}
	recorder := httptest.NewRecorder()
	if err := tmpl.ExecuteTemplate(recorder, "pricing.gohtml", data); err != nil {
		t.Fatal(err)
	}
	return recorder.Body.String()
}
