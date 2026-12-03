package auth

import (
	"github.com/gatralaya/framework/internal/core/router"
)

// routes mendefinisikan semua rute HTTP modul auth.
func routes(h *Handler) []router.Route {
	return []router.Route{
		{Method: "POST", Path: "/auth/register", Handler: h.register, Access: router.AccessPublic},
		{Method: "POST", Path: "/auth/login", Handler: h.login, Access: router.AccessPublic},
		{Method: "POST", Path: "/auth/logout", Handler: h.logout, Access: router.AccessPrivate},
		{Method: "GET", Path: "/auth/me", Handler: h.me, Access: router.AccessPrivate},
		{Method: "GET", Path: "/login", Handler: h.loginPage, Access: router.AccessPublic},
	}
}
