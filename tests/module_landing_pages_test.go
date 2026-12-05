package framework_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework"
	"github.com/gatralaya/framework/internal/modules/auth"
	_ "github.com/gatralaya/framework/internal/modules/tasks"
)

// TestModuleLandingPages memastikan halaman modul berada di path nama modul,
// endpoint data tetap di /api, dan pengunjung tanpa sesi diarahkan ke /auth.
func TestModuleLandingPages(t *testing.T) {
	a, err := framework.New(framework.Config{DatabaseURL: filepath.Join(t.TempDir(), "app.db")})
	if err != nil {
		t.Fatalf("inisialisasi app: %v", err)
	}
	defer func() { _ = a.DB().Close() }()
	a.MountModules()

	cases := []struct {
		name         string
		path         string
		status       int
		redirectTo   string
		containsBody string
	}{
		{name: "halaman auth", path: "/auth", status: http.StatusOK, containsBody: "/static/js/auth.js"},
		{name: "alias login", path: "/login", status: http.StatusMovedPermanently, redirectTo: "/auth"},
		{name: "halaman tasks tanpa sesi", path: "/tasks", status: http.StatusSeeOther, redirectTo: "/auth"},
		{name: "api tasks tanpa sesi", path: "/api/tasks", status: http.StatusUnauthorized},
		{name: "api me tanpa sesi", path: "/api/auth/me", status: http.StatusUnauthorized},
	}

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

	t.Run("halaman auth tetap terbuka saat sudah login (tanpa redirect)", func(t *testing.T) {
		// Buat user + sesi valid, lalu buka /auth dengan cookie-nya.
		svc := auth.NewService(auth.NewRepository(a.DB().DB))
		if _, err := svc.RegisterUser("uji@example.com", "rahasia123"); err != nil {
			t.Fatalf("register: %v", err)
		}
		res, err := svc.Authenticate("uji@example.com", "rahasia123")
		if err != nil {
			t.Fatalf("authenticate: %v", err)
		}
		req := httptest.NewRequest(http.MethodGet, "/auth", nil)
		req.AddCookie(&http.Cookie{Name: "gatra_session", Value: res.Token})
		w := httptest.NewRecorder()
		a.Mux().ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, harap 200 (tidak boleh redirect ke /app)", w.Code)
		}
		if !strings.Contains(w.Body.String(), "/static/js/auth.js") {
			t.Errorf("body tidak mengandung bundle auth.js")
		}
	})
}
