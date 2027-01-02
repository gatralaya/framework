package auth

import "github.com/gatralaya/framework/internal/framework/core"

// routes mendefinisikan semua rute HTTP modul auth.
// Halaman memakai path nama modul; endpoint data berada di bawah /api.
func routes(h *Handler) []framework.Route {
	return []framework.Route{
		{Method: "GET", Path: "/auth", Handler: h.authPage, Access: framework.AccessPublic},
		{Method: "GET", Path: "/login", Handler: h.loginPage, Access: framework.AccessPublic},
		{Method: "POST", Path: "/api/auth/otp/request", Handler: h.requestOTP, Access: framework.AccessPublic},
		{Method: "POST", Path: "/api/auth/otp/verify", Handler: h.verifyOTP, Access: framework.AccessPublic},
		{Method: "POST", Path: "/api/auth/provision/finalize", Handler: h.finalizeProvision, Access: framework.AccessPublic},
		{Method: "POST", Path: "/api/auth/setup", Handler: h.setup, Access: framework.AccessPublic},
		{Method: "POST", Path: "/api/auth/logout", Handler: h.logout, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/auth/token/regenerate", Handler: h.regenerateToken, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/auth/me", Handler: h.me, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/auth/display-name", Handler: h.updateDisplayName, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/auth/settings", Handler: h.updateSettings, Access: framework.AccessPrivate},
	}
}
