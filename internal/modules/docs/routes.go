package docs

import "github.com/gatralaya/framework/internal/framework/core"

// routes mendefinisikan rute HTTP modul docs.
func routes(h *Handler) []framework.Route {
	return []framework.Route{
		{Method: "GET", Path: "/docs", Handler: h.docsIndex, Access: framework.AccessPublic},
		{Method: "GET", Path: "/docs/{lang}/{slug}", Handler: h.docsPage, Access: framework.AccessPublic},
		{Method: "GET", Path: "/docs/{slug}", Handler: h.docsLegacyPage, Access: framework.AccessPublic},
		// Endpoint data (dipakai client bila perlu).
		{Method: "GET", Path: "/api/docs/{lang}/search", Handler: h.docsSearchAPI, Access: framework.AccessPublic},
		{Method: "GET", Path: "/api/docs/{lang}/{slug}", Handler: h.docsAPI, Access: framework.AccessPublic},
		{Method: "GET", Path: "/api/docs/{slug}", Handler: h.docsLegacyAPI, Access: framework.AccessPublic},
	}
}
