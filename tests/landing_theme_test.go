package framework_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/gatralaya/framework/internal/framework/builtins"
	"github.com/gatralaya/framework/internal/framework/core"
)

// TestLandingThemeSwitch memastikan halaman depan punya tombol tema yang
// menyimpan pilihan ke cookie yang sama dengan halaman aplikasi (gatra_theme).
func TestLandingThemeSwitch(t *testing.T) {
	if !moduleRegistered("index") {
		t.Skip("private landing-theme test skipped: private index module is not registered; restore internal/private/index/module.go to run it")
	}

	if err := framework.Load("../locales"); err != nil {
		t.Fatalf("load locale: %v", err)
	}

	cfg := framework.Config{DatabaseURL: filepath.Join(t.TempDir(), "app.db")}
	a, err := framework.New(cfg)
	if err != nil {
		t.Fatalf("inisialisasi app: %v", err)
	}
	defer func() { _ = a.DB().Close() }()
	a.MountModules()
	a.MountPages(cfg)

	w := httptest.NewRecorder()
	a.Mux().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, harap 200", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{"data-theme-toggle", "gatra_theme", "Ganti tema"} {
		if !strings.Contains(body, want) {
			t.Errorf("landing tidak mengandung %q", want)
		}
	}
	if !strings.Contains(body, `const dark = m ? m[1] === "dark" : true;`) {
		t.Error("landing harus memakai tema gelap sebagai default tanpa preferensi tersimpan")
	}
	// Tema harus diterapkan sebelum paint agar tidak berkedip.
	if strings.Index(body, "gatra_theme") > strings.Index(body, "</head>") {
		t.Errorf("skrip tema harus berada di dalam <head> sebelum paint")
	}
}
