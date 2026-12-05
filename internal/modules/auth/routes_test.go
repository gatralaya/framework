package auth

import "testing"

func TestRoutes(t *testing.T) {
	want := map[string]bool{
		"GET /auth":               true,
		"GET /login":              true,
		"POST /api/auth/register": true,
		"POST /api/auth/login":    true,
		"POST /api/auth/logout":   true,
		"GET /api/auth/me":        true,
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
