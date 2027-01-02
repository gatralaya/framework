package docs

import (
	"bytes"
	"strings"
	"testing"
)

func TestMarkdownSupportsGFM(t *testing.T) {
	source := []byte("| Name | Value |\n| --- | --- |\n| Gatra | framework |\n\n~~old~~\n\n```go\nfmt.Println(\"ok\")\n```\n")
	var output bytes.Buffer
	if err := newMarkdown().Convert(source, &output); err != nil {
		t.Fatal(err)
	}

	rendered := output.String()
	for _, want := range []string{"<table>", "<del>old</del>", `class="chroma"`, `class="s"`} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered markdown missing %q:\n%s", want, rendered)
		}
	}
}

func TestMarkdownPreservesMermaidFenceLanguage(t *testing.T) {
	source := []byte("```mermaid\nflowchart TD\n  A --> B\n```\n")
	var output bytes.Buffer
	if err := newMarkdown().Convert(source, &output); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(output.String(), `class="language-mermaid"`) {
		t.Fatalf("rendered Mermaid fence has no language marker:\n%s", output.String())
	}
}

func TestAgenticDevelopmentPageIsCatalogued(t *testing.T) {
	page, ok := FindPage("id", "agentic-development")
	if !ok {
		t.Fatal("agentic development page not found")
	}
	if page.Title == "" || page.Section == "" {
		t.Fatalf("unexpected agentic development page metadata: %+v", page)
	}
}

func TestFeatureAndIntegrationPagesAreCatalogued(t *testing.T) {
	want := []string{"tasks-module", "workspaces-module", "job", "whatsapp-module", "scheduler", "mailer", "module-usage"}
	for _, tc := range []struct {
		language string
		section  string
	}{
		{language: "id", section: "Fitur"},
		{language: "en", section: "Features"},
	} {
		for _, slug := range want {
			page, ok := FindPage(tc.language, slug)
			if !ok {
				t.Fatalf("%s page %q not found", tc.language, slug)
			}
			if page.Section != tc.section {
				t.Errorf("%s page %q section = %q, want %q", tc.language, slug, page.Section, tc.section)
			}
		}

		var got []string
		for _, section := range Catalog(tc.language) {
			if section.Title != tc.section {
				continue
			}
			for _, item := range section.Items {
				got = append(got, item.Slug)
			}
		}
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("%s %s items = %v, want %v", tc.language, tc.section, got, want)
		}
	}
}

func TestCatalogHasFourMainSections(t *testing.T) {
	for _, tc := range []struct {
		language string
		want     []string
	}{
		{language: "id", want: []string{"Memulai", "Panduan", "Fitur", "Perbandingan"}},
		{language: "en", want: []string{"Getting started", "Guides", "Features", "Comparison"}},
	} {
		sections := Catalog(tc.language)
		var got []string
		for _, section := range sections {
			got = append(got, section.Title)
		}
		if strings.Join(got, ",") != strings.Join(tc.want, ",") {
			t.Errorf("%s sections = %v, want %v", tc.language, got, tc.want)
		}
	}
}

func TestCatalogLoads(t *testing.T) {
	sections := Catalog("id")
	if len(sections) == 0 {
		t.Fatal("expected sections")
	}
	total := 0
	for _, s := range sections {
		if s.Title == "" {
			t.Fatalf("section missing title: %+v", s)
		}
		for _, it := range s.Items {
			if it.Slug == "" || it.Title == "" || it.Href == "" {
				t.Fatalf("invalid item: %+v", it)
			}
			total++
		}
	}
	if total == 0 {
		t.Fatal("expected doc items")
	}
}

func TestFindPageDefault(t *testing.T) {
	slug := DefaultSlug("id")
	if slug == "" {
		t.Fatal("default slug empty")
	}
	p, ok := FindPage("id", slug)
	if !ok {
		t.Fatalf("default page not found: %s", slug)
	}
	if p.Title == "" || p.Slug == "" {
		t.Fatalf("invalid page: %+v", p)
	}
	if string(p.HTML) == "" {
		t.Fatal("expected rendered html")
	}
	if len(p.Headings) == 0 {
		t.Fatal("expected headings")
	}
}

func TestFindPageNotFound(t *testing.T) {
	if _, ok := FindPage("id", "nope-does-not-exist"); ok {
		t.Fatal("expected not found")
	}
}

func TestSearchMatchesTitleDescriptionAndContent(t *testing.T) {
	results := Search("id", "Gatra")
	if len(results) == 0 {
		t.Fatal("expected search results")
	}
	found := false
	for _, result := range results {
		if result.Slug != "" && result.Title != "" && result.Href == "/docs/id/"+result.Slug {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("unexpected search results: %+v", results)
	}
	if got := Search("id", " "); len(got) != 0 {
		t.Fatalf("empty search returned %d results", len(got))
	}
}

func TestPageView(t *testing.T) {
	p, ok := FindPage("id", DefaultSlug("id"))
	if !ok {
		t.Fatal("missing page")
	}
	v := PageView(p)
	if v.HTML == "" || v.Title != p.Title || v.Slug != p.Slug {
		t.Fatalf("unexpected view: %+v", v)
	}
}

func TestCatalogLocalesHaveMatchingDocuments(t *testing.T) {
	for _, language := range docsLanguages {
		sections := Catalog(language)
		if len(sections) == 0 {
			t.Fatalf("no sections for %s", language)
		}
		for _, section := range sections {
			for _, item := range section.Items {
				if _, ok := FindPage(language, item.Slug); !ok {
					t.Errorf("%s catalog references missing page %q", language, item.Slug)
				}
				if want := "/docs/" + language + "/" + item.Slug; item.Href != want {
					t.Errorf("%s page %q href = %q, want %q", language, item.Slug, item.Href, want)
				}
			}
		}
	}

	idCatalog := catalogs["id"]
	enCatalog := catalogs["en"]
	if len(idCatalog.pages) != len(enCatalog.pages) {
		t.Fatalf("locale page counts differ: id=%d en=%d", len(idCatalog.pages), len(enCatalog.pages))
	}
	if strings.Join(idCatalog.order, ",") != strings.Join(enCatalog.order, ",") {
		t.Fatalf("locale page order differs: id=%v en=%v", idCatalog.order, enCatalog.order)
	}
	for slug := range idCatalog.pages {
		if _, ok := enCatalog.pages[slug]; !ok {
			t.Errorf("English translation missing for %q", slug)
		}
	}
}

func TestPublicURLsMatchCatalogItems(t *testing.T) {
	var want []string
	for _, language := range docsLanguages {
		for _, section := range Catalog(language) {
			for _, item := range section.Items {
				want = append(want, item.Href)
			}
		}
	}

	got := PublicURLs()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("public URLs = %v, want catalog URLs %v", got, want)
	}
}
