package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework/core"
)

func TestAuthenticatedAuthPageIncludesFavicon(t *testing.T) {
	previousCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "user-1", true }
	t.Cleanup(func() { framework.CurrentUser = previousCurrentUser })

	handler := NewHandler(nil).WithBaseURL("https://example.test")
	recorder := httptest.NewRecorder()
	handler.authPage(recorder, httptest.NewRequest(http.MethodGet, "/auth", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if !strings.Contains(recorder.Body.String(), `<link rel="icon" type="image/svg+xml" href="/static/favicon.svg" />`) {
		t.Fatal("authenticated auth page is missing favicon")
	}
	if !strings.Contains(recorder.Body.String(), `<meta property="og:image" content="https://example.test/static/og-image.png" />`) {
		t.Fatal("authenticated auth page is missing the Open Graph image")
	}
}

func TestLoginPageRendersCenteredCardWithoutSiteShell(t *testing.T) {
	handler := NewHandler(nil).WithBaseURL("https://example.test")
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
	if !strings.Contains(body, `href="/"`) || !strings.Contains(body, `mt-3 flex h-10 w-full items-center justify-center gap-2 rounded-none`) {
		t.Fatal("login page does not render a CTA back to the landing page")
	}
	logoIndex := strings.Index(body, `viewBox="0 0 800 700"`)
	titleSkeletonIndex := strings.Index(body, `class="mb-6 text-center"`)
	cardIndex := strings.Index(body, `class="card rounded-none"`)
	if logoIndex < 0 || titleSkeletonIndex <= logoIndex || cardIndex <= titleSkeletonIndex ||
		!strings.Contains(body, `mx-auto mb-3 h-8 w-8`) ||
		strings.Contains(body, "min-h-[327px]") {
		t.Fatal("login page does not place the sign-in title below the logo and above the form card")
	}
	if !strings.Contains(body, `src="/static/js/auth.js?v=dev"`) {
		t.Fatal("login page does not load the auth bundle")
	}
	if !strings.Contains(body, `<meta property="og:image" content="https://example.test/static/og-image.png" />`) {
		t.Fatal("login page is missing the Open Graph image")
	}
	if !strings.Contains(body, `/static/css/app.min.css?v=dev`) {
		t.Fatal("login page does not version its stylesheet URL")
	}
}

func TestOTPHandlersCreateAccountAndSession(t *testing.T) {
	sent := stubOTPSender(t, false)
	t.Setenv("GATRA_DEV", "1")
	db := testDB(t)
	handler := NewHandler(NewService(NewRepository(db), "handler-secret"))

	request := httptest.NewRequest(http.MethodPost, "/api/auth/otp/request", strings.NewReader(`{"email":"new@example.com"}`))
	request.Header.Set("Content-Type", "application/json")
	requestRecorder := httptest.NewRecorder()
	handler.requestOTP(requestRecorder, request)
	if requestRecorder.Code != http.StatusOK {
		t.Fatalf("request OTP status = %d, body = %s", requestRecorder.Code, requestRecorder.Body.String())
	}
	var response struct {
		DevCode string `json:"dev_code"`
	}
	if err := json.Unmarshal(requestRecorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	code := response.DevCode
	if len(code) != 6 || sent["new@example.com"] != "" {
		t.Fatalf("kode development tidak sesuai: response=%q sent=%q", code, sent["new@example.com"])
	}

	verify := httptest.NewRequest(http.MethodPost, "/api/auth/otp/verify", strings.NewReader(
		`{"email":"new@example.com","code":"`+code+`"}`,
	))
	verify.Header.Set("Content-Type", "application/json")
	verifyRecorder := httptest.NewRecorder()
	handler.verifyOTP(verifyRecorder, verify)
	if verifyRecorder.Code != http.StatusOK {
		t.Fatalf("verify OTP status = %d, body = %s", verifyRecorder.Code, verifyRecorder.Body.String())
	}
	if cookie := verifyRecorder.Result().Cookies(); len(cookie) != 1 || cookie[0].Name != "gatra_session" {
		t.Fatalf("cookie sesi tidak dibuat: %v", cookie)
	}
	if user, err := NewRepository(db).GetUserByEmail("new@example.com"); err != nil || user == nil {
		t.Fatalf("akun baru tidak dibuat: user=%+v err=%v", user, err)
	}
}

func TestOTPHandlersRejectInvalidEmailAndExpiredCode(t *testing.T) {
	stubOTPSender(t, false)
	handler := NewHandler(NewService(NewRepository(testDB(t)), "handler-secret"))

	request := httptest.NewRequest(http.MethodPost, "/api/auth/otp/request", strings.NewReader(`{"email":"invalid"}`))
	requestRecorder := httptest.NewRecorder()
	handler.requestOTP(requestRecorder, request)
	if requestRecorder.Code != http.StatusBadRequest {
		t.Fatalf("email invalid status = %d, want %d", requestRecorder.Code, http.StatusBadRequest)
	}

	verify := httptest.NewRequest(http.MethodPost, "/api/auth/otp/verify", strings.NewReader(`{"email":"new@example.com","code":"123456"}`))
	verifyRecorder := httptest.NewRecorder()
	handler.verifyOTP(verifyRecorder, verify)
	if verifyRecorder.Code != http.StatusUnauthorized {
		t.Fatalf("kode tak diminta status = %d, want %d", verifyRecorder.Code, http.StatusUnauthorized)
	}
}
