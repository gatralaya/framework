package docs

import "github.com/gatralaya/framework/internal/framework"

// routes mendefinisikan rute HTTP modul docs.
func routes(h *Handler) []framework.Route {
	return []framework.Route{
		{Method: "GET", Path: "/docs", Handler: h.docsIndex, Access: framework.AccessPublic},
		{Method: "GET", Path: "/docs/{slug}", Handler: h.docsPage, Access: framework.AccessPublic},
		// Endpoint data (dipakai client bila perlu).
		{Method: "GET", Path: "/api/docs/{slug}", Handler: h.docsAPI, Access: framework.AccessPublic},
	}
}
