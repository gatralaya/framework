// Package plan — rute HTTP halaman Plan.
package sprints

import "github.com/gatralaya/framework/internal/framework/core"

func planRoutes(h *PlanHandler) []framework.Route {
	return []framework.Route{
		{Method: "GET", Path: "/sprints/plan", Handler: h.planPage, Access: framework.AccessPublic},
		{Method: "GET", Path: "/plan", Handler: h.planRedirect, Access: framework.AccessPublic},
	}
}
