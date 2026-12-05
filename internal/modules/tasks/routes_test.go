package tasks

import "testing"

func TestRoutes(t *testing.T) {
	want := map[string]bool{
		"GET /tasks":             true,
		"GET /api/tasks":         true,
		"POST /api/tasks":        true,
		"PATCH /api/tasks/{id}":  true,
		"DELETE /api/tasks/{id}": true,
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
