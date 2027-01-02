package app

import "github.com/gatralaya/framework/internal/framework/core"

// rootRoutes mendefinisikan rute dashboard di root.
func rootRoutes(h *Handler) []framework.Route {
	return []framework.Route{
		// Handler sendiri mengalihkan tamu ke /login agar tetap mempertahankan
		// perilaku halaman dashboard yang sudah ada.
		{Method: "GET", Path: "/app", Handler: h.App, Access: framework.AccessPublic},
	}
}

// userRoutes mendefinisikan rute dashboard dalam namespace pengguna.
func userRoutes(h *Handler) []framework.Route {
	return []framework.Route{
		{Method: "GET", Path: "/{username}/app", Handler: h.App, Access: framework.AccessPublic},
		{Method: "GET", Path: "/{username}/whatsapp", Handler: h.App, Access: framework.AccessPublic},
	}
}
