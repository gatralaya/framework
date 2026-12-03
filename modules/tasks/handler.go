// Package tasks — handler HTTP untuk CRUD tugas.
package tasks

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/gatralaya/gatra/core/middleware"
	"github.com/gatralaya/gatra/core/router"
)

// Handler menangani permintaan tasks.
type Handler struct {
	service *Service
}

// NewHandler membuat handler tasks.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Routes mengembalikan rute tasks (semua privat).
func (h *Handler) Routes() []router.Route {
	return []router.Route{
		{Method: "GET", Path: "/tasks", Handler: h.list, Access: router.AccessPrivate},
		{Method: "POST", Path: "/tasks", Handler: h.create, Access: router.AccessPrivate},
		{Method: "PATCH", Path: "/tasks/{id}", Handler: h.update, Access: router.AccessPrivate},
		{Method: "DELETE", Path: "/tasks/{id}", Handler: h.delete, Access: router.AccessPrivate},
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
