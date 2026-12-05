package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoginPageRendersCenteredCardWithoutSiteShell(t *testing.T) {
	handler := NewHandler(nil)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/login", nil)

	handler.loginPage(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	body := recorder.Body.String()
	if !strings.Contains(body, `class="flex min-h-dvh items-center justify-center`) {
		t.Fatal("login page does not render a vertically and horizontally centered layout")
	}
	if strings.Contains(body, "md:grid-cols-") || strings.Contains(body, "SiteNav") {
		t.Fatal("login page unexpectedly renders the site shell")
	}
	if !strings.Contains(body, `src="/static/js/auth.js?v=dev"`) {
		t.Fatal("login page does not load the auth bundle")
	}
	if !strings.Contains(body, `/static/css/app.min.css?v=dev`) {
		t.Fatal("login page does not version its stylesheet URL")
	}
}
