package docs

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"path/filepath"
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

//go:embed content/*.md
var contentFS embed.FS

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

var (
	loadedSections []DocSection
	loadedPages    map[string]DocPage
	loadedOrder    []string
)

func init() {
	if err := loadDocs(); err != nil {
		panic("docs: load content: " + err.Error())
	}
}

func loadDocs() error {
	md := newMarkdown()
	entries, err := fs.ReadDir(contentFS, "content")
	if err != nil {
		return err
	}

	type docEntry struct {
		doc  loadedDoc
		meta docMeta
	}

	var entriesList []docEntry
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		b, err := contentFS.ReadFile("content/" + e.Name())
		if err != nil {
			return err
		}
		meta, body := parseFrontmatter(string(b))
		meta.Slug = strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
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
		source := []byte(body)
		ctx := parser.NewContext()
		if err := md.Convert(source, &buf, parser.WithContext(ctx)); err != nil {
			return fmt.Errorf("convert %s: %w", e.Name(), err)
		}
		headings := extractHeadings(md, source)
		entriesList = append(entriesList, docEntry{
			meta: meta,
			doc: loadedDoc{
				meta:     meta,
				html:     template.HTML(buf.String()),
				headings: headings,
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

	loadedPages = map[string]DocPage{}
	sectionIndex := map[string]int{}
	for _, e := range entriesList {
		meta := e.meta
		page := DocPage{
			Slug:        meta.Slug,
			Title:       meta.Title,
			Description: meta.Description,
			Section:     meta.Section,
			HTML:        e.doc.html,
			Headings:    e.doc.headings,
		}
		loadedPages[meta.Slug] = page
		loadedOrder = append(loadedOrder, meta.Slug)

		idx, ok := sectionIndex[meta.Section]
		if !ok {
			sectionIndex[meta.Section] = len(loadedSections)
			loadedSections = append(loadedSections, DocSection{Key: slugify(meta.Section), Title: meta.Section})
			idx = sectionIndex[meta.Section]
		}
		loadedSections[idx].Items = append(loadedSections[idx].Items, DocItem{
			Slug:        meta.Slug,
			Title:       meta.Title,
			Description: meta.Description,
			Href:        "/docs/" + meta.Slug,
		})
	}

	// wire prev/next
	for i, slug := range loadedOrder {
		p := loadedPages[slug]
		if i > 0 {
			prev := loadedPages[loadedOrder[i-1]]
			p.Prev = &DocItem{Slug: prev.Slug, Title: prev.Title, Description: prev.Description, Href: "/docs/" + prev.Slug}
		}
		if i+1 < len(loadedOrder) {
			next := loadedPages[loadedOrder[i+1]]
			p.Next = &DocItem{Slug: next.Slug, Title: next.Title, Description: next.Description, Href: "/docs/" + next.Slug}
		}
		loadedPages[slug] = p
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
	case "getting started":
		return 0
	case "guides":
		return 1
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

// Catalog mengembalikan daftar seksi navigasi.
func Catalog() []DocSection { return loadedSections }

// DefaultSlug mengembalikan slug halaman docs bawaan.
func DefaultSlug() string {
	if len(loadedOrder) > 0 {
		return loadedOrder[0]
	}
	return "introduction"
}

// FindPage mencari halaman berdasarkan slug.
func FindPage(slug string) (DocPage, bool) {
	p, ok := loadedPages[slug]
	return p, ok
}

// PageView mengubah DocPage ke bentuk JSON/SSR.
func PageView(p DocPage) DocPageView {
	return DocPageView{
		Slug:        p.Slug,
		Title:       p.Title,
		Description: p.Description,
		Section:     p.Section,
		HTML:        p.HTML,
		Headings:    p.Headings,
		Prev:        p.Prev,
		Next:        p.Next,
	}
}

// ensure util imported used
