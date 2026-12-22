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
	if !strings.Contains(body, `href="/"`) || !strings.Contains(body, `mt-3 flex h-10 w-full items-center justify-center gap-2 rounded`) {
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

func TestOTPHandlersReturnCapacityFullBeforeSideEffects(t *testing.T) {
	if err := framework.Load("../../../locales"); err != nil {
		t.Fatal(err)
	}
	db := testDB(t)
	service := NewService(NewRepository(db), "handler-secret")
	service.SetAdmissionChecker(func() bool { return true })
	handler := NewHandler(service)

	assertCapacityFull := func(recorder *httptest.ResponseRecorder, lang string) {
		t.Helper()
		if recorder.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503; body=%s", recorder.Code, recorder.Body.String())
		}
		if got := recorder.Header().Get("Content-Type"); got != "application/json" {
			t.Fatalf("Content-Type = %q, want application/json", got)
		}
		if got := recorder.Header().Get("Retry-After"); got != "" {
			t.Fatalf("Retry-After = %q, want omitted when no estimate is available", got)
		}
		var response map[string]json.RawMessage
		if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		if len(response) != 2 {
			t.Fatalf("response contains unexpected fields: %s", recorder.Body.String())
		}
		var code, message string
		if err := json.Unmarshal(response["code"], &code); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(response["error"], &message); err != nil {
			t.Fatal(err)
		}
		if code != "CAPACITY_FULL" {
			t.Fatalf("capacity code = %q, want CAPACITY_FULL", code)
		}
		if want := framework.T(lang, "err.capacity_full"); message != want {
			t.Fatalf("capacity message = %q, want localized %q", message, want)
		}
		body := recorder.Body.String()
		for _, privateTerm := range []string{"threshold", "pool", "handle", "goroutine", "heap", "disk"} {
			if strings.Contains(strings.ToLower(body), privateTerm) {
				t.Fatalf("capacity response exposes internal detail %q: %s", privateTerm, body)
			}
		}
	}

	for _, test := range []struct {
		name string
		lang string
		body string
		run  func(http.ResponseWriter, *http.Request)
	}{
		{
			name: "request in Indonesian",
			lang: "id",
			body: `{"email":"blocked@example.com"}`,
			run:  handler.requestOTP,
		},
		{
			name: "request in English",
			lang: "en",
			body: `{"email":"blocked@example.com"}`,
			run:  handler.requestOTP,
		},
		{
			name: "verify in Indonesian",
			lang: "id",
			body: `{"email":"blocked@example.com","code":"123456"}`,
			run:  handler.verifyOTP,
		},
		{
			name: "verify in English",
			lang: "en",
			body: `{"email":"blocked@example.com","code":"123456"}`,
			run:  handler.verifyOTP,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/auth/otp", strings.NewReader(test.body))
			request.AddCookie(&http.Cookie{Name: framework.CookieName, Value: test.lang})
			recorder := httptest.NewRecorder()
			test.run(recorder, request)
			assertCapacityFull(recorder, test.lang)
			if len(recorder.Result().Cookies()) != 0 {
				t.Fatal("capacity refusal set a session cookie")
			}
		})
	}
	if user, err := NewRepository(db).GetUserByEmail("blocked@example.com"); err != nil || user != nil {
		t.Fatalf("capacity refusal created account: user=%+v err=%v", user, err)
	}
}

func TestOTPHandlersCreateAccountAndSession(t *testing.T) {
	sent := stubOTPSender(t, false)
	t.Setenv("GATRA_DEV", "1")
	db := testDB(t)
	if err := NewRepository(db).CreateUserFromStore("new-id", "new@example.com"); err != nil {
		t.Fatalf("daftar user: %v", err)
	}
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

func TestAuthenticatedSessionAndOTPLoginWithCapacityGate(t *testing.T) {
	stubOTPSender(t, false)
	t.Setenv("GATRA_DEV", "1")
	if err := framework.Load("../../../locales"); err != nil {
		t.Fatal(err)
	}

	db := testDB(t)
	service := NewService(NewRepository(db), "handler-secret")
	full := false
	service.SetAdmissionChecker(func() bool { return full })

	previousCurrentUser := framework.CurrentUser
	previousResolveCurrentUser := framework.ResolveCurrentUser
	resolveSession := func(r *http.Request) (string, bool, error) {
		user, err := service.CurrentUserByToken(cookieToken(r))
		if err != nil {
			return "", false, err
		}
		if user == nil {
			return "", false, nil
		}
		return user.ID, true, nil
	}
	framework.ResolveCurrentUser = resolveSession
	framework.CurrentUser = func(r *http.Request) (string, bool) {
		userID, ok, err := resolveSession(r)
		return userID, ok && err == nil
	}
	t.Cleanup(func() {
		framework.CurrentUser = previousCurrentUser
		framework.ResolveCurrentUser = previousResolveCurrentUser
	})

	mux := http.NewServeMux()
	framework.Group{Routes: routes(NewHandler(service))}.Mount(mux)
	serve := func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			request.Header.Set("Content-Type", "application/json")
		}
		if cookie != nil {
			request.AddCookie(cookie)
		}
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, request)
		return recorder
	}

	if err := NewRepository(db).CreateUserFromStore("admitted-id", "admitted@example.com"); err != nil {
		t.Fatalf("daftar user: %v", err)
	}
	requestOTP := serve(http.MethodPost, "/api/auth/otp/request", `{"email":"admitted@example.com"}`, nil)
	if requestOTP.Code != http.StatusOK {
		t.Fatalf("OTP request while capacity available status = %d, body = %s", requestOTP.Code, requestOTP.Body.String())
	}
	var requested struct {
		DevCode string `json:"dev_code"`
	}
	if err := json.Unmarshal(requestOTP.Body.Bytes(), &requested); err != nil {
		t.Fatal(err)
	}
	if requested.DevCode == "" {
		t.Fatal("OTP request while capacity available did not return the development code")
	}

	verifyOTP := serve(http.MethodPost, "/api/auth/otp/verify",
		`{"email":"admitted@example.com","code":"`+requested.DevCode+`"}`, nil)
	if verifyOTP.Code != http.StatusOK {
		t.Fatalf("OTP verification while capacity available status = %d, body = %s", verifyOTP.Code, verifyOTP.Body.String())
	}
	cookies := verifyOTP.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "gatra_session" || cookies[0].Value == "" {
		t.Fatalf("successful OTP login did not establish a session cookie: %v", cookies)
	}
	sessionCookie := cookies[0]

	full = true
	if !service.AdmissionFull() {
		t.Fatal("test setup did not enter the full-capacity state")
	}
	refusedOTP := serve(http.MethodPost, "/api/auth/otp/request", `{"email":"new@example.com"}`, nil)
	if refusedOTP.Code != http.StatusServiceUnavailable {
		t.Fatalf("OTP request while full status = %d, want 503; body = %s", refusedOTP.Code, refusedOTP.Body.String())
	}

	for attempt := 0; attempt < 2; attempt++ {
		me := serve(http.MethodGet, "/api/auth/me", "", sessionCookie)
		if me.Code != http.StatusOK {
			t.Fatalf("authenticated /api/auth/me while full (attempt %d) status = %d, body = %s", attempt+1, me.Code, me.Body.String())
		}
		var response struct {
			User struct {
				ID    string `json:"id"`
				Email string `json:"email"`
			} `json:"user"`
		}
		if err := json.Unmarshal(me.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		if response.User.ID == "" || response.User.Email != "admitted@example.com" {
			t.Fatalf("authenticated /api/auth/me returned unexpected user: %+v", response.User)
		}
		if changed := me.Result().Cookies(); len(changed) != 0 {
			t.Fatalf("authenticated request while full changed session cookies: %v", changed)
		}
	}
}

func TestOTPHandlersRejectInvalidEmailAndExpiredCode(t *testing.T) {
	stubOTPSender(t, false)
	db := testDB(t)
	if err := NewRepository(db).CreateUserFromStore("new-id", "new@example.com"); err != nil {
		t.Fatalf("daftar user: %v", err)
	}
	handler := NewHandler(NewService(NewRepository(db), "handler-secret"))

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
