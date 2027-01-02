package auth

import (
	"testing"

	"github.com/gatralaya/framework/internal/framework/core"
)

func TestRoutes(t *testing.T) {
	handler := &Handler{}
	want := map[string]framework.AccessLevel{
		"GET /auth":                         framework.AccessPublic,
		"GET /login":                        framework.AccessPublic,
		"POST /api/auth/otp/request":        framework.AccessPublic,
		"POST /api/auth/otp/verify":         framework.AccessPublic,
		"POST /api/auth/provision/finalize": framework.AccessPublic,
		"POST /api/auth/setup":              framework.AccessPublic,
		"POST /api/auth/logout":             framework.AccessPrivate,
		"GET /api/auth/me":                  framework.AccessPrivate,
		"POST /api/auth/display-name":       framework.AccessPrivate,
		"POST /api/auth/settings":           framework.AccessPrivate,
		"POST /api/auth/token/regenerate":  framework.AccessPrivate,
	}

	for _, r := range routes(handler) {
		key := r.Method + " " + r.Path
		access, ok := want[key]
		if !ok {
			t.Errorf("rute tak terduga: %s", key)
			continue
		}
		if r.Access != access {
			t.Errorf("%s access = %v, want %v", key, r.Access, access)
		}
		if key == "GET /login" && r.Handler == nil {
			t.Error("GET /login tidak memiliki handler")
		}
		delete(want, key)
	}
	for key := range want {
		t.Errorf("rute hilang: %s", key)
	}
}
