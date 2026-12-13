package framework

import "sync"

// MenuItem adalah satu entri navigasi aplikasi (mis. modul) yang tampil di
// sidebar /app. Label dan deskripsi memakai key i18n agar diterjemahkan di
// frontend (t(labelKey)); Go hanya membawa key-nya.
type MenuItem struct {
	Key              string     `json:"key"`
	Href             string     `json:"href"`
	LabelKey         string     `json:"labelKey"`
	DescKey          string     `json:"descKey,omitempty"`
	ExpandLabelKey   string     `json:"expandLabelKey,omitempty"`
	CollapseLabelKey string     `json:"collapseLabelKey,omitempty"`
	Children         []MenuItem `json:"children,omitempty"`
	AfterKey         string     `json:"-"`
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

// Menu mengembalikan seluruh entri navigasi: dashboard lebih dulu, lalu modul
// sesuai urutan pendaftaran (urutan init package = urutan blank import).
// Item yang disebut di exclude pada data/config.json (LoadMenuConfig) tidak
// ditampilkan. Default (tanpa konfigurasi) = semua tampil.
func Menu() []MenuItem {
	menuMu.RLock()
	defer menuMu.RUnlock()
	out := make([]MenuItem, 0, len(registered)+1)
	if !IsMenuExcluded(dashboardMenu.Key) {
		out = append(out, dashboardMenu)
	}
	ordered := append([]MenuItem(nil), registered...)
	for _, item := range registered {
		if item.AfterKey == "" {
			continue
		}
		target := -1
		source := -1
		for i := range ordered {
			if ordered[i].Key == item.AfterKey {
				target = i
			}
			if ordered[i].Key == item.Key {
				source = i
			}
		}
		if target == -1 || source == -1 || source == target+1 {
			continue
		}
		moved := ordered[source]
		ordered = append(ordered[:source], ordered[source+1:]...)
		if source < target {
			target--
		}
		ordered = append(ordered, MenuItem{})
		copy(ordered[target+2:], ordered[target+1:])
		ordered[target+1] = moved
	}
	for _, it := range ordered {
		if IsMenuExcluded(it.Key) {
			continue
		}
		out = append(out, it)
	}
	return out
}
