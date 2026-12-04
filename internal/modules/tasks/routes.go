package tasks

import "github.com/gatralaya/framework/internal/app"

// routes mendefinisikan semua rute HTTP modul tasks (semua privat).
func routes(h *Handler) []app.Route {
	return []app.Route{
		{Method: "GET", Path: "/tasks", Handler: h.list, Access: app.AccessPrivate},
		{Method: "POST", Path: "/tasks", Handler: h.create, Access: app.AccessPrivate},
		{Method: "PATCH", Path: "/tasks/{id}", Handler: h.update, Access: app.AccessPrivate},
		{Method: "DELETE", Path: "/tasks/{id}", Handler: h.delete, Access: app.AccessPrivate},
		{Method: "GET", Path: "/tasks/page", Handler: h.tasksPage, Access: app.AccessPrivate},
	}
}
