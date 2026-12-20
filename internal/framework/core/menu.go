package framework

import "sync"

// MenuItem adalah satu entri navigasi aplikasi (mis. modul) yang tampil di
// sidebar /app. Label dan deskripsi memakai key i18n agar diterjemahkan di
// frontend (t(labelKey)); Go hanya membawa key-nya.
type MenuItem struct {
	Key                string     `json:"key"`
	Href               string     `json:"href"`
	LabelKey           string     `json:"labelKey"`
	DescKey            string     `json:"descKey,omitempty"`
	ExpandLabelKey     string     `json:"expandLabelKey,omitempty"`
	CollapseLabelKey   string     `json:"collapseLabelKey,omitempty"`
	VisibilityEndpoint string     `json:"visibilityEndpoint,omitempty"`
	Children           []MenuItem `json:"children,omitempty"`
	// ParentKey nests a module menu item under the matching menu item.
	ParentKey string `json:"-"`
	// AfterKey places an item after another menu item, independent of import order.
	AfterKey string `json:"-"`
	AtEnd    bool   `json:"atEnd,omitempty"`
}

// dashboardMenu adalah entri bawaan untuk halaman /app; selalu pertama.
var dashboardMenu = MenuItem{
	Key:      "dashboard",
	Href:     "/app",
	LabelKey: "app.menu.dashboard",
}

var (
	menuMu     sync.RWMutex
	registered []MenuItem
)

// RegisterMenu mendaftarkan satu fitur/modul ke navigasi aplikasi. Dipanggil
// dari Register modul sehingga menu otomatis bertambah saat modul baru
// di-blank-import di main.go.
func RegisterMenu(item MenuItem) {
	menuMu.Lock()
	defer menuMu.Unlock()
	registered = append(registered, item)
}

// Menu mengembalikan navigasi dengan Dashboard lebih dulu. Modul dapat
// menggunakan ParentKey untuk membuat submenu, AfterKey untuk menentukan
// posisi relatif, atau AtEnd untuk memindahkan menu ke bagian akhir. Item yang
// disebut di exclude pada data/config.json (LoadMenuConfig) tidak ditampilkan.
// Default (tanpa konfigurasi) = semua tampil.
func Menu() []MenuItem {
	menuMu.RLock()
	defer menuMu.RUnlock()
	nested := nestMenuItems(registered)
	regular := make([]MenuItem, 0, len(nested))
	atEnd := make([]MenuItem, 0, len(nested))
	for _, item := range nested {
		if item.AtEnd {
			atEnd = append(atEnd, item)
		} else {
			regular = append(regular, item)
		}
	}
	ordered := orderMenuItems(regular, dashboardMenu.Key)
	ordered = append(ordered, orderMenuItems(atEnd, "")...)

	out := make([]MenuItem, 0, len(ordered)+1)
	if !IsMenuExcluded(dashboardMenu.Key) {
		out = append(out, dashboardMenu)
	}
	for _, it := range ordered {
		if IsMenuExcluded(it.Key) {
			continue
		}
		it.Children = filterExcludedMenuItems(it.Children)
		out = append(out, it)
	}
	return out
}

func nestMenuItems(items []MenuItem) []MenuItem {
	roots := make([]MenuItem, 0, len(items))
	childrenByParent := make(map[string][]MenuItem)
	for _, item := range items {
		if item.ParentKey == "" {
			roots = append(roots, item)
			continue
		}
		childrenByParent[item.ParentKey] = append(
			childrenByParent[item.ParentKey],
			item,
		)
	}

	var attachChildren func(MenuItem) MenuItem
	attachChildren = func(item MenuItem) MenuItem {
		children := make([]MenuItem, 0, len(item.Children)+len(childrenByParent[item.Key]))
		children = append(children, item.Children...)
		children = append(children, childrenByParent[item.Key]...)
		item.Children = orderMenuItems(children, "")
		for index := range item.Children {
			item.Children[index] = attachChildren(item.Children[index])
		}
		return item
	}
	for index := range roots {
		roots[index] = attachChildren(roots[index])
	}
	return roots
}

// IsPlatformAdmin reports whether userID is a platform admin. It is implemented by
// the admin module when registered; the default denies everyone.
var IsPlatformAdmin = func(userID string) bool { return false }

// MenuForUser returns the application menu filtered for userID. Non-admin users
// do not receive the admin entry, so the client never needs to probe its
// visibility endpoint for them.
func MenuForUser(userID string) []MenuItem {
	base := Menu()
	if IsPlatformAdmin(userID) {
		return base
	}
	return filterMenuItemsByKey(base, "admin")
}

func filterMenuItemsByKey(items []MenuItem, key string) []MenuItem {
	filtered := make([]MenuItem, 0, len(items))
	for _, item := range items {
		if item.Key == key {
			continue
		}
		item.Children = filterMenuItemsByKey(item.Children, key)
		filtered = append(filtered, item)
	}
	return filtered
}

func filterExcludedMenuItems(items []MenuItem) []MenuItem {
	filtered := make([]MenuItem, 0, len(items))
	for _, item := range items {
		if IsMenuExcluded(item.Key) {
			continue
		}
		item.Children = filterExcludedMenuItems(item.Children)
		filtered = append(filtered, item)
	}
	return filtered
}

func orderMenuItems(items []MenuItem, anchorKey string) []MenuItem {
	byKey := make(map[string]bool, len(items))
	for _, item := range items {
		byKey[item.Key] = true
	}
	after := make(map[string][]MenuItem)
	roots := make([]MenuItem, 0, len(items))
	for _, item := range items {
		if item.AfterKey != "" && (item.AfterKey == anchorKey || byKey[item.AfterKey]) {
			after[item.AfterKey] = append(after[item.AfterKey], item)
		} else {
			roots = append(roots, item)
		}
	}

	ordered := make([]MenuItem, 0, len(items))
	visited := make(map[string]bool, len(items))
	var appendTree func(MenuItem)
	appendTree = func(item MenuItem) {
		if visited[item.Key] {
			return
		}
		visited[item.Key] = true
		ordered = append(ordered, item)
		for _, child := range after[item.Key] {
			appendTree(child)
		}
	}
	if anchorKey != "" {
		for _, item := range after[anchorKey] {
			appendTree(item)
		}
	}
	for _, item := range roots {
		appendTree(item)
	}
	for _, item := range items {
		appendTree(item)
	}
	return ordered
}
