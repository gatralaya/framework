package framework

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

// CookieName menyimpan pilihan bahasa pengguna.
const CookieName = "gatra_lang"

// DefaultLang adalah bahasa cadangan bila cookie tidak ada/tidak dikenal.
const DefaultLang = "id"

// Supported adalah daftar bahasa yang didukung (berkas locales/<lang>.json).
var Supported = []string{"id", "en"}

var (
	mu           sync.RWMutex
	dicts        = map[string]map[string]string{}
	assetVersion = "dev"
	appVersion   = "dev"
)

// Load membaca semua berkas bahasa dari dir (mis. "locales").
func Load(dir string) error {
	next := make(map[string]map[string]string, len(Supported))
	for _, lang := range Supported {
		path := filepath.Join(dir, lang+".json")
		b, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("baca locale %s: %w", path, err)
		}
		var d map[string]string
		if err := json.Unmarshal(b, &d); err != nil {
			return fmt.Errorf("parse locale %s: %w", path, err)
		}
		next[lang] = d
	}
	mu.Lock()
	dicts = next
	mu.Unlock()
	return nil
}

// Resolve menentukan bahasa dari cookie; selain itu bahasa default.
func Resolve(r *http.Request) string {
	if c, err := r.Cookie(CookieName); err == nil && IsSupported(c.Value) {
		return c.Value
	}
	return DefaultLang
}

// T mengembalikan terjemahan key pada bahasa, dengan cadangan ke default,
// lalu ke key itu sendiri (memudahkan menemukan teks yang belum diterjemahkan).
func T(lang, key string) string {
	mu.RLock()
	defer mu.RUnlock()
	if v, ok := dicts[lang][key]; ok && v != "" {
		return v
	}
	if v, ok := dicts[DefaultLang][key]; ok && v != "" {
		return v
	}
	return key
}

// PageData adalah data bahasa untuk template: {{ .Lang }} dan {{ .T "key" }}.
// T adalah method (bukan field func) karena html/template hanya menerima
// argumen pada method.
type PageData struct {
	Lang string
}

// T menerjemahkan key pada bahasa PageData.
func (d PageData) T(key string) string {
	return T(d.Lang, key)
}

// AssetVersion mengembalikan versi aset yang ditanam saat build.
func (PageData) AssetVersion() string {
	return assetVersion
}

// AppVersion mengembalikan versi aplikasi yang ditanam saat build.
func (PageData) AppVersion() string {
	return appVersion
}

// SetCookie menyimpan pilihan bahasa pengguna (bertahan 1 tahun).
func SetCookie(w http.ResponseWriter, lang string) {
	if !IsSupported(lang) {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    lang,
		Path:     "/",
		MaxAge:   365 * 24 * 3600,
		SameSite: http.SameSiteLaxMode,
		Secure:   os.Getenv("APP_ENV") == "production",
	})
}

// IsSupported melaporkan apakah lang termasuk bahasa yang didukung.
func IsSupported(lang string) bool {
	for _, l := range Supported {
		if lang == l {
			return true
		}
	}
	return false
}
