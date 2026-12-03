package tasks

import (
	"github.com/gatralaya/framework/internal/core/router"
)

// routes mendefinisikan semua rute HTTP modul tasks (semua privat).
func routes(h *Handler) []router.Route {
	return []router.Route{
		{Method: "GET", Path: "/tasks", Handler: h.list, Access: router.AccessPrivate},
		{Method: "POST", Path: "/tasks", Handler: h.create, Access: router.AccessPrivate},
		{Method: "PATCH", Path: "/tasks/{id}", Handler: h.update, Access: router.AccessPrivate},
		{Method: "DELETE", Path: "/tasks/{id}", Handler: h.delete, Access: router.AccessPrivate},
		{Method: "GET", Path: "/tasks/page", Handler: h.tasksPage, Access: router.AccessPrivate},
	}
}
