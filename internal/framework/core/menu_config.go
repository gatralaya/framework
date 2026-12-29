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

// BannerConfig menyimpan info konfigurasi yang ditampilkan pada banner di
// atas header halaman publik. Text kosong berarti banner tidak ditampilkan;
// URL kosong berarti CTA tidak ditampilkan.
type BannerConfig struct {
	Text   string `json:"text"`
	TextID string `json:"text_id"`
	TextEN string `json:"text_en"`
	URL    string `json:"url"`
}

// TextFor mengembalikan teks banner sesuai bahasa.
func (b BannerConfig) TextFor(lang string) string {
	switch lang {
	case "id":
		if b.TextID != "" {
			return b.TextID
		}
	case "en":
		if b.TextEN != "" {
			return b.TextEN
		}
	}
	if b.Text != "" {
		return b.Text
	}
	if lang == "id" && b.TextID != "" {
		return b.TextID
	}
	if lang == "en" && b.TextEN != "" {
		return b.TextEN
	}
	if b.TextID != "" {
		return b.TextID
	}
	if b.TextEN != "" {
		return b.TextEN
	}
	return ""
}

// UnmarshalJSON menerima beberapa alias key untuk text dan url.
func (b *BannerConfig) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		// Dukung bentuk string sederhana sebagai text.
		var text string
		if err := json.Unmarshal(data, &text); err == nil {
			b.Text = text
			return nil
		}
		return err
	}
	for key, value := range raw {
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "text", "message", "title", "description", "content", "body", "info", "label":
			// Dukung text sebagai string atau objek {id,en}.
			var text string
			if err := json.Unmarshal(value, &text); err == nil {
				if text != "" {
					b.Text = text
				}
				continue
			}
			var localized struct {
				ID string `json:"id"`
				EN string `json:"en"`
			}
			if err := json.Unmarshal(value, &localized); err == nil {
				if localized.ID != "" {
					b.TextID = localized.ID
				}
				if localized.EN != "" {
					b.TextEN = localized.EN
				}
				continue
			}
			var localizedMap map[string]string
			if err := json.Unmarshal(value, &localizedMap); err == nil {
				if v, ok := localizedMap["id"]; ok && v != "" {
					b.TextID = v
				}
				if v, ok := localizedMap["en"]; ok && v != "" {
					b.TextEN = v
				}
			}
		case "text_id", "textid", "id_text":
			var text string
			if err := json.Unmarshal(value, &text); err == nil && text != "" {
				b.TextID = text
			}
		case "text_en", "texten", "en_text":
			var text string
			if err := json.Unmarshal(value, &text); err == nil && text != "" {
				b.TextEN = text
			}
		case "url", "link", "href", "cta", "cta_url", "ctaurl", "target", "detail", "details":
			var url string
			if err := json.Unmarshal(value, &url); err == nil {
				if url != "" {
					b.URL = url
				}
			}
		}
	}
	return nil
}

// MarshalJSON mempertahankan bentuk kanonik text/url dan teks lokal.
func (b BannerConfig) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Text   string `json:"text,omitempty"`
		TextID string `json:"text_id,omitempty"`
		TextEN string `json:"text_en,omitempty"`
		URL    string `json:"url,omitempty"`
	}{Text: b.Text, TextID: b.TextID, TextEN: b.TextEN, URL: b.URL})
}

// MenuConfig menyimpan konfigurasi aplikasi (menu + brand + seo + banner).
// Menu yang disebut di Exclude tidak akan tampil di navigasi.
// Default (file tidak ada / kosong) = semua menu tampil, brand/SEO bawaan.
type MenuConfig struct {
	Exclude      []string     `json:"exclude"`
	Brand        BrandConfig  `json:"brand"`
	SEO          SEOConfig    `json:"seo"`
	Banner       BannerConfig `json:"banner"`
	Announcement BannerConfig `json:"announcement"`
	Info         BannerConfig `json:"info"`
	Notice       BannerConfig `json:"notice"`
	TopBar       BannerConfig `json:"topbar"`
	TopBanner    BannerConfig `json:"top_banner"`
	Promo        BannerConfig `json:"promo"`
}

var (
	menuCfgMu   sync.RWMutex
	menuExclude map[string]bool
	menuCfgAll  = true // fail-safe: semua tampil
	brandCfg    BrandConfig
	seoCfg      SEOConfig
	bannerCfg   BannerConfig
)

// LoadMenuConfig membaca konfigurasi menu dari path.
// Bila path kosong, fallback ke "config.json".
// Bila file tidak ada atau invalid, fail-safe: semua menu tampil.
func LoadMenuConfig(path string) {
	if path == "" {
		path = "config.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		log.Printf("[menu] %s tidak dapat dibaca (%v) — semua menu ditampilkan", path, err)
		menuCfgMu.Lock()
		menuExclude = nil
		menuCfgAll = true
		brandCfg = BrandConfig{}
		seoCfg = SEOConfig{}
		bannerCfg = BannerConfig{}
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
		bannerCfg = BannerConfig{}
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
	// Pilih banner pertama yang terisi dari alias key yang didukung.
	banner := cfg.Banner
	if banner.Text == "" && banner.URL == "" {
		banner = cfg.Announcement
	}
	if banner.Text == "" && banner.URL == "" {
		banner = cfg.Info
	}
	if banner.Text == "" && banner.URL == "" {
		banner = cfg.Notice
	}
	if banner.Text == "" && banner.URL == "" {
		banner = cfg.TopBar
	}
	if banner.Text == "" && banner.URL == "" {
		banner = cfg.TopBanner
	}
	if banner.Text == "" && banner.URL == "" {
		banner = cfg.Promo
	}

	menuCfgMu.Lock()
	menuExclude = set
	menuCfgAll = false
	brandCfg = cfg.Brand
	seoCfg = cfg.SEO
	bannerCfg = banner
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

// Alias tipe untuk kompatibilitas nama yang mungkin dipakai.
type InfoConfig = BannerConfig
type AnnouncementConfig = BannerConfig
type NoticeConfig = BannerConfig
type TopBarConfig = BannerConfig
type PromoConfig = BannerConfig
type InfoBannerConfig = BannerConfig
type AnnouncementBannerConfig = BannerConfig

// Banner mengembalikan konfigurasi banner/info saat ini.
func Banner() BannerConfig {
	menuCfgMu.RLock()
	defer menuCfgMu.RUnlock()
	return bannerCfg
}

// Info adalah alias Banner.
func Info() BannerConfig {
	return Banner()
}

// Announcement adalah alias Banner.
func Announcement() BannerConfig {
	return Banner()
}

// Notice adalah alias Banner.
func Notice() BannerConfig {
	return Banner()
}

// TopBar adalah alias Banner.
func TopBar() BannerConfig {
	return Banner()
}

// Promo adalah alias Banner.
func Promo() BannerConfig {
	return Banner()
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
