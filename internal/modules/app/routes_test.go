package app

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gatralaya/framework/internal/framework/core"
)

func TestAppRegisterOnlyMountsDashboardRoutes(t *testing.T) {
	app, err := framework.New(framework.Config{DatabaseURL: filepath.Join(t.TempDir(), "app.db")})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = app.Shutdown(t.Context()) })
	Register(app)

	health := httptest.NewRecorder()
	app.Mux().ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/health", nil))
	if health.Code != http.StatusOK {
		t.Errorf("GET /health status = %d, want %d", health.Code, http.StatusOK)
	}

	static := httptest.NewRecorder()
	staticReq := httptest.NewRequest(http.MethodGet, "/static/css/app.min.css", nil)
	_, staticPattern := app.Mux().Handler(staticReq)
	app.Mux().ServeHTTP(static, staticReq)
	if staticPattern != "GET /static/" {
		t.Errorf("static route pattern = %q, want framework GET /static/", staticPattern)
	}

	for _, path := range []string{"/robots.txt", "/sitemap.xml", "/pricing", "/"} {
		recorder := httptest.NewRecorder()
		app.Mux().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if path == "/" {
			if recorder.Code != http.StatusNotFound {
				t.Errorf("GET %s status = %d, want %d", path, recorder.Code, http.StatusNotFound)
			}
			continue
		}
		if recorder.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want %d", path, recorder.Code, http.StatusNotFound)
		}
	}

	for _, path := range []string{"/app", "/@alice@example.com/app"} {
		recorder := httptest.NewRecorder()
		app.Mux().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusSeeOther {
			t.Errorf("GET %s status = %d, want %d", path, recorder.Code, http.StatusSeeOther)
		}
		if location := recorder.Header().Get("Location"); location != "/login" {
			t.Errorf("GET %s Location = %q, want /login", path, location)
		}
	}
}

func TestAppRoutesStayInTheirMountScopes(t *testing.T) {
	handler := &Handler{}
	if got := rootRoutes(handler); len(got) != 1 || got[0].Path != "/app" {
		t.Fatalf("root routes = %#v, want only /app", got)
	}
	if rootRoutes(handler)[0].Access != framework.AccessPublic {
		t.Fatal("dashboard route must let the handler redirect guests to /login")
	}
	if got := userRoutes(handler); len(got) != 1 || got[0].Path != "/{username}/app" {
		t.Fatalf("user routes = %#v, want only /{username}/app", got)
	}
	if userRoutes(handler)[0].Access != framework.AccessPublic {
		t.Fatal("user dashboard route must let the handler redirect guests to /login")
	}
}
