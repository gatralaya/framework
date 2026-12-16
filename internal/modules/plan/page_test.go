package plan

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework/core"
)

func TestPlanPageUsesSharedAppBootstrapAndPreservesLegacyURL(t *testing.T) {
	previous := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "user-1", true }
	t.Cleanup(func() { framework.CurrentUser = previous })

	handler := NewHandler("https://example.test")
	recorder := httptest.NewRecorder()
	handler.planPage(
		recorder,
		httptest.NewRequest(http.MethodGet, "/@alice@example.test/plan?view=quarter", nil),
	)

	body := recorder.Body.String()
	if recorder.Code != http.StatusOK ||
		!strings.Contains(body, "/static/js/entry.js") ||
		!strings.Contains(body, `"path":"/@alice@example.test/plan?view=quarter"`) {
		t.Fatalf("plan page did not preserve its shared SPA bootstrap URL: status=%d body=%s", recorder.Code, body)
	}
	if strings.Contains(body, "window.__INITIAL_DATA__ =") {
		t.Fatal("plan template must leave initial-data parsing to the shared entry")
	}
}
