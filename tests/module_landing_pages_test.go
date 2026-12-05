package framework_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework"
	"github.com/gatralaya/framework/internal/modules/auth"
	_ "github.com/gatralaya/framework/internal/modules/index"
	_ "github.com/gatralaya/framework/internal/modules/tasks"
)

// TestModuleLandingPages memastikan login terbuka untuk tamu dan halaman privat
// mengalihkan tamu ke /login.
func TestModuleLandingPages(t *testing.T) {
	a, err := framework.New(framework.Config{DatabaseURL: filepath.Join(t.TempDir(), "app.db")})
	if err != nil {
		t.Fatalf("inisialisasi app: %v", err)
	}
	defer func() { _ = a.DB().Close() }()
	a.MountModules()
	a.MountPages(framework.Config{})

	cases := []struct {
		name         string
		path         string
		status       int
		redirectTo   string
		containsBody string
	}{
		{name: "halaman app tanpa sesi", path: "/app", status: http.StatusSeeOther, redirectTo: "/login"},
		{name: "halaman auth tanpa sesi", path: "/auth", status: http.StatusSeeOther, redirectTo: "/login"},
		{name: "halaman login", path: "/login", status: http.StatusOK, containsBody: "min-h-dvh items-center justify-center"},
		{name: "halaman tasks tanpa sesi", path: "/tasks", status: http.StatusSeeOther, redirectTo: "/login"},
		{name: "api tasks tanpa sesi", path: "/api/tasks", status: http.StatusUnauthorized},
		{name: "api me tanpa sesi", path: "/api/auth/me", status: http.StatusUnauthorized},
	}

	t.Run("CTA landing mengarahkan pengunjung ke quickstart dan aplikasi", func(t *testing.T) {
		w := httptest.NewRecorder()
		a.Mux().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, harap %d", w.Code, http.StatusOK)
		}
		if got := strings.Count(w.Body.String(), `href="/docs/quickstart"`); got != 2 {
			t.Errorf("jumlah CTA ke quickstart = %d, harap 2", got)
		}
		if got := strings.Count(w.Body.String(), `href="/app"`); got != 3 {
			t.Errorf("jumlah tautan ke aplikasi = %d, harap 3", got)
		}
		if strings.Contains(w.Body.String(), `href="/auth"`) {
			t.Error("landing masih memiliki tautan langsung ke halaman auth")
		}
	})

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			a.Mux().ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))

			if w.Code != tc.status {
				t.Fatalf("status = %d, harap %d", w.Code, tc.status)
			}
			if tc.redirectTo != "" {
				if got := w.Header().Get("Location"); got != tc.redirectTo {
					t.Errorf("Location = %q, harap %q", got, tc.redirectTo)
				}
			}
			if tc.containsBody != "" && !strings.Contains(w.Body.String(), tc.containsBody) {
				t.Errorf("body tidak mengandung %q", tc.containsBody)
			}
		})
	}

	t.Run("halaman terlindungi dapat dibuka saat sudah login", func(t *testing.T) {
		svc := auth.NewService(auth.NewRepository(a.DB().DB))
		if _, err := svc.RegisterUser("uji@example.com", "rahasia123"); err != nil {
			t.Fatalf("register: %v", err)
		}
		res, err := svc.Authenticate("uji@example.com", "rahasia123")
		if err != nil {
			t.Fatalf("authenticate: %v", err)
		}
		for _, path := range []string{"/app", "/tasks", "/auth"} {
			t.Run(path, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodGet, path, nil)
				req.AddCookie(&http.Cookie{Name: "gatra_session", Value: res.Token})
				w := httptest.NewRecorder()
				a.Mux().ServeHTTP(w, req)

				if w.Code != http.StatusOK {
					t.Fatalf("status = %d, harap %d", w.Code, http.StatusOK)
				}
				if path == "/auth" && !strings.Contains(w.Body.String(), "/static/js/auth.js") {
					t.Error("body tidak mengandung bundle auth.js")
				}
			})
		}
	})
}
