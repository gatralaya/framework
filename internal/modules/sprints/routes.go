// Package sprints — rute HTTP modul sprint.
package sprints

import "github.com/gatralaya/framework/internal/framework/core"

// routes mendefinisikan rute halaman dan API Sprint dalam namespace pengguna.
func routes(h *Handler) []framework.Route {
	return []framework.Route{
		{Method: "GET", Path: "/sprints", Handler: h.sprintsPage, Access: framework.AccessPublic},
		{Method: "GET", Path: "/api/sprints", Handler: h.overview, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/sprints", Handler: h.create, Access: framework.AccessPrivate},
		{Method: "PATCH", Path: "/api/sprints/{id}", Handler: h.update, Access: framework.AccessPrivate},
		{Method: "DELETE", Path: "/api/sprints/{id}", Handler: h.delete, Access: framework.AccessPrivate},
		{Method: "PATCH", Path: "/api/sprints/tasks/{task_id}", Handler: h.assignTask, Access: framework.AccessPrivate},
	}
}
