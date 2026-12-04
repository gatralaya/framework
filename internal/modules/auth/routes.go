package auth

import "github.com/gatralaya/framework/internal/app"

// routes mendefinisikan semua rute HTTP modul auth.
func routes(h *Handler) []app.Route {
	return []app.Route{
		{Method: "POST", Path: "/auth/register", Handler: h.register, Access: app.AccessPublic},
		{Method: "POST", Path: "/auth/login", Handler: h.login, Access: app.AccessPublic},
		{Method: "POST", Path: "/auth/logout", Handler: h.logout, Access: app.AccessPrivate},
		{Method: "GET", Path: "/auth/me", Handler: h.me, Access: app.AccessPrivate},
		{Method: "GET", Path: "/login", Handler: h.loginPage, Access: app.AccessPublic},
	}
}
