// Package insights — route API dan halaman Ringkasan Workspace.
package insights

import "github.com/gatralaya/framework/internal/framework/core"

func routes(h *Handler) []framework.Route {
	return []framework.Route{
		{Method: "GET", Path: "/insights", Handler: h.page, Access: framework.AccessPublic},
		{Method: "GET", Path: "/api/insights", Handler: h.report, Access: framework.AccessPrivate},
	}
}
