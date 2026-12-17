package framework

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTempMenuCfg(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "config.json")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	return p
}

func resetMenuConfig(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		LoadMenuConfig("/path/yang/tidak/ada.json")
	})
}

func TestLoadMenuConfigExclude(t *testing.T) {
	resetMenuConfig(t)
	p := writeTempMenuCfg(t, `{"exclude": ["tasks"]}`)
	LoadMenuConfig(p)
	if !IsMenuExcluded("tasks") {
		t.Fatal("tasks harus excluded")
	}
	if IsMenuExcluded("auth") {
		t.Fatal("auth tidak boleh excluded")
	}
}

func TestLoadMenuConfigEmpty(t *testing.T) {
	resetMenuConfig(t)
	p := writeTempMenuCfg(t, `{"exclude": []}`)
	LoadMenuConfig(p)
	if IsMenuExcluded("tasks") {
		t.Fatal("exclude kosong = semua tampil")
	}
}

func TestLoadMenuConfigMissingFailSafe(t *testing.T) {
	resetMenuConfig(t)
	LoadMenuConfig("/path/yang/tidak/ada.json")
	if IsMenuExcluded("tasks") || IsMenuExcluded("dashboard") {
		t.Fatal("fail-safe: file hilang = semua tampil")
	}
}

func TestLoadMenuConfigInvalidJSONFailSafe(t *testing.T) {
	resetMenuConfig(t)
	p := writeTempMenuCfg(t, `{ bukan json }`)
	LoadMenuConfig(p)
	if IsMenuExcluded("tasks") {
		t.Fatal("fail-safe: json invalid = semua tampil")
	}
}

func TestMenuFiltersExcluded(t *testing.T) {
	resetMenuConfig(t)
	// Pastikan config bersih (semua tampil) lalu pasang exclude.
	p := writeTempMenuCfg(t, `{"exclude": ["z_hidden", "z_hidden_child"]}`)
	LoadMenuConfig(p)

	before := len(registered)
	RegisterMenu(MenuItem{Key: "z_hidden", Href: "/z", LabelKey: "app.menu.z"})
	RegisterMenu(MenuItem{
		Key:      "z_visible",
		Href:     "/v",
		LabelKey: "app.menu.v",
		Children: []MenuItem{
			{Key: "z_hidden_child", Href: "/hidden", LabelKey: "app.menu.hidden"},
			{Key: "z_visible_child", Href: "/visible", LabelKey: "app.menu.visible"},
		},
	})
	t.Cleanup(func() {
		menuMu.Lock()
		registered = registered[:before]
		menuMu.Unlock()
	})

	menu := Menu()
	for _, it := range menu {
		if it.Key == "z_hidden" {
			t.Fatalf("menu z_hidden seharusnya tidak tampil: %+v", menu)
		}
	}
	found := false
	for _, it := range menu {
		if it.Key == "z_visible" {
			found = true
		}
	}
	if !found {
		t.Fatalf("menu z_visible harus tampil: %+v", menu)
	}
	for _, item := range menu {
		for _, child := range item.Children {
			if child.Key == "z_hidden_child" {
				t.Fatalf("submenu z_hidden_child seharusnya tidak tampil: %+v", menu)
			}
		}
	}
	for _, item := range menu {
		if item.Key == "z_visible" && len(item.Children) != 1 {
			t.Fatalf("submenu z_visible = %+v; want only visible child", item.Children)
		}
	}
}

func TestLoadMenuConfigBrand(t *testing.T) {
	resetMenuConfig(t)
	p := writeTempMenuCfg(t, `{"exclude":[],"brand":{"name":"Acme","icon":"/static/acme.svg"}}`)
	LoadMenuConfig(p)
	b := Brand()
	if b.Name != "Acme" || b.Icon != "/static/acme.svg" {
		t.Fatalf("brand tidak terbaca: %+v", b)
	}
}

func TestLoadMenuConfigBrandDefaultOnMissing(t *testing.T) {
	resetMenuConfig(t)
	p := writeTempMenuCfg(t, `{"exclude":[],"brand":{"name":"X","icon":"/x.svg"}}`)
	LoadMenuConfig(p)
	LoadMenuConfig("/path/yang/tidak/ada.json")
	b := Brand()
	if b.Name != "" || b.Icon != "" {
		t.Fatalf("brand harus reset saat config hilang: %+v", b)
	}
}

func TestLoadMenuConfigSEO(t *testing.T) {
	resetMenuConfig(t)
	p := writeTempMenuCfg(t, `{"seo":{"title":"Acme App","description":"Aplikasi Acme"}}`)
	LoadMenuConfig(p)
	s := SEO()
	if s.Title != "Acme App" || s.Description != "Aplikasi Acme" {
		t.Fatalf("seo tidak terbaca: %+v", s)
	}
}

func TestOGImageURLUsesConfiguredImageAndBaseURL(t *testing.T) {
	resetMenuConfig(t)
	LoadMenuConfig(writeTempMenuCfg(t, `{"seo":{"image":"/static/custom-og.png"}}`))

	if got, want := OGImageURL("https://example.test/"), "https://example.test/static/custom-og.png"; got != want {
		t.Fatalf("OGImageURL() = %q, want %q", got, want)
	}
}

func TestOGImageURLDefaultsToSharedImage(t *testing.T) {
	resetMenuConfig(t)

	if got, want := OGImageURL("https://example.test"), "https://example.test/static/og-image.png"; got != want {
		t.Fatalf("OGImageURL() = %q, want %q", got, want)
	}
}

func TestLoadMenuConfigSEOResetOnMissing(t *testing.T) {
	resetMenuConfig(t)
	p := writeTempMenuCfg(t, `{"seo":{"title":"X","description":"Y"}}`)
	LoadMenuConfig(p)
	LoadMenuConfig("/path/yang/tidak/ada.json")
	s := SEO()
	if s.Title != "" || s.Description != "" {
		t.Fatalf("seo harus reset saat config hilang: %+v", s)
	}
}
