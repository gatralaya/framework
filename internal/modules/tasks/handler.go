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

	"github.com/gatralaya/framework/internal/i18n"
	"github.com/gatralaya/framework/internal/middleware"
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

// tasksPage menampilkan wrapper halaman tugas (page/index.gohtml); UI diisi React lewat tasks.js.
func (h *Handler) tasksPage(w http.ResponseWriter, r *http.Request) {
	if _, ok := middleware.CurrentUser(r); !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	lang := i18n.Resolve(r)
	data, _ := json.Marshal(map[string]any{"path": "/tasks/page", "lang": lang})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	page := struct {
		InitialData template.JS
		i18n.PageData
	}{
		InitialData: template.JS(data),
		PageData:    i18n.PageData{Lang: lang},
	}
	if err := h.page.ExecuteTemplate(w, "index.gohtml", page); err != nil {
		log.Printf("render tasks page: %v", err)
	}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.CurrentUser(r)
	if !ok {
		middleware.ErrorJSON(w, http.StatusUnauthorized, i18n.T(i18n.Resolve(r), "err.unauthorized"))
		return
	}
	items, err := h.service.ListTasks(userID)
	if err != nil {
		log.Printf("list tasks: %v", err)
		middleware.ErrorJSON(w, http.StatusInternalServerError, i18n.T(i18n.Resolve(r), "err.tasks_failed"))
		return
	}
	if items == nil {
		items = []Task{}
	}
	middleware.JSON(w, http.StatusOK, map[string]any{"tasks": items})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.CurrentUser(r)
	if !ok {
		middleware.ErrorJSON(w, http.StatusUnauthorized, i18n.T(i18n.Resolve(r), "err.unauthorized"))
		return
	}
	var req CreateRequest
	if err := decodeBody(r, &req); err != nil {
		middleware.ErrorJSON(w, http.StatusBadRequest, i18n.T(i18n.Resolve(r), "err.invalid_body"))
		return
	}
	task, err := h.service.CreateTask(userID, req.Title)
	if err != nil {
		if errors.Is(err, ErrEmptyTitle) {
			middleware.ErrorJSON(w, http.StatusBadRequest, i18n.T(i18n.Resolve(r), "err.empty_title"))
			return
		}
		log.Printf("create task: %v", err)
		middleware.ErrorJSON(w, http.StatusInternalServerError, i18n.T(i18n.Resolve(r), "err.task_create_failed"))
		return
	}
	middleware.JSON(w, http.StatusCreated, map[string]any{"task": task})
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.CurrentUser(r)
	if !ok {
		middleware.ErrorJSON(w, http.StatusUnauthorized, i18n.T(i18n.Resolve(r), "err.unauthorized"))
		return
	}
	id := idFromPath(r)
	if id == "" {
		middleware.ErrorJSON(w, http.StatusBadRequest, i18n.T(i18n.Resolve(r), "err.task_id_required"))
		return
	}
	var req UpdateRequest
	if err := decodeBody(r, &req); err != nil {
		middleware.ErrorJSON(w, http.StatusBadRequest, i18n.T(i18n.Resolve(r), "err.invalid_body"))
		return
	}
	task, err := h.service.UpdateTask(id, userID, req)
	if err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			middleware.ErrorJSON(w, http.StatusNotFound, i18n.T(i18n.Resolve(r), "err.task_not_found"))
			return
		}
		log.Printf("update task: %v", err)
		middleware.ErrorJSON(w, http.StatusInternalServerError, i18n.T(i18n.Resolve(r), "err.task_update_failed"))
		return
	}
	middleware.JSON(w, http.StatusOK, map[string]any{"task": task})
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.CurrentUser(r)
	if !ok {
		middleware.ErrorJSON(w, http.StatusUnauthorized, i18n.T(i18n.Resolve(r), "err.unauthorized"))
		return
	}
	id := idFromPath(r)
	if id == "" {
		middleware.ErrorJSON(w, http.StatusBadRequest, i18n.T(i18n.Resolve(r), "err.task_id_required"))
		return
	}
	if err := h.service.DeleteTask(id, userID); err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			middleware.ErrorJSON(w, http.StatusNotFound, i18n.T(i18n.Resolve(r), "err.task_not_found"))
			return
		}
		log.Printf("delete task: %v", err)
		middleware.ErrorJSON(w, http.StatusInternalServerError, i18n.T(i18n.Resolve(r), "err.task_delete_failed"))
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
	if len(parts) >= 2 && parts[0] == "tasks" {
		return parts[1]
	}
	return ""
}
