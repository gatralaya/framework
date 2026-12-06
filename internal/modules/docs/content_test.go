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
	page, ok := FindPage("agentic-development")
	if !ok {
		t.Fatal("agentic development page not found")
	}
	if page.Title != "Pengembangan berbantuan agen" || page.Section != "Agentic development" {
		t.Fatalf("unexpected agentic development page metadata: %+v", page)
	}
}

func TestJobSchedulerMailerPagesAreGrouped(t *testing.T) {
	const section = "Job, scheduler, dan mailer"
	want := []string{"job", "scheduler", "mailer", "module-usage"}

	for _, slug := range want {
		page, ok := FindPage(slug)
		if !ok {
			t.Fatalf("page %q not found", slug)
		}
		if page.Section != section {
			t.Errorf("%s section = %q, want %q", slug, page.Section, section)
		}
	}

	var got []string
	for _, s := range Catalog() {
		if s.Title != section {
			continue
		}
		for _, item := range s.Items {
			got = append(got, item.Slug)
		}
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("%s items = %v, want %v", section, got, want)
	}
}

func TestCatalogLoads(t *testing.T) {
	sections := Catalog()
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
	slug := DefaultSlug()
	if slug == "" {
		t.Fatal("default slug empty")
	}
	p, ok := FindPage(slug)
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
	if _, ok := FindPage("nope-does-not-exist"); ok {
		t.Fatal("expected not found")
	}
}

func TestPageView(t *testing.T) {
	p, ok := FindPage(DefaultSlug())
	if !ok {
		t.Fatal("missing page")
	}
	v := PageView(p)
	if v.HTML == "" || v.Title != p.Title || v.Slug != p.Slug {
		t.Fatalf("unexpected view: %+v", v)
	}
}
