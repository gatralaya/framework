package docs

import "testing"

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
