package docs

import (
	"bytes"
	"embed"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

//go:embed content/*/*.md
var contentFS embed.FS

const defaultDocsLanguage = "id"

var docsLanguages = [...]string{"id", "en"}

type docMeta struct {
	Title       string
	Description string
	Section     string
	Order       int
	Slug        string
}

type loadedDoc struct {
	meta     docMeta
	html     template.HTML
	headings []DocHeading
}

type docCatalog struct {
	sections []DocSection
	pages    map[string]DocPage
	order    []string
}

var catalogs map[string]*docCatalog
var htmlTagPattern = regexp.MustCompile(`<[^>]*>`)

func init() {
	if err := loadDocs(); err != nil {
		panic("docs: load content: " + err.Error())
	}
}

func loadDocs() error {
	md := newMarkdown()
	catalogs = make(map[string]*docCatalog, len(docsLanguages))
	for _, language := range docsLanguages {
		contentDir := "content/" + language
		entries, err := fs.ReadDir(contentFS, contentDir)
		if err != nil {
			return err
		}

		type docEntry struct {
			doc  loadedDoc
			meta docMeta
		}

		var entriesList []docEntry
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
				continue
			}
			filePath := contentDir + "/" + entry.Name()
			source, err := contentFS.ReadFile(filePath)
			if err != nil {
				return err
			}
			meta, body := parseFrontmatter(string(source))
			meta.Slug = strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
			if meta.Title == "" {
				meta.Title = meta.Slug
			}
			if meta.Section == "" {
				meta.Section = "Docs"
			}
			if meta.Order == 0 {
				meta.Order = 100
			}

			var buf bytes.Buffer
			markdownSource := []byte(body)
			ctx := parser.NewContext()
			if err := md.Convert(markdownSource, &buf, parser.WithContext(ctx)); err != nil {
				return fmt.Errorf("convert %s: %w", filePath, err)
			}
			entriesList = append(entriesList, docEntry{
				meta: meta,
				doc: loadedDoc{
					meta:     meta,
					html:     template.HTML(buf.String()),
					headings: extractHeadings(md, markdownSource),
				},
			})
		}

		sort.Slice(entriesList, func(i, j int) bool {
			if entriesList[i].meta.Section == entriesList[j].meta.Section {
				if entriesList[i].meta.Order == entriesList[j].meta.Order {
					return entriesList[i].meta.Title < entriesList[j].meta.Title
				}
				return entriesList[i].meta.Order < entriesList[j].meta.Order
			}
			return sectionRank(entriesList[i].meta.Section) < sectionRank(entriesList[j].meta.Section)
		})

		catalog := &docCatalog{pages: make(map[string]DocPage)}
		sectionIndex := map[string]int{}
		for _, entry := range entriesList {
			meta := entry.meta
			page := DocPage{
				Slug:        meta.Slug,
				Title:       meta.Title,
				Description: meta.Description,
				Section:     meta.Section,
				HTML:        entry.doc.html,
				Headings:    entry.doc.headings,
			}
			catalog.pages[meta.Slug] = page
			catalog.order = append(catalog.order, meta.Slug)

			idx, ok := sectionIndex[meta.Section]
			if !ok {
				sectionIndex[meta.Section] = len(catalog.sections)
				catalog.sections = append(catalog.sections, DocSection{Key: slugify(meta.Section), Title: meta.Section})
				idx = sectionIndex[meta.Section]
			}
			catalog.sections[idx].Items = append(catalog.sections[idx].Items, DocItem{
				Slug:        meta.Slug,
				Title:       meta.Title,
				Description: meta.Description,
				Href:        "/docs/" + language + "/" + meta.Slug,
			})
		}

		for i, slug := range catalog.order {
			page := catalog.pages[slug]
			if i > 0 {
				prev := catalog.pages[catalog.order[i-1]]
				page.Prev = &DocItem{Slug: prev.Slug, Title: prev.Title, Description: prev.Description, Href: "/docs/" + language + "/" + prev.Slug}
			}
			if i+1 < len(catalog.order) {
				next := catalog.pages[catalog.order[i+1]]
				page.Next = &DocItem{Slug: next.Slug, Title: next.Title, Description: next.Description, Href: "/docs/" + language + "/" + next.Slug}
			}
			catalog.pages[slug] = page
		}
		catalogs[language] = catalog
	}

	return validateCatalogParity(catalogs)
}

func validateCatalogParity(all map[string]*docCatalog) error {
	defaultCatalog := all[defaultDocsLanguage]
	for _, language := range docsLanguages {
		catalog := all[language]
		if catalog == nil || len(catalog.pages) == 0 {
			return fmt.Errorf("no documentation pages for language %q", language)
		}
		for slug := range defaultCatalog.pages {
			if _, ok := catalog.pages[slug]; !ok {
				return fmt.Errorf("missing %s translation for document %q", language, slug)
			}
		}
		for slug := range catalog.pages {
			if _, ok := defaultCatalog.pages[slug]; !ok {
				return fmt.Errorf("document %q in %s has no Indonesian counterpart", slug, language)
			}
		}
	}
	return nil
}

func newMarkdown() goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			highlighting.NewHighlighting(
				highlighting.WithStyle("github"),
				highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
				highlighting.WithGuessLanguage(false),
			),
		),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	)
}

func sectionRank(s string) int {
	// keep known sections in a friendly order; unknowns go last.
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "getting started", "mulai", "mulai di sini", "memulai", "persiapan":
		return 0
	case "guides", "panduan":
		return 1
	case "fitur", "features":
		return 2
	case "job, scheduler, dan mailer", "jobs, scheduler, and mailer":
		return 3
	case "agentic development", "pengembangan agentic", "pengembangan berbasis agen", "pengembangan dengan agen":
		return 4
	case "review", "tinjauan":
		return 5
	case "perbandingan", "comparison":
		return 6
	default:
		return 100
	}
}

func parseFrontmatter(src string) (docMeta, string) {
	var meta docMeta
	s := strings.ReplaceAll(src, "\r\n", "\n")
	if !strings.HasPrefix(s, "---\n") {
		return meta, s
	}
	rest := s[4:]
	idx := strings.Index(rest, "\n---\n")
	if idx < 0 {
		return meta, s
	}
	fm := rest[:idx]
	body := rest[idx+5:]
	for _, line := range strings.Split(fm, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k = strings.TrimSpace(strings.ToLower(k))
		v = strings.TrimSpace(v)
		v = strings.Trim(v, "\"'")
		switch k {
		case "title":
			meta.Title = v
		case "description":
			meta.Description = v
		case "section":
			meta.Section = v
		case "order":
			n, _ := strconv.Atoi(v)
			meta.Order = n
		}
	}
	return meta, strings.TrimPrefix(body, "\n")
}

func extractHeadings(md goldmark.Markdown, source []byte) []DocHeading {
	reader := text.NewReader(source)
	doc := md.Parser().Parse(reader)
	var headings []DocHeading
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		h, ok := n.(*ast.Heading)
		if !ok {
			return ast.WalkContinue, nil
		}
		if h.Level < 2 || h.Level > 3 {
			return ast.WalkContinue, nil
		}
		title := strings.TrimSpace(headingText(h, source))
		if title == "" {
			return ast.WalkContinue, nil
		}
		id, _ := h.AttributeString("id")
		idStr, _ := id.([]byte)
		if len(idStr) == 0 {
			idStr = []byte(slugify(title))
		}
		headings = append(headings, DocHeading{ID: string(idStr), Title: title, Level: h.Level})
		return ast.WalkContinue, nil
	})
	// dedupe IDs
	seen := map[string]int{}
	for i := range headings {
		base := headings[i].ID
		if base == "" {
			base = "section"
		}
		if n, ok := seen[base]; ok {
			n++
			seen[base] = n
			headings[i].ID = fmt.Sprintf("%s-%d", base, n)
		} else {
			seen[base] = 0
			headings[i].ID = base
		}
	}
	return headings
}

func headingText(n ast.Node, source []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(child ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch t := child.(type) {
		case *ast.Text:
			b.Write(t.Segment.Value(source))
			if t.SoftLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.String:
			b.Write(t.Value)
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		isLetter := r >= 'a' && r <= 'z'
		isDigit := r >= '0' && r <= '9'
		if isLetter || isDigit {
			b.WriteRune(r)
			prevDash = false
			continue
		}
		if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "section"
	}
	return out
}

// Catalog mengembalikan daftar seksi navigasi dalam bahasa yang diminta.
func Catalog(language string) []DocSection {
	if catalog := catalogs[language]; catalog != nil {
		return catalog.sections
	}
	return nil
}

// PublicURLs returns the public URLs present in the documentation catalogs.
func PublicURLs() []string {
	var urls []string
	for _, language := range docsLanguages {
		catalog := catalogs[language]
		if catalog == nil {
			continue
		}
		for _, section := range catalog.sections {
			for _, item := range section.Items {
				urls = append(urls, item.Href)
			}
		}
	}
	return urls
}

// DefaultSlug mengembalikan slug halaman docs bawaan untuk bahasa yang diminta.
func DefaultSlug(language string) string {
	if catalog := catalogs[language]; catalog != nil && len(catalog.order) > 0 {
		return catalog.order[0]
	}
	return ""
}

// FindPage mencari halaman berdasarkan bahasa dan slug.
func FindPage(language, slug string) (DocPage, bool) {
	catalog := catalogs[language]
	if catalog == nil {
		return DocPage{}, false
	}
	p, ok := catalog.pages[slug]
	return p, ok
}

// Search mencari halaman berdasarkan judul, deskripsi, section, heading, dan isi.
func Search(language, query string) []DocSearchResult {
	catalog := catalogs[language]
	query = strings.ToLower(strings.TrimSpace(query))
	if catalog == nil || query == "" {
		return []DocSearchResult{}
	}

	results := make([]DocSearchResult, 0)
	for _, slug := range catalog.order {
		page := catalog.pages[slug]
		parts := []string{
			page.Title,
			page.Description,
			page.Section,
			plainText(string(page.HTML)),
		}
		for _, heading := range page.Headings {
			parts = append(parts, heading.Title)
		}
		if strings.Contains(strings.ToLower(strings.Join(parts, "\n")), query) {
			results = append(results, DocSearchResult{
				Slug:        page.Slug,
				Title:       page.Title,
				Description: page.Description,
				Section:     page.Section,
				Href:        "/docs/" + language + "/" + page.Slug,
			})
		}
		if len(results) == 20 {
			break
		}
	}
	return results
}

func plainText(source string) string {
	return html.UnescapeString(htmlTagPattern.ReplaceAllString(source, " "))
}

func isDocsLanguage(language string) bool {
	_, ok := catalogs[language]
	return ok
}

// PageView mengubah DocPage ke bentuk JSON/SSR.
func PageView(p DocPage) DocPageView {
	return DocPageView(p)
}

// ensure util imported used
