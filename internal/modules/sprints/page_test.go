package sprints

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework/core"
)

func TestSprintsPageUsesSharedAppBootstrapAndPreservesLegacyURL(t *testing.T) {
	previous := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "user-1", true }
	t.Cleanup(func() { framework.CurrentUser = previous })

	handler := NewHandler(nil).WithBaseURL("https://example.test")
	recorder := httptest.NewRecorder()
	handler.sprintsPage(
		recorder,
		httptest.NewRequest(http.MethodGet, "/@alice@example.test/sprints?view=timeline", nil),
	)

	body := recorder.Body.String()
	if recorder.Code != http.StatusOK ||
		!strings.Contains(body, "/static/js/entry.js") ||
		!strings.Contains(body, `"path":"/@alice@example.test/sprints?view=timeline"`) {
		t.Fatalf("sprints page did not preserve its shared SPA bootstrap URL: status=%d body=%s", recorder.Code, body)
	}
	if strings.Contains(body, "window.__INITIAL_DATA__ =") {
		t.Fatal("sprints template must leave initial-data parsing to the shared entry")
	}
}
