package app

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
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

func TestAppPageBootstrapPreservesNamespacedDeepLink(t *testing.T) {
	previous := framework.ResolveCurrentUser
	framework.ResolveCurrentUser = func(*http.Request) (string, bool, error) {
		return "alice", true, nil
	}
	t.Cleanup(func() { framework.ResolveCurrentUser = previous })

	tmpl, err := parseTemplates(template.FuncMap{})
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(tmpl, framework.Config{Env: "test"})
	request := httptest.NewRequest(
		http.MethodGet,
		"/@alice@example.test/app?view=activity",
		nil,
	)
	recorder := httptest.NewRecorder()
	handler.App(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	body := recorder.Body.String()
	if !strings.Contains(body, "/static/js/entry.js") {
		t.Fatal("app bootstrap does not load the shared entry")
	}
	if strings.Contains(body, "window.__INITIAL_DATA__ =") {
		t.Fatal("app template must leave initial-data parsing to the shared entry")
	}
	if !strings.Contains(body, `"path":"/@alice@example.test/app?view=activity"`) {
		t.Fatal("app bootstrap does not preserve the namespaced request URL")
	}
	if !strings.Contains(body, `data-dashboard-skeleton-hero`) ||
		!strings.Contains(body, `data-dashboard-skeleton`) ||
		strings.Contains(body, `max-w-md`) {
		t.Fatal("app bootstrap does not include the dashboard-shaped loading skeleton")
	}
	for _, want := range []string{
		`class="flex h-14 shrink-0 items-center justify-between gap-2 border-b border-slate-200/70 bg-white/60 px-3 backdrop-blur-md md:hidden`,
		`class="flex h-14 shrink-0 items-center justify-between gap-2 border-b border-slate-200/70 bg-white/60 px-3 backdrop-blur-md md:h-16 md:px-6`,
		`class="hidden h-8 w-8 shrink-0 items-center justify-center border border-slate-200 bg-white/70 shadow-sm backdrop-blur md:inline-flex`,
		`class="flex h-14 shrink-0 items-center justify-end gap-1.5 border-b border-slate-200/70 bg-white/60 px-4 backdrop-blur-md md:h-16`,
		`h-7 w-7 shrink-0 animate-pulse rounded-full`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("app shell skeleton header is missing %q", want)
		}
	}
	if strings.Contains(body, `h-8 w-16 animate-pulse rounded-none`) {
		t.Fatal("app shell skeleton still includes removed header preference controls")
	}
}

func TestDashboardSkeletonMatchesVisibleMenuFeatures(t *testing.T) {
	menu := []framework.MenuItem{
		{Key: "dashboard"},
		{Key: "tasks", DescKey: "tasks.description"},
		{Key: "workspaces"},
		{Key: "usage", VisibilityEndpoint: "/api/usage"},
	}
	got := dashboardSkeleton(appSkeleton, menu)
	if cards := strings.Count(got, `data-dashboard-skeleton-card`); cards != 3 {
		t.Fatalf("dashboard skeleton cards = %d, want 3", cards)
	}
	if descriptions := strings.Count(got, `class="mt-4 space-y-2"`); descriptions != 2 {
		t.Fatalf("dashboard skeleton descriptions = %d, want 2", descriptions)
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
	if got := userRoutes(handler); len(got) != 2 || got[0].Path != "/{username}/app" || got[1].Path != "/{username}/whatsapp" {
		t.Fatalf("user routes = %#v, want /{username}/app and /{username}/whatsapp", got)
	}
	if userRoutes(handler)[0].Access != framework.AccessPublic {
		t.Fatal("user dashboard route must let the handler redirect guests to /login")
	}
}
