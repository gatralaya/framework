package sprints

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework/core"
)

func TestPlanPageUsesSharedAppBootstrap(t *testing.T) {
	previous := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "user-1", true }
	t.Cleanup(func() { framework.CurrentUser = previous })

	handler := NewPlanHandler("https://example.test")
	recorder := httptest.NewRecorder()
	handler.planPage(
		recorder,
		httptest.NewRequest(http.MethodGet, "/@alice@example.test/sprints/plan?view=quarter", nil),
	)

	body := recorder.Body.String()
	if recorder.Code != http.StatusOK ||
		!strings.Contains(body, "/static/js/entry.js") ||
		!strings.Contains(body, `"path":"/@alice@example.test/sprints/plan?view=quarter"`) {
		t.Fatalf("Plan page did not preserve its shared SPA bootstrap URL: status=%d body=%s", recorder.Code, body)
	}
	if strings.Contains(body, "window.__INITIAL_DATA__ =") {
		t.Fatal("plan template must leave initial-data parsing to the shared entry")
	}
}

func TestPlanLegacyRouteRedirectsToSprintsPlanAndPreservesQuery(t *testing.T) {
	handler := NewPlanHandler("https://example.test")
	req := httptest.NewRequest(http.MethodGet, "/@alice@example.test/plan?workspace=ws-1", nil)
	req.SetPathValue("username", "@alice@example.test")
	recorder := httptest.NewRecorder()
	handler.planRedirect(recorder, req)
	if recorder.Code != http.StatusMovedPermanently ||
		recorder.Header().Get("Location") != "/@alice@example.test/sprints/plan?workspace=ws-1" {
		t.Fatalf("legacy Plan redirect = %d %q", recorder.Code, recorder.Header().Get("Location"))
	}
}
