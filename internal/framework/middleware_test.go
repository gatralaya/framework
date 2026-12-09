package framework

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPrivateKeepsSessionCookieWhenLookupFails(t *testing.T) {
	previousCurrentUser := CurrentUser
	previousResolver := ResolveCurrentUser
	t.Cleanup(func() {
		CurrentUser = previousCurrentUser
		ResolveCurrentUser = previousResolver
	})
	CurrentUser = func(*http.Request) (string, bool) { return "", false }
	ResolveCurrentUser = func(*http.Request) (string, bool, error) {
		return "", false, errors.New("temporary database error")
	}

	handlerCalled := false
	handler := Private(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		handlerCalled = true
	}))
	request := httptest.NewRequest(http.MethodGet, "/private", nil)
	request.AddCookie(&http.Cookie{Name: "gatra_session", Value: "session-token"})
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
	if cookies := recorder.Result().Cookies(); len(cookies) != 0 {
		t.Fatalf("session cookies on lookup error = %v, want none", cookies)
	}
	if handlerCalled {
		t.Fatal("private handler called after session lookup error")
	}
}

func TestPrivateExpiresCookieForInvalidSession(t *testing.T) {
	previousCurrentUser := CurrentUser
	previousResolver := ResolveCurrentUser
	t.Cleanup(func() {
		CurrentUser = previousCurrentUser
		ResolveCurrentUser = previousResolver
	})
	CurrentUser = func(*http.Request) (string, bool) { return "", false }
	ResolveCurrentUser = func(*http.Request) (string, bool, error) {
		return "", false, nil
	}

	recorder := httptest.NewRecorder()
	Private(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).
		ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/private", nil))

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
	cookies := recorder.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "gatra_session" || cookies[0].MaxAge >= 0 {
		t.Fatalf("expired session cookie = %v", cookies)
	}
}

func TestPrivateAcceptsValidSession(t *testing.T) {
	previousCurrentUser := CurrentUser
	previousResolver := ResolveCurrentUser
	t.Cleanup(func() {
		CurrentUser = previousCurrentUser
		ResolveCurrentUser = previousResolver
	})
	CurrentUser = func(*http.Request) (string, bool) { return "user-1", true }
	ResolveCurrentUser = func(*http.Request) (string, bool, error) {
		return "user-1", true, nil
	}

	handlerCalled := false
	recorder := httptest.NewRecorder()
	Private(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		handlerCalled = true
	})).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/private", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if !handlerCalled {
		t.Fatal("private handler not called for valid session")
	}
	if cookies := recorder.Result().Cookies(); len(cookies) != 0 {
		t.Fatalf("session cookies for valid session = %v, want none", cookies)
	}
}
