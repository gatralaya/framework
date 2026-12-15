// Package tasks — handler HTTP untuk CRUD tugas.
package tasks

import (
	"database/sql"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/workspaces"
)

// Handler menangani permintaan tasks.
type Handler struct {
	service     *Service
	page        *template.Template
	baseURL     string
	tenants     *framework.TenantDatabaseResolver
	controlDB   *sql.DB
	lookupUser  func(email string) (string, bool)
	lookupEmail func(userID string) (string, bool)
	attachments attachmentStore
}

// WithControlDB configures the canonical users collection for task enrichment.
func (h *Handler) WithControlDB(db *sql.DB) *Handler {
	h.controlDB = db
	return h
}

// NewHandler membuat handler tasks.
func NewHandler(service *Service, tenants ...*framework.TenantDatabaseResolver) *Handler {
	var resolver *framework.TenantDatabaseResolver
	if len(tenants) > 0 {
		resolver = tenants[0]
	}
	return &Handler{service: service, page: parsePage(), tenants: resolver}
}

// WithBaseURL configures absolute URLs used by rendered page metadata.
func (h *Handler) WithBaseURL(baseURL string) *Handler {
	h.baseURL = baseURL
	return h
}

// WithAttachmentRoot configures the owner/workspace attachment storage root.
func (h *Handler) WithAttachmentRoot(root string) *Handler {
	h.attachments.root = root
	return h
}

// resolveUserID mengembalikan ID pengguna dari path {username} atau sesi.
// Jika path mengandung {username}, email dikonversi ke ID pengguna via lookupUser.
// Jika tidak ada path username, fallback ke sesi (framework.CurrentUser).
func (h *Handler) resolveUserID(r *http.Request) (string, bool) {
	sessionUserID, ok := framework.CurrentUser(r)
	if !ok {
		return "", false
	}
	username := r.PathValue("username")
	if username == "" {
		return sessionUserID, true
	}
	email := strings.TrimPrefix(username, "@")
	if h.lookupUser != nil {
		if id, found := h.lookupUser(email); found && id == sessionUserID {
			return sessionUserID, true
		}
	}
	return "", false
}

func (h *Handler) serviceForUser(userID string) (*Service, error) {
	if h.tenants == nil {
		return h.service, nil
	}
	db, err := h.tenants.Open(userID)
	if err != nil {
		return nil, err
	}
	repo := NewRepository(db.DB)
	if h.controlDB != nil {
		repo.WithUserDB(h.controlDB)
	}
	if err := repo.EnsureCollections(); err != nil {
		db.Release()
		return nil, err
	}
	service := NewService(repo)
	service.release = db.Release
	return service, nil
}

func (h *Handler) serviceForWorkspace(r *http.Request, userID, workspaceID string) (*Service, error) {
	if err := framework.ChargeWorkspaceRequest(r.Context(), userID, workspaceID); err != nil {
		return nil, err
	}
	if h.tenants == nil {
		return h.service, nil
	}
	ownerID, err := workspaces.OwnerIDFromWorkspaceID(workspaceID)
	if err != nil {
		return nil, ErrWorkspaceNotFound
	}
	if h.lookupEmail == nil {
		return nil, errors.New("control database user lookup is unavailable")
	}
	if _, ok := h.lookupEmail(ownerID); !ok {
		return nil, ErrWorkspaceNotFound
	}
	return h.serviceForUser(ownerID)
}

// tasksPage menampilkan wrapper halaman tugas (view/pages/index.gohtml); UI diisi React lewat tasks.js.
func (h *Handler) tasksPage(w http.ResponseWriter, r *http.Request) {
	_, ok := h.resolveUserID(r)
	if !ok {
		framework.ExpireSessionCookie(w)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	lang := framework.Resolve(r)
	menu := framework.Menu()
	data, _ := json.Marshal(map[string]any{
		"path":  r.URL.RequestURI(),
		"lang":  lang,
		"menu":  menu,
		"brand": framework.Brand(),
	})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	page := struct {
		InitialData template.JS
		OGImage     string
		framework.PageData
	}{
		InitialData: template.JS(data),
		OGImage:     framework.OGImageURL(h.baseURL),
		PageData:    framework.PageData{Lang: lang},
	}
	if err := h.page.ExecuteTemplate(w, "index.gohtml", page); err != nil {
		log.Printf("render tasks page: %v", err)
	}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID, ok := h.resolveWorkspace(w, r, userID, "")
	if !ok {
		return
	}
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeTaskWorkspaceError(w, r, err, "err.tasks_failed")
		return
	}
	defer service.Release()
	items, workspace, err := service.ListTasksInWorkspace(userID, workspaceID)
	if err != nil {
		log.Printf("list tasks: %v", err)
		h.writeTaskWorkspaceError(w, r, err, "err.tasks_failed")
		return
	}
	if items == nil {
		items = []Task{}
	}
	groups, err := service.ListTaskGroupsInWorkspace(userID, workspaceID)
	if err != nil {
		log.Printf("list task groups: %v", err)
		h.writeTaskWorkspaceError(w, r, err, "err.task_group_failed")
		return
	}
	if groups == nil {
		groups = []TaskGroup{}
	}
	framework.JSON(w, http.StatusOK, map[string]any{"tasks": items, "groups": groups, "workspace": workspace})
}

func (h *Handler) listArchived(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID, ok := h.resolveWorkspace(w, r, userID, "")
	if !ok {
		return
	}
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		log.Printf("list archived: serviceForUser user=%s workspace=%s: %v", userID, workspaceID, err)
		h.writeTaskWorkspaceError(w, r, err, "err.tasks_failed")
		return
	}
	defer service.Release()
	items, workspace, err := service.ListArchivedTasksInWorkspace(userID, workspaceID)
	if err != nil {
		log.Printf("list archived: ListArchivedTasksInWorkspace user=%s workspace=%s: %v", userID, workspaceID, err)
		h.writeTaskWorkspaceError(w, r, err, "err.tasks_failed")
		return
	}
	if items == nil {
		items = []Task{}
	}
	framework.JSON(w, http.StatusOK, map[string]any{"tasks": items, "workspace": workspace})
}

func (h *Handler) archiveSettings(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID, ok := h.resolveWorkspace(w, r, userID, "")
	if !ok {
		return
	}
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeTaskWorkspaceError(w, r, err, "err.tasks_failed")
		return
	}
	defer service.Release()
	settings, err := service.GetArchiveSettingsInWorkspace(userID, workspaceID)
	if err != nil {
		log.Printf("get task archive settings: %v", err)
		h.writeTaskWorkspaceError(w, r, err, "err.tasks_failed")
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"settings": settings})
}

func (h *Handler) updateArchiveSettings(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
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
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeTaskWorkspaceError(w, r, err, "err.tasks_failed")
		return
	}
	defer service.Release()
	settings, err := service.UpdateArchiveSettingsInWorkspace(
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
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	id := idFromPath(r)
	if id == "" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.task_id_required"))
		return
	}
	workspaceID, ok := h.resolveWorkspace(w, r, userID, "")
	if !ok {
		return
	}
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeTaskWorkspaceError(w, r, err, "err.tasks_failed")
		return
	}
	defer service.Release()
	task, err := service.ArchiveTaskByID(userID, id)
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
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	id := idFromPath(r)
	if id == "" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.task_id_required"))
		return
	}
	workspaceID, ok := h.resolveWorkspace(w, r, userID, "")
	if !ok {
		return
	}
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeTaskWorkspaceError(w, r, err, "err.tasks_failed")
		return
	}
	defer service.Release()
	task, err := service.RestoreTaskByID(userID, id)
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
	userID, ok := h.resolveUserID(r)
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
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeTaskWorkspaceError(w, r, err, "err.tasks_failed")
		return
	}
	defer service.Release()
	task, err := service.CreateTaskInWorkspaceWithSchedule(
		userID, workspaceID, req.Title, req.Details, status, req.AssigneeID,
		req.StartedAt, req.DueDate, req.ParentTaskID,
	)
	if err != nil {
		if errors.Is(err, ErrInvalidParentTask) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.tasks_invalid_parent"))
			return
		}
		if errors.Is(err, ErrTaskRequiresSprint) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.task_status_requires_sprint"))
			return
		}
		if errors.Is(err, ErrEmptyTitle) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.empty_title"))
			return
		}
		if errors.Is(err, ErrInvalidStatus) || errors.Is(err, ErrAssigneeNotMember) ||
			errors.Is(err, ErrInvalidTaskDateTime) {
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
	userID, ok := h.resolveUserID(r)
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
	bodyWorkspaceID := ""
	if req.WorkspaceID != nil {
		bodyWorkspaceID = *req.WorkspaceID
	}
	workspaceID, ok := h.resolveWorkspace(w, r, userID, bodyWorkspaceID)
	if !ok {
		return
	}
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeTaskWorkspaceError(w, r, err, "err.tasks_failed")
		return
	}
	defer service.Release()
	task, err := service.UpdateTaskByID(userID, id, req)
	if err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.task_not_found"))
			return
		}
		if errors.Is(err, ErrTaskRequiresSprint) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.task_status_requires_sprint"))
			return
		}
		if errors.Is(err, ErrEmptyTitle) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.empty_title"))
			return
		}
		if errors.Is(err, ErrInvalidStatus) || errors.Is(err, ErrInvalidPosition) ||
			errors.Is(err, ErrAssigneeNotMember) || errors.Is(err, ErrWorkspaceMismatch) ||
			errors.Is(err, ErrInvalidTaskDateTime) || errors.Is(err, ErrInvalidDependency) {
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
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	id := idFromPath(r)
	if id == "" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.task_id_required"))
		return
	}
	workspaceID, ok := h.resolveWorkspace(w, r, userID, "")
	if !ok {
		return
	}
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeTaskWorkspaceError(w, r, err, "err.tasks_failed")
		return
	}
	defer service.Release()
	if err := service.DeleteTaskByID(userID, id); err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.task_not_found"))
			return
		}
		if errors.Is(err, ErrForbidden) {
			framework.ErrorJSON(w, http.StatusForbidden, framework.T(framework.Resolve(r), "err.forbidden"))
			return
		}
		if errors.Is(err, ErrParentHasSubtasks) {
			framework.ErrorJSON(w, http.StatusConflict, framework.T(framework.Resolve(r), "err.tasks_parent_has_subtasks"))
			return
		}
		log.Printf("delete task: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.task_delete_failed"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listGroups(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID, ok := h.resolveWorkspace(w, r, userID, "")
	if !ok {
		return
	}
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeTaskWorkspaceError(w, r, err, "err.task_group_failed")
		return
	}
	defer service.Release()
	groups, err := service.ListTaskGroupsInWorkspace(userID, workspaceID)
	if err != nil {
		log.Printf("list task groups: %v", err)
		h.writeTaskWorkspaceError(w, r, err, "err.task_group_failed")
		return
	}
	if groups == nil {
		groups = []TaskGroup{}
	}
	framework.JSON(w, http.StatusOK, map[string]any{"groups": groups})
}

func (h *Handler) createGroup(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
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
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeTaskGroupError(w, r, err)
		return
	}
	defer service.Release()
	group, err := service.CreateTaskGroupInWorkspace(userID, workspaceID, req.Name)
	if err != nil {
		h.writeTaskGroupError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusCreated, map[string]any{"group": group})
}

func (h *Handler) updateGroup(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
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
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeTaskGroupError(w, r, err)
		return
	}
	defer service.Release()
	group, err := service.UpdateTaskGroupInWorkspace(userID, workspaceID, id, req)
	if err != nil {
		h.writeTaskGroupError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"group": group})
}

func (h *Handler) deleteGroup(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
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
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeTaskGroupError(w, r, err)
		return
	}
	defer service.Release()
	if err := service.DeleteTaskGroupInWorkspace(userID, workspaceID, id); err != nil {
		h.writeTaskGroupError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listTaskComments(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID, ok := h.resolveWorkspace(w, r, userID, "")
	if !ok {
		return
	}
	limit := 0
	if rawLimit := strings.TrimSpace(r.URL.Query().Get("limit")); rawLimit != "" {
		var err error
		limit, err = strconv.Atoi(rawLimit)
		if err != nil {
			h.writeTaskCommentError(w, r, ErrInvalidTaskCommentLimit)
			return
		}
	}
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeTaskCommentError(w, r, err)
		return
	}
	defer service.Release()
	result, err := service.ListTaskComments(
		userID, workspaceID, r.PathValue("task_id"), r.URL.Query().Get("cursor"), limit,
	)
	if err != nil {
		h.writeTaskCommentError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusOK, result)
}

func (h *Handler) createTaskComment(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	var req CreateTaskCommentRequest
	if err := decodeTaskCommentBody(w, r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	if strings.TrimSpace(req.WorkspaceID) == "" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.workspace_required"))
		return
	}
	service, err := h.serviceForWorkspace(r, userID, strings.TrimSpace(req.WorkspaceID))
	if err != nil {
		h.writeTaskCommentError(w, r, err)
		return
	}
	defer service.Release()
	comment, err := service.CreateTaskComment(userID, r.PathValue("task_id"), req)
	if err != nil {
		h.writeTaskCommentError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusCreated, map[string]any{"comment": comment})
}

func (h *Handler) updateTaskComment(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	var req UpdateTaskCommentRequest
	if err := decodeTaskCommentBody(w, r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	workspaceID := strings.TrimSpace(req.WorkspaceID)
	if workspaceID == "" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.workspace_required"))
		return
	}
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeTaskCommentError(w, r, err)
		return
	}
	defer service.Release()
	comment, err := service.UpdateTaskComment(
		userID, workspaceID, r.PathValue("task_id"), r.PathValue("comment_id"), req,
	)
	if err != nil {
		h.writeTaskCommentError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"comment": comment})
}

func (h *Handler) deleteTaskComment(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID := strings.TrimSpace(r.URL.Query().Get("workspace_id"))
	if workspaceID == "" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.workspace_required"))
		return
	}
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeTaskCommentError(w, r, err)
		return
	}
	defer service.Release()
	if err := service.DeleteTaskComment(
		userID, workspaceID, r.PathValue("task_id"), r.PathValue("comment_id"),
	); err != nil {
		h.writeTaskCommentError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) writeTaskCommentError(w http.ResponseWriter, r *http.Request, err error) {
	lang := framework.Resolve(r)
	if framework.IsChargeError(err) {
		framework.WriteChargeError(w, r, err)
		return
	}
	switch {
	case errors.Is(err, ErrTaskNotFound), errors.Is(err, ErrTaskCommentNotFound),
		errors.Is(err, ErrWorkspaceNotFound), errors.Is(err, ErrWorkspaceMismatch):
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(lang, "err.task_comment_not_found"))
	case errors.Is(err, ErrForbidden):
		framework.ErrorJSON(w, http.StatusForbidden, framework.T(lang, "err.forbidden"))
	case errors.Is(err, ErrEmptyTaskComment):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.task_comment_empty"))
	case errors.Is(err, ErrTaskCommentTooLong):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.task_comment_too_long"))
	case errors.Is(err, ErrTaskCommentInvalidParent), errors.Is(err, ErrTaskCommentInvalidReply):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.task_comment_invalid_thread"))
	case errors.Is(err, ErrInvalidTaskCommentLimit), errors.Is(err, ErrInvalidTaskCommentCursor):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.task_comment_invalid_pagination"))
	case errors.Is(err, ErrTaskCommentsArchived):
		framework.ErrorJSON(w, http.StatusConflict, framework.T(lang, "err.task_comment_archived"))
	case errors.Is(err, ErrTaskCommentHasReplies):
		framework.ErrorJSON(w, http.StatusConflict, framework.T(lang, "err.task_comment_has_replies"))
	default:
		log.Printf("task comment operation: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.task_comment_failed"))
	}
}

func decodeTaskCommentBody(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	return decodeBody(r, v)
}

func (h *Handler) writeTaskGroupError(w http.ResponseWriter, r *http.Request, err error) {
	lang := framework.Resolve(r)
	if framework.IsChargeError(err) {
		framework.WriteChargeError(w, r, err)
		return
	}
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
	framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.workspace_required"))
	return "", false
}

// writeTaskWorkspaceError memetakan error workspace pada endpoint task.
func (h *Handler) writeTaskWorkspaceError(
	w http.ResponseWriter, r *http.Request, err error, fallbackKey string,
) {
	lang := framework.Resolve(r)
	if framework.IsChargeError(err) {
		framework.WriteChargeError(w, r, err)
		return
	}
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
