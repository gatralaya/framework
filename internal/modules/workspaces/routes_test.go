package workspaces

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework/core"
)

func TestRoutes(t *testing.T) {
	want := map[string]bool{
		"GET /workspaces": true,

		"GET /api/workspaces":                                          true,
		"POST /api/workspaces":                                         true,
		"GET /api/workspaces/{id}":                                     true,
		"PATCH /api/workspaces/{id}":                                   true,
		"DELETE /api/workspaces/{id}":                                  true,
		"GET /api/workspaces/{id}/members":                             true,
		"POST /api/workspaces/{id}/members/{user_id}/remove":           true,
		"DELETE /api/workspaces/{id}/members/me":                       true,
		"POST /api/workspaces/{id}/invitations":                        true,
		"GET /api/workspaces/{id}/invitations":                         true,
		"POST /api/workspaces/{id}/invitations/{invitation_id}/resend": true,
		"DELETE /api/workspaces/{id}/invitations/{invitation_id}":      true,
		"POST /api/workspaces/{id}/transfer-ownership":                 true,
		"GET /api/workspace-invitations/{id}":                          true,
		"POST /api/workspace-invitations/{id}/accept":                  true,
	}

	for _, r := range routes(&Handler{}) {
		key := r.Method + " " + r.Path
		if !want[key] {
			t.Errorf("rute tak terduga: %s", key)
			continue
		}
		delete(want, key)
	}
	for key := range want {
		t.Errorf("rute hilang: %s", key)
	}
}

func TestWorkspacesPageIncludesOpenGraphImage(t *testing.T) {
	previousCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "user-1", true }
	t.Cleanup(func() { framework.CurrentUser = previousCurrentUser })

	handler := NewHandler(nil, "https://example.test")
	recorder := httptest.NewRecorder()
	handler.workspacesPage(recorder, httptest.NewRequest(http.MethodGet, "/workspaces", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if !strings.Contains(recorder.Body.String(), `<meta property="og:image" content="https://example.test/static/og-image.png" />`) {
		t.Fatal("workspaces page is missing the Open Graph image")
	}
	if strings.Contains(recorder.Body.String(), "animate-pulse") {
		t.Fatal("workspaces page should leave loading UI to React")
	}
}
