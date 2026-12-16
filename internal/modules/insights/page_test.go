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
