package insights

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework/core"
)

func TestInsightsPageUsesSharedAppBootstrapAndPreservesLegacyURL(t *testing.T) {
	previous := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "user-1", true }
	t.Cleanup(func() { framework.CurrentUser = previous })

	handler := NewHandler(nil, nil).WithBaseURL("https://example.test")
	recorder := httptest.NewRecorder()
	handler.page(
		recorder,
		httptest.NewRequest(http.MethodGet, "/@alice@example.test/insights?range=month", nil),
	)

	body := recorder.Body.String()
	if recorder.Code != http.StatusOK ||
		!strings.Contains(body, "/static/js/entry.js") ||
		!strings.Contains(body, `"path":"/@alice@example.test/insights?range=month"`) {
		t.Fatalf("insights page did not preserve its shared SPA bootstrap URL: status=%d body=%s", recorder.Code, body)
	}
	if strings.Contains(body, "window.__INITIAL_DATA__ =") {
		t.Fatal("insights template must leave initial-data parsing to the shared entry")
	}
}

func TestSprintChartHasOneCanonicalPublicRoute(t *testing.T) {
	handler := NewHandler(nil, nil)
	routes := routes(handler)
	found := 0
	for _, route := range routes {
		if route.Method != http.MethodGet || !strings.HasPrefix(route.Path, "/insights/sprints/") {
			continue
		}
		found++
		if route.Path != "/insights/sprints/burndown" {
			t.Errorf("unexpected sprint chart page route %s", route.Path)
		}
		if route.Access != framework.AccessPublic {
			t.Errorf("GET %s access = %v, want public", route.Path, route.Access)
		}
	}
	if found != 1 {
		t.Fatalf("registered %d sprint chart page routes, want exactly one", found)
	}
}

func TestVelocityHasOneCanonicalPublicRoute(t *testing.T) {
	handler := NewHandler(nil, nil)
	routes := routes(handler)
	found := 0
	for _, route := range routes {
		if route.Method != http.MethodGet || route.Path != "/insights/velocity" {
			continue
		}
		found++
		if route.Access != framework.AccessPublic {
			t.Errorf("GET %s access = %v, want public", route.Path, route.Access)
		}
	}
	if found != 1 {
		t.Fatalf("registered %d velocity page routes, want exactly one", found)
	}
}

func TestSprintCompletionHasOneCanonicalPublicRoute(t *testing.T) {
	handler := NewHandler(nil, nil)
	routes := routes(handler)
	found := 0
	for _, route := range routes {
		if route.Method != http.MethodGet || route.Path != "/insights/sprint-completion" {
			continue
		}
		found++
		if route.Access != framework.AccessPublic {
			t.Errorf("GET %s access = %v, want public", route.Path, route.Access)
		}
	}
	if found != 1 {
		t.Fatalf("registered %d sprint completion page routes, want exactly one", found)
	}
}

func TestSprintCompletionRouteIsPrivate(t *testing.T) {
	handler := NewHandler(nil, nil)
	for _, route := range routes(handler) {
		if route.Method == http.MethodGet && route.Path == "/api/insights/sprint-completion" {
			if route.Access != framework.AccessPrivate {
				t.Fatalf("sprint completion route access = %v, want private", route.Access)
			}
			return
		}
	}
	t.Fatal("sprint completion API route is not registered")
}
