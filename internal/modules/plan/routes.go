// Package plan — rute HTTP halaman Plan.
package plan

import "github.com/gatralaya/framework/internal/framework/core"

func routes(h *Handler) []framework.Route {
	return []framework.Route{
		{Method: "GET", Path: "/plan", Handler: h.planPage, Access: framework.AccessPublic},
	}
}
