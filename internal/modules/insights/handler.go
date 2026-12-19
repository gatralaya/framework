// Package insights — handler laporan Wawasan Workspace.
package insights

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/sprints"
	"github.com/gatralaya/framework/internal/modules/tasks"
	"github.com/gatralaya/framework/internal/modules/workspaces"
)

// Handler serves workspace insights from projections.
type Handler struct {
	store                   *collectionstore.Store
	pageTemplate            *template.Template
	baseURL                 string
	overviewService         *OverviewService
	sprintChartService      *SprintChartService
	velocityService         *VelocityService
	sprintCompletionService *SprintCompletionService
	flowService             *FlowService
	deliveryWorkloadService *DeliveryWorkloadService
	agingWIPService         *AgingWIPService
}

var errInsightsPeriodTooLong = errors.New("rentang insight melebihi dua tahun")

// NewHandler creates an insights API handler.
func NewHandler(controlDB *sql.DB, tenants *framework.TenantDatabaseResolver) *Handler {
	return &Handler{
		store:                   collectionstore.New(controlDB),
		pageTemplate:            parsePage(),
		overviewService:         NewOverviewService(controlDB, tenants),
		sprintChartService:      NewSprintChartService(controlDB, tenants),
		velocityService:         NewVelocityService(controlDB, tenants),
		sprintCompletionService: NewSprintCompletionService(controlDB, tenants),
		flowService:             NewFlowService(controlDB, tenants),
		deliveryWorkloadService: NewDeliveryWorkloadService(controlDB, tenants),
		agingWIPService:         NewAgingWIPService(controlDB, tenants),
	}
}

// WithBaseURL configures page metadata.
func (h *Handler) WithBaseURL(baseURL string) *Handler {
	h.baseURL = baseURL
	return h
}

// WithTenantDB configures a direct tenant database for focused handler tests.
func (h *Handler) WithTenantDB(db *sql.DB) *Handler {
	if h.overviewService != nil {
		h.overviewService.WithTenantDB(db)
	}
	if h.sprintChartService != nil {
		h.sprintChartService.WithTenantDB(db)
	}
	if h.flowService != nil {
		h.flowService.WithTenantDB(db)
	}
	if h.velocityService != nil {
		h.velocityService.WithTenantDB(db)
	}
	if h.sprintCompletionService != nil {
		h.sprintCompletionService.WithTenantDB(db)
	}
	if h.deliveryWorkloadService != nil {
		h.deliveryWorkloadService.WithTenantDB(db)
	}
	return h
}

func (h *Handler) page(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.resolveUserID(r); !ok {
		framework.ExpireSessionCookie(w)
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
		OGImage     string
		framework.PageData
	}{
		InitialData: template.JS(data),
		OGImage:     framework.OGImageURL(h.baseURL),
		PageData:    framework.PageData{Lang: lang},
	}
	if err := h.pageTemplate.ExecuteTemplate(w, "index.gohtml", page); err != nil {
		log.Printf("render insights page: %v", err)
	}
}

func (h *Handler) resolveUserID(r *http.Request) (string, bool) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		return "", false
	}
	username := strings.TrimPrefix(r.PathValue("username"), "@")
	if username == "" {
		return userID, true
	}
	result, err := h.store.Search(context.Background(), collectionstore.UsersCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{{
			Field: "email_norm",
			Op:    collectionstore.OpEqual,
			Value: strings.ToLower(username),
		}},
		Limit: 1,
	})
	if err != nil || len(result.Documents) == 0 {
		return "", false
	}
	return userID, result.Documents[0].ID == userID
}

func (h *Handler) velocity(w http.ResponseWriter, r *http.Request) {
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
	if err := framework.ChargeWorkspaceRequest(r.Context(), userID, workspaceID); err != nil {
		framework.WriteChargeError(w, r, err)
		return
	}
	report, err := h.velocityService.Report(userID, workspaceID)
	if err != nil {
		if errors.Is(err, workspaces.ErrWorkspaceNotFound) {
			framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.workspace_not_found"))
			return
		}
		log.Printf("velocity operation: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.insights_failed"))
		return
	}
	framework.JSON(w, http.StatusOK, report)
}

func (h *Handler) flow(w http.ResponseWriter, r *http.Request) {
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
	weeks := defaultFlowWeeks
	if rawWeeks := strings.TrimSpace(r.URL.Query().Get("weeks")); rawWeeks != "" {
		parsed, err := strconv.Atoi(rawWeeks)
		if err != nil || parsed <= 0 {
			framework.ErrorJSON(w, http.StatusBadRequest, "invalid weeks parameter")
			return
		}
		weeks = parsed
	}
	if err := framework.ChargeWorkspaceRequest(r.Context(), userID, workspaceID); err != nil {
		framework.WriteChargeError(w, r, err)
		return
	}
	report, err := h.flowService.Report(userID, workspaceID, weeks)
	if err != nil {
		if errors.Is(err, workspaces.ErrWorkspaceNotFound) {
			framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.workspace_not_found"))
			return
		}
		log.Printf("flow operation: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.insights_failed"))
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
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.workspace_required"))
		return
	}
	if err := framework.ChargeWorkspaceRequest(r.Context(), userID, workspaceID); err != nil {
		framework.WriteChargeError(w, r, err)
		return
	}
	report, err := h.sprintCompletionService.Report(userID, workspaceID)
	if err != nil {
		if errors.Is(err, workspaces.ErrWorkspaceNotFound) {
			framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.workspace_not_found"))
			return
		}
		log.Printf("sprint completion operation: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.insights_failed"))
		return
	}
	framework.JSON(w, http.StatusOK, report)
}

func (h *Handler) sprintChart(w http.ResponseWriter, r *http.Request) {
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
	sprintID := strings.TrimSpace(r.PathValue("sprint_id"))
	if sprintID == "" {
		sprintID = strings.TrimSpace(r.URL.Query().Get("sprint_id"))
	}
	if sprintID == "" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.sprint_id_required"))
		return
	}
	if err := framework.ChargeWorkspaceRequest(r.Context(), userID, workspaceID); err != nil {
		framework.WriteChargeError(w, r, err)
		return
	}

	startOverride := strings.TrimSpace(r.URL.Query().Get("start_date"))
	if startOverride == "" {
		startOverride = strings.TrimSpace(r.URL.Query().Get("start"))
	}
	endOverride := strings.TrimSpace(r.URL.Query().Get("end_date"))
	if endOverride == "" {
		endOverride = strings.TrimSpace(r.URL.Query().Get("end"))
	}

	report, err := h.sprintChartService.SprintBurndownReport(
		userID, workspaceID, sprintID, startOverride, endOverride,
	)
	if err != nil {
		h.writeSprintChartError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusOK, report)
}

func (h *Handler) writeSprintChartError(w http.ResponseWriter, r *http.Request, err error) {
	lang := framework.Resolve(r)
	switch {
	case errors.Is(err, workspaces.ErrWorkspaceNotFound):
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(lang, "err.workspace_not_found"))
	case errors.Is(err, sprints.ErrSprintNotFound):
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(lang, "sprints.error_not_found"))
	case errors.Is(err, ErrSprintChartPeriodTooLong):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.sprint_chart_period_too_long"))
	case errors.Is(err, ErrSprintChartPeriodInvalid), errors.Is(err, tasks.ErrInvalidSprintBurndownPeriod):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.sprint_chart_period_invalid"))
	default:
		log.Printf("sprint chart operation: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.sprint_chart_failed"))
	}
}

func (h *Handler) report(w http.ResponseWriter, r *http.Request) {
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
	if err := framework.ChargeWorkspaceRequest(r.Context(), userID, workspaceID); err != nil {
		framework.WriteChargeError(w, r, err)
		return
	}
	start, end, preset, err := parsePeriod(r)
	if errors.Is(err, errInsightsPeriodTooLong) {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.insights_period_too_long"))
		return
	}
	if err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}

	report, err := h.overviewService.Report(userID, workspaceID, start, end)
	if err != nil {
		if errors.Is(err, workspaces.ErrWorkspaceNotFound) || errors.Is(err, tasks.ErrTaskNotFound) {
			framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.workspace_not_found"))
			return
		}
		if errors.Is(err, tasks.ErrInvalidInsightsPeriod) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
			return
		}
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.insights_failed"))
		return
	}
	report.Period.Preset = preset
	framework.JSON(w, http.StatusOK, report)
}

func (h *Handler) deliveryWorkload(w http.ResponseWriter, r *http.Request) {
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
	if err := framework.ChargeWorkspaceRequest(r.Context(), userID, workspaceID); err != nil {
		framework.WriteChargeError(w, r, err)
		return
	}
	start := strings.TrimSpace(r.URL.Query().Get("start"))
	end := strings.TrimSpace(r.URL.Query().Get("end"))
	report, err := h.deliveryWorkloadService.Report(userID, workspaceID, start, end)
	if err != nil {
		if errors.Is(err, workspaces.ErrWorkspaceNotFound) {
			framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.workspace_not_found"))
			return
		}
		framework.ErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	framework.JSON(w, http.StatusOK, report)
}

func parsePeriod(r *http.Request) (string, string, string, error) {
	now := time.Now().UTC()
	preset := strings.TrimSpace(r.URL.Query().Get("preset"))
	if preset == "" {
		preset = "7d"
	}
	if preset == "custom" {
		startDate := strings.TrimSpace(r.URL.Query().Get("start"))
		endDate := strings.TrimSpace(r.URL.Query().Get("end"))
		start, err := time.Parse("2006-01-02", startDate)
		if err != nil {
			return "", "", "", tasks.ErrInvalidInsightsPeriod
		}
		end, err := time.Parse("2006-01-02", endDate)
		if err != nil || end.Before(start) {
			return "", "", "", tasks.ErrInvalidInsightsPeriod
		}
		if end.After(start.AddDate(2, 0, 0)) {
			return "", "", "", errInsightsPeriodTooLong
		}
		end = time.Date(end.Year(), end.Month(), end.Day(), 23, 59, 59, 0, time.UTC)
		return start.Format(time.RFC3339), end.Format(time.RFC3339), preset, nil
	}
	days := 7
	switch preset {
	case "14d":
		days = 14
	case "30d":
		days = 30
	case "7d":
	default:
		return "", "", "", tasks.ErrInvalidInsightsPeriod
	}
	start := now.AddDate(0, 0, -days)
	return start.Format(time.RFC3339), now.Format(time.RFC3339), preset, nil
}

func (h *Handler) agingWIP(w http.ResponseWriter, r *http.Request) {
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
	staleDays := defaultStaleDays
	if raw := strings.TrimSpace(r.URL.Query().Get("stale_days")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
			return
		}
		staleDays = parsed
	}
	report, err := h.agingWIPService.Report(userID, workspaceID, staleDays)
	if err != nil {
		if errors.Is(err, workspaces.ErrWorkspaceNotFound) || errors.Is(err, tasks.ErrTaskNotFound) {
			framework.ErrorJSON(w, http.StatusNotFound, framework.T(framework.Resolve(r), "err.workspace_not_found"))
			return
		}
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.insights_failed"))
		return
	}
	framework.JSON(w, http.StatusOK, report)
}
