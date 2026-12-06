package auth

import "testing"

func TestRoutes(t *testing.T) {
	handler := &Handler{}
	want := map[string]bool{
		"GET /auth":                  true,
		"GET /login":                 true,
		"POST /api/auth/otp/request": true,
		"POST /api/auth/otp/verify":  true,
		"POST /api/auth/logout":      true,
		"GET /api/auth/me":           true,
	}

	for _, r := range routes(handler) {
		key := r.Method + " " + r.Path
		if !want[key] {
			t.Errorf("rute tak terduga: %s", key)
			continue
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
