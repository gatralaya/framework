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

	"github.com/gatralaya/fwg/core/middleware"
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

// tasksPage menampilkan halaman daftar tugas (page/index.html) versi SSR.
func (h *Handler) tasksPage(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.CurrentUser(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	items, err := h.service.ListTasks(userID)
	if err != nil {
		log.Printf("tasks page: %v", err)
		middleware.ErrorJSON(w, http.StatusInternalServerError, "gagal memuat tugas")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.page.ExecuteTemplate(w, "index.html", map[string]any{"Tasks": items}); err != nil {
		log.Printf("render tasks page: %v", err)
	}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.CurrentUser(r)
	if !ok {
		middleware.ErrorJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	items, err := h.service.ListTasks(userID)
	if err != nil {
		log.Printf("list tasks: %v", err)
		middleware.ErrorJSON(w, http.StatusInternalServerError, "gagal memuat tugas")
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
		middleware.ErrorJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req CreateRequest
	if err := decodeBody(r, &req); err != nil {
		middleware.ErrorJSON(w, http.StatusBadRequest, "body tidak valid")
		return
	}
	task, err := h.service.CreateTask(userID, req.Title)
	if err != nil {
		if errors.Is(err, ErrEmptyTitle) {
			middleware.ErrorJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		log.Printf("create task: %v", err)
		middleware.ErrorJSON(w, http.StatusInternalServerError, "gagal membuat tugas")
		return
	}
	middleware.JSON(w, http.StatusCreated, map[string]any{"task": task})
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.CurrentUser(r)
	if !ok {
		middleware.ErrorJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id := idFromPath(r)
	if id == "" {
		middleware.ErrorJSON(w, http.StatusBadRequest, "id tugas wajib")
		return
	}
	var req UpdateRequest
	if err := decodeBody(r, &req); err != nil {
		middleware.ErrorJSON(w, http.StatusBadRequest, "body tidak valid")
		return
	}
	task, err := h.service.UpdateTask(id, userID, req)
	if err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			middleware.ErrorJSON(w, http.StatusNotFound, err.Error())
			return
		}
		log.Printf("update task: %v", err)
		middleware.ErrorJSON(w, http.StatusInternalServerError, "gagal memperbarui tugas")
		return
	}
	middleware.JSON(w, http.StatusOK, map[string]any{"task": task})
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.CurrentUser(r)
	if !ok {
		middleware.ErrorJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id := idFromPath(r)
	if id == "" {
		middleware.ErrorJSON(w, http.StatusBadRequest, "id tugas wajib")
		return
	}
	if err := h.service.DeleteTask(id, userID); err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			middleware.ErrorJSON(w, http.StatusNotFound, err.Error())
			return
		}
		log.Printf("delete task: %v", err)
		middleware.ErrorJSON(w, http.StatusInternalServerError, "gagal menghapus tugas")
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
