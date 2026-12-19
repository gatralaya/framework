// Package insights — route API dan halaman Wawasan Workspace.
package insights

import "github.com/gatralaya/framework/internal/framework/core"

func routes(h *Handler) []framework.Route {
	return []framework.Route{
		{Method: "GET", Path: "/insights/sprints/burndown", Handler: h.page, Access: framework.AccessPublic},
		{Method: "GET", Path: "/insights/velocity", Handler: h.page, Access: framework.AccessPublic},
		{Method: "GET", Path: "/insights/sprint-completion", Handler: h.page, Access: framework.AccessPublic},
		{Method: "GET", Path: "/insights", Handler: h.page, Access: framework.AccessPublic},
		{Method: "GET", Path: "/api/insights", Handler: h.report, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/insights/sprints/{sprint_id}/chart", Handler: h.sprintChart, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/insights/sprints/{sprint_id}/burndown", Handler: h.sprintChart, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/insights/sprints/{sprint_id}", Handler: h.sprintChart, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/insights/sprint-burndown", Handler: h.sprintChart, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/insights/velocity", Handler: h.velocity, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/insights/sprint-completion", Handler: h.sprintCompletion, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/insights/flow", Handler: h.flow, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/insights/delivery-workload", Handler: h.deliveryWorkload, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/insights/aging-wip", Handler: h.agingWIP, Access: framework.AccessPrivate},
	}
}
