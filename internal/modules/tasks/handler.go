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
	items, err := h.service.ListTasks(userID)
	if err != nil {
		log.Printf("list tasks: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.tasks_failed"))
		return
	}
	if items == nil {
		items = []Task{}
	}
	framework.JSON(w, http.StatusOK, map[string]any{"tasks": items})
}

func (h *Handler) listArchived(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	items, err := h.service.ListArchivedTasks(userID)
	if err != nil {
		log.Printf("list archived tasks: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.tasks_failed"))
		return
	}
	if items == nil {
		items = []Task{}
	}
	framework.JSON(w, http.StatusOK, map[string]any{"tasks": items})
}

func (h *Handler) archiveSettings(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	settings, err := h.service.GetArchiveSettings(userID)
	if err != nil {
		log.Printf("get task archive settings: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.tasks_failed"))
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
	var req ArchiveSettings
	if err := decodeBody(r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	settings, err := h.service.UpdateArchiveSettings(userID, req)
	if err != nil {
		if errors.Is(err, ErrInvalidArchiveAfterDays) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_archive_after_days"))
			return
		}
		log.Printf("update task archive settings: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.task_update_failed"))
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
	task, err := h.service.ArchiveTask(id, userID)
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
	task, err := h.service.RestoreTask(id, userID)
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
	task, err := h.service.CreateTaskWithDetailsInStatus(userID, req.Title, req.Details, status)
	if err != nil {
		if errors.Is(err, ErrEmptyTitle) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.empty_title"))
			return
		}
		if errors.Is(err, ErrInvalidStatus) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
			return
		}
		log.Printf("create task: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.task_create_failed"))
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
	task, err := h.service.UpdateTask(id, userID, req)
	if err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.task_not_found"))
			return
		}
		if errors.Is(err, ErrEmptyTitle) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.empty_title"))
			return
		}
		if errors.Is(err, ErrInvalidStatus) || errors.Is(err, ErrInvalidPosition) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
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
	if err := h.service.DeleteTask(id, userID); err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.task_not_found"))
			return
		}
		log.Printf("delete task: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.task_delete_failed"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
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
