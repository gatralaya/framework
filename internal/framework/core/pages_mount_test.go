package framework

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMountPagesOptionalIndexFallback(t *testing.T) {
	previousPageMount := pageMount
	previousResolveCurrentUser := ResolveCurrentUser
	t.Cleanup(func() {
		pageMount = previousPageMount
		ResolveCurrentUser = previousResolveCurrentUser
	})
	pageMount = nil

	app := &App{mux: http.NewServeMux(), cfg: Config{}}

	t.Run("guest redirects to login", func(t *testing.T) {
		ResolveCurrentUser = func(*http.Request) (string, bool, error) {
			return "", false, nil
		}
		app.MountPages(Config{})
		for _, path := range []string{"/", "/pricing"} {
			recorder := httptest.NewRecorder()
			app.mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
			if recorder.Code != http.StatusSeeOther {
				t.Errorf("GET %s status = %d, want %d", path, recorder.Code, http.StatusSeeOther)
			}
			if location := recorder.Header().Get("Location"); location != "/login" {
				t.Errorf("GET %s Location = %q, want /login", path, location)
			}
		}
	})

	t.Run("authenticated user redirects to app", func(t *testing.T) {
		ResolveCurrentUser = func(*http.Request) (string, bool, error) {
			return "user-1", true, nil
		}
		for _, path := range []string{"/", "/pricing"} {
			recorder := httptest.NewRecorder()
			app.mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
			if recorder.Code != http.StatusSeeOther {
				t.Errorf("GET %s status = %d, want %d", path, recorder.Code, http.StatusSeeOther)
			}
			if location := recorder.Header().Get("Location"); location != "/app" {
				t.Errorf("GET %s Location = %q, want /app", path, location)
			}
		}
	})

	t.Run("session validation error is not hidden", func(t *testing.T) {
		ResolveCurrentUser = func(*http.Request) (string, bool, error) {
			return "", false, errors.New("session store unavailable")
		}
		recorder := httptest.NewRecorder()
		app.mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
		if recorder.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
		}
	})

	t.Run("missing index seo routes are 404", func(t *testing.T) {
		for _, path := range []string{"/robots.txt", "/sitemap.xml"} {
			recorder := httptest.NewRecorder()
			app.mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
			if recorder.Code != http.StatusNotFound {
				t.Errorf("GET %s status = %d, want %d", path, recorder.Code, http.StatusNotFound)
			}
		}
	})
}

func TestMountPagesIndexAndFallbackDoNotCoexist(t *testing.T) {
	previousPageMount := pageMount
	t.Cleanup(func() { pageMount = previousPageMount })

	app := &App{mux: http.NewServeMux(), cfg: Config{}}
	pageMount = func(a *App, _ Config) {
		a.Mux().HandleFunc("GET /", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})
	}
	app.MountPages(Config{})

	recorder := httptest.NewRecorder()
	app.mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("enabled index status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
}
