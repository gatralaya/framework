package tasks

import "github.com/gatralaya/framework/internal/framework/core"

// routes mendefinisikan semua rute HTTP modul tasks.
// Semua rute dipasang dengan awalan /{username} dari Group.Prefix,
// sehingga URL berbentuk /{username}/tasks dan /{username}/api/tasks/....
func routes(h *Handler) []framework.Route {
	return []framework.Route{
		// Halaman bertugas redirect ke /login bila tanpa sesi,
		// sehingga level router sengaja AccessPublic.
		{Method: "GET", Path: "/tasks", Handler: h.tasksPage, Access: framework.AccessPublic},
		{Method: "GET", Path: "/api/tasks", Handler: h.list, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/tasks/archived", Handler: h.listArchived, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/tasks/settings", Handler: h.archiveSettings, Access: framework.AccessPrivate},
		{Method: "PATCH", Path: "/api/tasks/settings", Handler: h.updateArchiveSettings, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/tasks/attachments/{workspace_id}/{attachment_id}/{filename}", Handler: h.uploadAttachment, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/tasks/attachments/{workspace_id}/{attachment_id}/{filename}", Handler: h.downloadAttachment, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/tasks/groups", Handler: h.listGroups, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/tasks/groups", Handler: h.createGroup, Access: framework.AccessPrivate},
		{Method: "PATCH", Path: "/api/tasks/groups/{id}", Handler: h.updateGroup, Access: framework.AccessPrivate},
		{Method: "DELETE", Path: "/api/tasks/groups/{id}", Handler: h.deleteGroup, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/tasks", Handler: h.create, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/tasks/{task_id}/comments", Handler: h.listTaskComments, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/tasks/{task_id}/comments", Handler: h.createTaskComment, Access: framework.AccessPrivate},
		{Method: "PATCH", Path: "/api/tasks/{task_id}/comments/{comment_id}", Handler: h.updateTaskComment, Access: framework.AccessPrivate},
		{Method: "DELETE", Path: "/api/tasks/{task_id}/comments/{comment_id}", Handler: h.deleteTaskComment, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/tasks/{id}/archive", Handler: h.archive, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/tasks/{id}/restore", Handler: h.restore, Access: framework.AccessPrivate},
		{Method: "PATCH", Path: "/api/tasks/{id}", Handler: h.update, Access: framework.AccessPrivate},
		{Method: "DELETE", Path: "/api/tasks/{id}", Handler: h.delete, Access: framework.AccessPrivate},
	}
}
