// Package tasks — handler HTTP untuk CRUD tugas.
package tasks

import (
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/gatralaya/framework/internal/framework"
)

// Handler menangani permintaan tasks.
type Handler struct {
	service *Service
	page    *template.Template
}

// NewHandler membuat handler tasks.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service, page: parsePage()}
}

// tasksPage menampilkan wrapper halaman tugas (view/pages/index.gohtml); UI diisi React lewat tasks.js.
func (h *Handler) tasksPage(w http.ResponseWriter, r *http.Request) {
	if _, ok := framework.CurrentUser(r); !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	lang := framework.Resolve(r)
	data, _ := json.Marshal(map[string]any{
		"path":  r.URL.RequestURI(),
		"lang":  lang,
		"menu":  framework.Menu(),
		"brand": framework.Brand(),
	})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	page := struct {
		InitialData template.JS
		framework.PageData
	}{
		InitialData: template.JS(data),
		PageData:    framework.PageData{Lang: lang},
	}
	if err := h.page.ExecuteTemplate(w, "index.gohtml", page); err != nil {
		log.Printf("render tasks page: %v", err)
	}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	lang := framework.Resolve(r)
	workspaceID, ok := h.resolveWorkspace(w, r, userID, "")
	if !ok {
		return
	}
	items, err := h.service.ListTasksInWorkspace(userID, workspaceID)
	if err != nil {
		log.Printf("list tasks: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.tasks_failed"))
		return
	}
	if items == nil {
		items = []Task{}
	}
	groups, err := h.service.ListTaskGroupsInWorkspace(userID, workspaceID)
	if err != nil {
		log.Printf("list task groups: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.task_group_failed"))
		return
	}
	if groups == nil {
		groups = []TaskGroup{}
	}
	workspace, err := h.service.GetWorkspace(userID, workspaceID)
	if err != nil {
		h.writeTaskWorkspaceError(w, r, err, "err.tasks_failed")
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"tasks": items, "groups": groups, "workspace": workspace})
}

func (h *Handler) listArchived(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	lang := framework.Resolve(r)
	workspaceID, ok := h.resolveWorkspace(w, r, userID, "")
	if !ok {
		return
	}
	items, err := h.service.ListArchivedTasksInWorkspace(userID, workspaceID)
	if err != nil {
		log.Printf("list archived tasks: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.tasks_failed"))
		return
	}
	if items == nil {
		items = []Task{}
	}
	workspace, err := h.service.GetWorkspace(userID, workspaceID)
	if err != nil {
		h.writeTaskWorkspaceError(w, r, err, "err.tasks_failed")
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"tasks": items, "workspace": workspace})
}

func (h *Handler) archiveSettings(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	lang := framework.Resolve(r)
	workspaceID, ok := h.resolveWorkspace(w, r, userID, "")
	if !ok {
		return
	}
	settings, err := h.service.GetArchiveSettingsInWorkspace(userID, workspaceID)
	if err != nil {
		log.Printf("get task archive settings: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.tasks_failed"))
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"settings": settings})
}

func (h *Handler) updateArchiveSettings(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	lang := framework.Resolve(r)
	var req struct {
		ArchiveAfterDays int    `json:"archive_after_days"`
		WorkspaceID      string `json:"workspace_id"`
	}
	if err := decodeBody(r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.invalid_body"))
		return
	}
	workspaceID, ok := h.resolveWorkspace(w, r, userID, req.WorkspaceID)
	if !ok {
		return
	}
	settings, err := h.service.UpdateArchiveSettingsInWorkspace(
		userID,
		workspaceID,
		ArchiveSettings{ArchiveAfterDays: req.ArchiveAfterDays},
	)
	if err != nil {
		if errors.Is(err, ErrInvalidArchiveAfterDays) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.invalid_archive_after_days"))
			return
		}
		h.writeTaskWorkspaceError(w, r, err, "err.tasks_failed")
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"settings": settings})
}

func (h *Handler) archive(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	id := idFromPath(r)
	if id == "" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.task_id_required"))
		return
	}
	task, err := h.service.ArchiveTaskByID(userID, id)
	if err != nil {
		if errors.Is(err, ErrTaskNotDone) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.task_archive_done_only"))
			return
		}
		if errors.Is(err, ErrTaskNotFound) {
			framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.task_not_found"))
			return
		}
		log.Printf("archive task: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.task_archive_failed"))
		return
	}
	if task == nil {
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.task_not_found"))
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"task": task})
}

func (h *Handler) restore(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	id := idFromPath(r)
	if id == "" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.task_id_required"))
		return
	}
	task, err := h.service.RestoreTaskByID(userID, id)
	if err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.task_not_found"))
			return
		}
		log.Printf("restore task: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.task_restore_failed"))
		return
	}
	if task == nil {
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.task_not_found"))
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"task": task})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	var req CreateRequest
	if err := decodeBody(r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	status := TaskStatusTodo
	if req.Status != nil {
		status = *req.Status
	}
	lang := framework.Resolve(r)
	workspaceID, ok := h.resolveWorkspace(w, r, userID, req.WorkspaceID)
	if !ok {
		return
	}
	task, err := h.service.CreateTaskInWorkspace(userID, workspaceID, req.Title, req.Details, status, req.AssigneeID)
	if err != nil {
		if errors.Is(err, ErrEmptyTitle) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.empty_title"))
			return
		}
		if errors.Is(err, ErrInvalidStatus) || errors.Is(err, ErrAssigneeNotMember) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.invalid_body"))
			return
		}
		if errors.Is(err, ErrWorkspaceNotFound) {
			framework.ErrorJSON(w, http.StatusNotFound, framework.T(lang, "err.workspace_not_found"))
			return
		}
		log.Printf("create task: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.task_create_failed"))
		return
	}
	framework.JSON(w, http.StatusCreated, map[string]any{"task": task})
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	id := idFromPath(r)
	if id == "" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.task_id_required"))
		return
	}
	var req UpdateRequest
	if err := decodeBody(r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	task, err := h.service.UpdateTaskByID(userID, id, req)
	if err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.task_not_found"))
			return
		}
		if errors.Is(err, ErrEmptyTitle) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.empty_title"))
			return
		}
		if errors.Is(err, ErrInvalidStatus) || errors.Is(err, ErrInvalidPosition) || errors.Is(err, ErrAssigneeNotMember) || errors.Is(err, ErrWorkspaceMismatch) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
			return
		}
		if errors.Is(err, ErrForbidden) {
			framework.ErrorJSON(w, http.StatusForbidden, framework.T(framework.Resolve(r), "err.forbidden"))
			return
		}
		log.Printf("update task: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.task_update_failed"))
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"task": task})
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	id := idFromPath(r)
	if id == "" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.task_id_required"))
		return
	}
	if err := h.service.DeleteTaskByID(userID, id); err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.task_not_found"))
			return
		}
		if errors.Is(err, ErrForbidden) {
			framework.ErrorJSON(w, http.StatusForbidden, framework.T(framework.Resolve(r), "err.forbidden"))
			return
		}
		log.Printf("delete task: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.task_delete_failed"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listGroups(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	lang := framework.Resolve(r)
	workspaceID, ok := h.resolveWorkspace(w, r, userID, "")
	if !ok {
		return
	}
	groups, err := h.service.ListTaskGroupsInWorkspace(userID, workspaceID)
	if err != nil {
		log.Printf("list task groups: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.task_group_failed"))
		return
	}
	if groups == nil {
		groups = []TaskGroup{}
	}
	framework.JSON(w, http.StatusOK, map[string]any{"groups": groups})
}

func (h *Handler) createGroup(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	var req CreateTaskGroupRequest
	if err := decodeBody(r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	workspaceID, ok := h.resolveWorkspace(w, r, userID, req.WorkspaceID)
	if !ok {
		return
	}
	group, err := h.service.CreateTaskGroupInWorkspace(userID, workspaceID, req.Name)
	if err != nil {
		h.writeTaskGroupError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusCreated, map[string]any{"group": group})
}

func (h *Handler) updateGroup(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	id := idFromPath(r)
	if id == "" || id == "groups" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.task_group_id_required"))
		return
	}
	var req UpdateTaskGroupRequest
	if err := decodeBody(r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	workspaceID, ok := h.resolveWorkspace(w, r, userID, "")
	if !ok {
		return
	}
	group, err := h.service.UpdateTaskGroupInWorkspace(userID, workspaceID, id, req)
	if err != nil {
		h.writeTaskGroupError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"group": group})
}

func (h *Handler) deleteGroup(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	id := idFromPath(r)
	if id == "" || id == "groups" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.task_group_id_required"))
		return
	}
	workspaceID, ok := h.resolveWorkspace(w, r, userID, "")
	if !ok {
		return
	}
	if err := h.service.DeleteTaskGroupInWorkspace(userID, workspaceID, id); err != nil {
		h.writeTaskGroupError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) writeTaskGroupError(w http.ResponseWriter, r *http.Request, err error) {
	lang := framework.Resolve(r)
	switch {
	case errors.Is(err, ErrTaskGroupNotFound):
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(lang, "err.task_group_not_found"))
	case errors.Is(err, ErrEmptyTaskGroupName):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.task_group_empty_name"))
	case errors.Is(err, ErrTaskGroupNameTooLong):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.task_group_name_too_long"))
	case errors.Is(err, ErrTaskGroupLimit):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.task_group_limit"))
	case errors.Is(err, ErrDuplicateTaskGroupName):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.task_group_duplicate"))
	case errors.Is(err, ErrInvalidTaskGroupPosition):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.task_group_invalid_position"))
	case errors.Is(err, ErrTaskGroupDefault):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.task_group_default"))
	case errors.Is(err, ErrTaskGroupNotEmpty):
		framework.ErrorJSON(w, http.StatusConflict, framework.T(lang, "err.task_group_not_empty"))
	case errors.Is(err, ErrForbidden):
		framework.ErrorJSON(w, http.StatusForbidden, framework.T(lang, "err.forbidden"))
	case errors.Is(err, ErrWorkspaceNotFound):
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(lang, "err.workspace_not_found"))
	default:
		log.Printf("task group operation: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.task_group_failed"))
	}
}

// resolveWorkspace menentukan workspace aktif dari body atau query, dengan fallback personal.
func (h *Handler) resolveWorkspace(
	w http.ResponseWriter, r *http.Request, userID, bodyWorkspaceID string,
) (string, bool) {
	workspaceID := strings.TrimSpace(bodyWorkspaceID)
	if workspaceID == "" {
		workspaceID = strings.TrimSpace(r.URL.Query().Get("workspace_id"))
	}
	if workspaceID != "" {
		return workspaceID, true
	}
	workspace, err := h.service.PersonalWorkspace(userID)
	if err != nil {
		log.Printf("resolve personal workspace: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.workspace_failed"))
		return "", false
	}
	return workspace.ID, true
}

// writeTaskWorkspaceError memetakan error workspace pada endpoint task.
func (h *Handler) writeTaskWorkspaceError(
	w http.ResponseWriter, r *http.Request, err error, fallbackKey string,
) {
	lang := framework.Resolve(r)
	switch {
	case errors.Is(err, ErrWorkspaceNotFound):
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(lang, "err.workspace_not_found"))
	case errors.Is(err, ErrForbidden):
		framework.ErrorJSON(w, http.StatusForbidden, framework.T(lang, "err.forbidden"))
	default:
		log.Printf("task workspace operation: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, fallbackKey))
	}
}

func decodeBody(r *http.Request, v any) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, v)
}

func idFromPath(r *http.Request) string {
	// Go 1.22+ ServeMux path values.
	if p := r.PathValue("id"); p != "" {
		return p
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	for i, part := range parts {
		// Mendukung /tasks/{id} maupun /api/tasks/{id}.
		if part == "tasks" && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	return ""
}
