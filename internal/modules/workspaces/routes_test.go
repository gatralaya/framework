package workspaces

import "testing"

func TestRoutes(t *testing.T) {
	want := map[string]bool{
		"GET /workspaces": true,

		"GET /api/workspaces":                                          true,
		"POST /api/workspaces":                                         true,
		"GET /api/workspaces/{id}":                                     true,
		"PATCH /api/workspaces/{id}":                                   true,
		"DELETE /api/workspaces/{id}":                                  true,
		"GET /api/workspaces/{id}/members":                             true,
		"POST /api/workspaces/{id}/members/{user_id}/remove":           true,
		"DELETE /api/workspaces/{id}/members/me":                       true,
		"POST /api/workspaces/{id}/invitations":                        true,
		"GET /api/workspaces/{id}/invitations":                         true,
		"POST /api/workspaces/{id}/invitations/{invitation_id}/resend": true,
		"DELETE /api/workspaces/{id}/invitations/{invitation_id}":      true,
		"POST /api/workspaces/{id}/transfer-ownership":                 true,
		"GET /api/workspace-invitations/{id}":                          true,
		"POST /api/workspace-invitations/{id}/accept":                  true,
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
