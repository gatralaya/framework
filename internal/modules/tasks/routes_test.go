package tasks

import "testing"

func TestRoutes(t *testing.T) {
	want := map[string]bool{
		"GET /tasks":                    true,
		"GET /api/tasks":                true,
		"GET /api/tasks/archived":       true,
		"GET /api/tasks/settings":       true,
		"PATCH /api/tasks/settings":     true,
		"GET /api/tasks/groups":         true,
		"POST /api/tasks/groups":        true,
		"PATCH /api/tasks/groups/{id}":  true,
		"DELETE /api/tasks/groups/{id}": true,
		"POST /api/tasks":               true,
		"POST /api/tasks/{id}/archive":  true,
		"POST /api/tasks/{id}/restore":  true,
		"PATCH /api/tasks/{id}":         true,
		"DELETE /api/tasks/{id}":        true,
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
