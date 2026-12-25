// Package sprints — handler HTTP untuk CRUD sprint dan assignment task.
package sprints

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/tasks"
	"github.com/gatralaya/framework/internal/modules/workspaces"
)

// Handler menangani permintaan Sprint.
type Handler struct {
	service     *Service
	tenantDB    *sql.DB
	page        *template.Template
	baseURL     string
	tenants     *framework.TenantDatabaseResolver
	controlDB   *sql.DB
	lookupUser  func(email string) (string, bool)
	lookupEmail func(userID string) (string, bool)
}

// WithTenantDB sets a direct tenant database for focused handler tests.
func (h *Handler) WithTenantDB(db *sql.DB) *Handler {
	h.tenantDB = db
	return h
}

// NewHandler membuat handler Sprint.
func NewHandler(service *Service, tenants ...*framework.TenantDatabaseResolver) *Handler {
	var resolver *framework.TenantDatabaseResolver
	if len(tenants) > 0 {
		resolver = tenants[0]
	}
	return &Handler{service: service, page: parsePage(), tenants: resolver}
}

// WithControlDB mengatur database control untuk resolusi pengguna.
func (h *Handler) WithControlDB(db *sql.DB) *Handler {
	h.controlDB = db
	return h
}

// WithBaseURL mengatur base URL metadata halaman.
func (h *Handler) WithBaseURL(baseURL string) *Handler {
	h.baseURL = baseURL
	return h
}

func (h *Handler) resolveUserID(r *http.Request) (string, bool) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		return "", false
	}
	username := r.PathValue("username")
	if username == "" {
		return userID, true
	}
	email := strings.TrimPrefix(username, "@")
	if h.lookupUser != nil {
		if id, found := h.lookupUser(email); found && id == userID {
			return userID, true
		}
	}
	return "", false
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
		return nil, workspaces.ErrWorkspaceNotFound
	}
	if h.lookupEmail == nil {
		return nil, errors.New("control database user lookup is unavailable")
	}
	if _, ok := h.lookupEmail(ownerID); !ok {
		return nil, workspaces.ErrWorkspaceNotFound
	}
	db, err := h.tenants.Open(ownerID)
	if err != nil {
		return nil, err
	}
	repo := NewRepository(db.DB).WithStore(db.Store)
	if err := repo.EnsureCollections(context.Background()); err != nil {
		db.Release()
		return nil, err
	}
	service := NewService(repo)
	service.release = db.Release
	return service, nil
}

func (h *Handler) sprintsPage(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ExpireSessionCookie(w)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	lang := framework.Resolve(r)
	menu := framework.MenuForUser(userID)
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
		log.Printf("render sprints page: %v", err)
	}
}

func (h *Handler) resolveWorkspace(w http.ResponseWriter, r *http.Request, bodyWorkspaceID string) (string, bool) {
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

func (h *Handler) overview(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID, ok := h.resolveWorkspace(w, r, "")
	if !ok {
		return
	}
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	defer service.Release()
	data, err := service.Overview(userID, workspaceID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusOK, data)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	var req CreateSprintRequest
	if err := decodeBody(r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	workspaceID, ok := h.resolveWorkspace(w, r, req.WorkspaceID)
	if !ok {
		return
	}
	req.WorkspaceID = workspaceID
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	defer service.Release()
	sprint, err := service.Create(userID, req)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusCreated, map[string]any{"sprint": sprint})
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	var req UpdateSprintRequest
	if err := decodeBody(r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	workspaceID, ok := h.resolveWorkspace(w, r, r.URL.Query().Get("workspace_id"))
	if !ok {
		return
	}
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	defer service.Release()
	sprint, err := service.Update(userID, workspaceID, r.PathValue("id"), req)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"sprint": sprint})
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID, ok := h.resolveWorkspace(w, r, r.URL.Query().Get("workspace_id"))
	if !ok {
		return
	}
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	defer service.Release()
	if err := service.Delete(userID, workspaceID, r.PathValue("id")); err != nil {
		h.writeError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) assignTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	var req AssignTaskRequest
	if err := decodeBody(r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	workspaceID, ok := h.resolveWorkspace(w, r, req.WorkspaceID)
	if !ok {
		return
	}
	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	defer service.Release()
	task, err := service.AssignTask(userID, workspaceID, r.PathValue("task_id"), req.SprintID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"task": task})
}

func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	lang := framework.Resolve(r)
	if framework.IsChargeError(err) {
		framework.WriteChargeError(w, r, err)
		return
	}
	switch {
	case errors.Is(err, workspaces.ErrWorkspaceNotFound):
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(lang, "err.workspace_not_found"))
	case errors.Is(err, ErrSprintNotFound):
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(lang, "sprints.error_not_found"))
	case errors.Is(err, ErrSprintNameEmpty):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "sprints.validation_name_required"))
	case errors.Is(err, ErrSprintNameTooLong):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "sprints.validation_name_too_long"))
	case errors.Is(err, ErrSprintInvalidDate):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "sprints.validation_invalid_date"))
	case errors.Is(err, ErrSprintDateRange):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "sprints.validation_date_range"))
	case errors.Is(err, ErrSprintChartPeriodInvalid), errors.Is(err, ErrSprintChartPeriodTooLong):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "sprints.validation_date_range"))
	case errors.Is(err, ErrSprintTaskArchived):
		framework.ErrorJSON(w, http.StatusConflict, framework.T(lang, "sprints.error_archived_task"))
	case errors.Is(err, ErrSprintTaskMismatch), errors.Is(err, tasks.ErrTaskNotFound):
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(lang, "sprints.error_task_not_found"))
	default:
		log.Printf("sprints operation: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "sprints.error_failed"))
	}
}

func decodeBody(r *http.Request, value any) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, value)
}

func (h *Handler) sprintChart(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	sprintID := strings.TrimSpace(r.PathValue("sprint_id"))
	if sprintID == "" {
		sprintID = strings.TrimSpace(r.URL.Query().Get("sprint_id"))
	}
	if sprintID == "" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	workspaceID := strings.TrimSpace(r.URL.Query().Get("workspace_id"))
	startStr := strings.TrimSpace(r.URL.Query().Get("start"))
	endStr := strings.TrimSpace(r.URL.Query().Get("end"))
	if startStr == "" {
		startStr = strings.TrimSpace(r.URL.Query().Get("start_date"))
	}
	if endStr == "" {
		endStr = strings.TrimSpace(r.URL.Query().Get("end_date"))
	}
	service := NewSprintChartService(h.controlDB, h.tenants)
	if h.tenantDB != nil {
		service.WithTenantDB(h.tenantDB)
	}
	report, err := service.SprintBurndownReport(userID, workspaceID, sprintID, startStr, endStr)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusOK, report)
}

func (h *Handler) velocity(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID := strings.TrimSpace(r.URL.Query().Get("workspace_id"))
	if workspaceID == "" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	service := NewVelocityService(h.controlDB, h.tenants)
	if h.tenantDB != nil {
		service.WithTenantDB(h.tenantDB)
	}
	report, err := service.Report(userID, workspaceID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusOK, report)
}

func (h *Handler) sprintCompletion(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID := strings.TrimSpace(r.URL.Query().Get("workspace_id"))
	if workspaceID == "" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	service := NewSprintCompletionService(h.controlDB, h.tenants)
	if h.tenantDB != nil {
		service.WithTenantDB(h.tenantDB)
	}
	report, err := service.Report(userID, workspaceID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusOK, report)
}
