package framework

import (
	"encoding/json"
	"log"
	"os"
	"strings"
	"sync"
)

const defaultOGImage = "/static/og-image.png"

// BrandConfig menyimpan konfigurasi identitas brand (nama & ikon).
// Icon adalah URL/path gambar; kosong berarti memakai ikon bawaan.
type BrandConfig struct {
	Name string `json:"name"`
	Icon string `json:"icon"`
}

// SEOConfig menyimpan metadata SEO landing page dan gambar Open Graph bersama.
// Title/Description kosong berarti fallback ke teks i18n bawaan;
// Image kosong berarti memakai gambar Open Graph bawaan untuk SSR.
type SEOConfig struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Image       string `json:"image"`
}

// MenuConfig menyimpan konfigurasi aplikasi (menu + brand + seo).
// Menu yang disebut di Exclude tidak akan tampil di navigasi.
// Default (file tidak ada / kosong) = semua menu tampil, brand/SEO bawaan.
type MenuConfig struct {
	Exclude []string    `json:"exclude"`
	Brand   BrandConfig `json:"brand"`
	SEO     SEOConfig   `json:"seo"`
}

var (
	menuCfgMu   sync.RWMutex
	menuExclude map[string]bool
	menuCfgAll  = true // fail-safe: semua tampil
	brandCfg    BrandConfig
	seoCfg      SEOConfig
)

// LoadMenuConfig membaca konfigurasi menu dari path.
// Bila path kosong, fallback ke "data/config.json".
// Bila file tidak ada atau invalid, fail-safe: semua menu tampil.
func LoadMenuConfig(path string) {
	if path == "" {
		path = "data/config.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		log.Printf("[menu] %s tidak dapat dibaca (%v) — semua menu ditampilkan", path, err)
		menuCfgMu.Lock()
		menuExclude = nil
		menuCfgAll = true
		brandCfg = BrandConfig{}
		seoCfg = SEOConfig{}
		menuCfgMu.Unlock()
		return
	}
	var cfg MenuConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		log.Printf("[menu] %s invalid JSON (%v) — semua menu ditampilkan", path, err)
		menuCfgMu.Lock()
		menuExclude = nil
		menuCfgAll = true
		brandCfg = BrandConfig{}
		seoCfg = SEOConfig{}
		menuCfgMu.Unlock()
		return
	}
	set := make(map[string]bool, len(cfg.Exclude))
	for _, e := range cfg.Exclude {
		if e == "" {
			continue
		}
		set[e] = true
	}
	menuCfgMu.Lock()
	menuExclude = set
	menuCfgAll = false
	brandCfg = cfg.Brand
	seoCfg = cfg.SEO
	menuCfgMu.Unlock()
}

// Brand mengembalikan konfigurasi brand saat ini.
func Brand() BrandConfig {
	menuCfgMu.RLock()
	defer menuCfgMu.RUnlock()
	return brandCfg
}

// SEO mengembalikan konfigurasi SEO landing saat ini.
func SEO() SEOConfig {
	menuCfgMu.RLock()
	defer menuCfgMu.RUnlock()
	return seoCfg
}

// OGImageURL mengembalikan URL absolut gambar Open Graph yang dikonfigurasi.
func OGImageURL(baseURL string) string {
	image := SEO().Image
	if image == "" {
		image = defaultOGImage
	}
	if strings.HasPrefix(image, "https://") || strings.HasPrefix(image, "http://") {
		return image
	}
	if baseURL == "" {
		return image
	}
	return strings.TrimRight(baseURL, "/") + "/" + strings.TrimLeft(image, "/")
}

// IsMenuExcluded melaporkan apakah key menu disembunyikan dari navigasi.
func IsMenuExcluded(key string) bool {
	menuCfgMu.RLock()
	defer menuCfgMu.RUnlock()
	if menuCfgAll {
		return false
	}
	return menuExclude[key]
}
