package auth

import "github.com/gatralaya/framework/internal/framework"

// routes mendefinisikan semua rute HTTP modul auth.
// Halaman memakai path nama modul; endpoint data berada di bawah /api.
func routes(h *Handler) []framework.Route {
	return []framework.Route{
		{Method: "GET", Path: "/auth", Handler: h.authPage, Access: framework.AccessPublic},
		{Method: "GET", Path: "/login", Handler: h.loginPage, Access: framework.AccessPublic},
		{Method: "POST", Path: "/api/auth/register", Handler: h.register, Access: framework.AccessPublic},
		{Method: "POST", Path: "/api/auth/login", Handler: h.login, Access: framework.AccessPublic},
		{Method: "POST", Path: "/api/auth/logout", Handler: h.logout, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/auth/me", Handler: h.me, Access: framework.AccessPrivate},
	}
}
