// Package insights — laporan completion rate sprint.
package sprints

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	framework "github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/tasks"
	"github.com/gatralaya/framework/internal/modules/workspaces"
)

// SprintCompletionPoint is the completion aggregate for one sprint.
type SprintCompletionPoint struct {
	ID                          string   `json:"id"`
	Name                        string   `json:"name"`
	StartDate                   *string  `json:"start_date"`
	EndDate                     *string  `json:"end_date"`
	ReferenceDate               string   `json:"reference_date"`
	Completed                   *int64   `json:"completed"`
	TotalScope                  *int64   `json:"total_scope"`
	CompletionRate              *float64 `json:"completion_rate"`
	InitialScope                *int64   `json:"initial_scope"`
	CommitmentReliability       *float64 `json:"commitment_reliability"`
	ScopeAdditions              *int64   `json:"scope_additions"`
	ScopeRemovals               *int64   `json:"scope_removals"`
	Carryover                   *int64   `json:"carryover"`
	HistoryAvailable            bool     `json:"history_available"`
	HistoryAvailableFrom        *string  `json:"history_available_from"`
	ProjectionUpdatedAt         *string  `json:"projection_updated_at"`
	ProjectionDelayed           bool     `json:"projection_delayed"`
	MetricsStatus               string   `json:"metrics_status"`
	InitialScopeStatus          string   `json:"initial_scope_status"`
	CommitmentReliabilityStatus string   `json:"commitment_reliability_status"`
	ScopeAdditionsStatus        string   `json:"scope_additions_status"`
	ScopeRemovalsStatus         string   `json:"scope_removals_status"`
	CarryoverStatus             string   `json:"carryover_status"`
}

// SprintCompletionReport contains reference-date aggregates for a workspace.
type SprintCompletionReport struct {
	WorkspaceID string                  `json:"workspace_id"`
	Unit        string                  `json:"unit"`
	GeneratedAt string                  `json:"generated_at"`
	Points      []SprintCompletionPoint `json:"points"`
}

// SprintCompletionService builds authorized completion reports from projections.
type SprintCompletionService struct {
	controlDB *sql.DB
	tenants   *framework.TenantDatabaseResolver
	tenantDB  *sql.DB
}

// NewSprintCompletionService creates the sprint completion report service.
func NewSprintCompletionService(controlDB *sql.DB, tenants *framework.TenantDatabaseResolver) *SprintCompletionService {
	return &SprintCompletionService{controlDB: controlDB, tenants: tenants}
}

// WithTenantDB configures a direct tenant database for focused service tests.
func (s *SprintCompletionService) WithTenantDB(db *sql.DB) *SprintCompletionService {
	s.tenantDB = db
	return s
}

const (
	sprintMetricStatusAvailable          = "available"
	sprintMetricStatusFuture             = "future"
	sprintMetricStatusMissingStartDate   = "missing_start_date"
	sprintMetricStatusMissingEndDate     = "missing_end_date"
	sprintMetricStatusHistoryUnavailable = "history_unavailable"
	sprintMetricStatusHistoryGap         = "history_gap"
	sprintMetricStatusProjectionDelayed  = "projection_delayed"
	sprintMetricStatusEmptyInitialScope  = "empty_initial_scope"
)

// populateSprintCompletionMetrics extends each existing completion point with
// boundary-based task-record metrics and explicit unavailable states.
func (s *SprintCompletionService) populateSprintCompletionMetrics(
	taskRepo *tasks.Repository,
	workspaceID string,
	sprint Sprint,
	point *SprintCompletionPoint,
	today time.Time,
) {
	startStatus := sprintMetricStatusAvailable
	endStatus := sprintMetricStatusAvailable
	if sprint.StartDate == nil || strings.TrimSpace(*sprint.StartDate) == "" {
		startStatus = sprintMetricStatusMissingStartDate
	}
	if sprint.EndDate == nil || strings.TrimSpace(*sprint.EndDate) == "" {
		endStatus = sprintMetricStatusMissingEndDate
	}
	if startStatus != sprintMetricStatusAvailable {
		point.MetricsStatus = startStatus
		point.InitialScopeStatus = startStatus
		point.CommitmentReliabilityStatus = startStatus
		point.ScopeAdditionsStatus = startStatus
		point.ScopeRemovalsStatus = startStatus
		point.CarryoverStatus = startStatus
		return
	}
	if endStatus != sprintMetricStatusAvailable {
		point.MetricsStatus = endStatus
		point.InitialScopeStatus = endStatus
		point.CommitmentReliabilityStatus = endStatus
		point.ScopeAdditionsStatus = endStatus
		point.ScopeRemovalsStatus = endStatus
		point.CarryoverStatus = endStatus
		return
	}

	startDate := strings.TrimSpace(*sprint.StartDate)
	endDate := strings.TrimSpace(*sprint.EndDate)
	start, startErr := time.Parse(time.DateOnly, startDate)
	end, endErr := time.Parse(time.DateOnly, endDate)
	if startErr != nil {
		point.MetricsStatus = sprintMetricStatusMissingStartDate
		point.InitialScopeStatus = sprintMetricStatusMissingStartDate
		point.CommitmentReliabilityStatus = sprintMetricStatusMissingStartDate
		point.ScopeAdditionsStatus = sprintMetricStatusMissingStartDate
		point.ScopeRemovalsStatus = sprintMetricStatusMissingStartDate
		point.CarryoverStatus = sprintMetricStatusMissingStartDate
		return
	}
	if endErr != nil {
		point.MetricsStatus = sprintMetricStatusMissingEndDate
		point.InitialScopeStatus = sprintMetricStatusMissingEndDate
		point.CommitmentReliabilityStatus = sprintMetricStatusMissingEndDate
		point.ScopeAdditionsStatus = sprintMetricStatusMissingEndDate
		point.ScopeRemovalsStatus = sprintMetricStatusMissingEndDate
		point.CarryoverStatus = sprintMetricStatusMissingEndDate
		return
	}
	if start.After(today) || end.After(today) {
		point.MetricsStatus = sprintMetricStatusFuture
		point.InitialScopeStatus = sprintMetricStatusFuture
		point.CommitmentReliabilityStatus = sprintMetricStatusFuture
		point.ScopeAdditionsStatus = sprintMetricStatusFuture
		point.ScopeRemovalsStatus = sprintMetricStatusFuture
		point.CarryoverStatus = sprintMetricStatusFuture
		return
	}
	if point.ProjectionDelayed {
		point.MetricsStatus = sprintMetricStatusProjectionDelayed
		point.InitialScopeStatus = sprintMetricStatusProjectionDelayed
		point.CommitmentReliabilityStatus = sprintMetricStatusProjectionDelayed
		point.ScopeAdditionsStatus = sprintMetricStatusProjectionDelayed
		point.ScopeRemovalsStatus = sprintMetricStatusProjectionDelayed
		point.CarryoverStatus = sprintMetricStatusProjectionDelayed
		return
	}

	metrics, err := taskRepo.SprintBurndownMetricsInPeriod(
		workspaceID, sprint.ID, startDate, endDate,
	)
	if err != nil {
		point.MetricsStatus = sprintMetricStatusHistoryGap
		point.InitialScopeStatus = sprintMetricStatusHistoryGap
		point.CommitmentReliabilityStatus = sprintMetricStatusHistoryGap
		point.ScopeAdditionsStatus = sprintMetricStatusHistoryGap
		point.ScopeRemovalsStatus = sprintMetricStatusHistoryGap
		point.CarryoverStatus = sprintMetricStatusHistoryGap
		return
	}
	if metrics == nil || !metrics.HistoryAvailable || !metrics.InitialScopeAvailable {
		status := sprintMetricStatusHistoryGap
		if metrics == nil || metrics.HistoryAvailableFrom == nil {
			status = sprintMetricStatusHistoryUnavailable
		}
		point.MetricsStatus = status
		point.InitialScopeStatus = status
		point.CommitmentReliabilityStatus = status
		point.ScopeAdditionsStatus = status
		point.ScopeRemovalsStatus = status
		point.CarryoverStatus = status
		return
	}

	initialScope := int64(len(metrics.InitialScopeTaskIDs))
	point.InitialScope = &initialScope
	point.ScopeAdditions = metrics.ScopeAdditions
	point.ScopeRemovals = metrics.ScopeRemovals
	point.InitialScopeStatus = sprintMetricStatusAvailable
	point.ScopeAdditionsStatus = sprintMetricStatusAvailable
	point.ScopeRemovalsStatus = sprintMetricStatusAvailable

	if initialScope == 0 {
		point.InitialScopeStatus = sprintMetricStatusEmptyInitialScope
		point.CommitmentReliabilityStatus = sprintMetricStatusEmptyInitialScope
		point.CarryoverStatus = sprintMetricStatusEmptyInitialScope
		point.Carryover = new(int64)
		point.MetricsStatus = sprintMetricStatusEmptyInitialScope
		return
	}

	completedInitial := int64(0)
	carryover := int64(0)
	statesComplete := true
	for _, taskID := range metrics.InitialScopeTaskIDs {
		state, ok := metrics.EndTaskStates[taskID]
		if !ok {
			statesComplete = false
			break
		}
		if state.Deleted {
			continue
		}
		if state.IsDone {
			completedInitial++
		} else {
			carryover++
		}
	}
	if !statesComplete {
		point.MetricsStatus = sprintMetricStatusHistoryGap
		point.CommitmentReliabilityStatus = sprintMetricStatusHistoryGap
		point.CarryoverStatus = sprintMetricStatusHistoryGap
		return
	}

	reliability := float64(completedInitial) / float64(initialScope) * 100
	point.CommitmentReliability = &reliability
	point.Carryover = &carryover
	point.CommitmentReliabilityStatus = sprintMetricStatusAvailable
	point.CarryoverStatus = sprintMetricStatusAvailable
	point.MetricsStatus = sprintMetricStatusAvailable
}

// Report returns authorized reference-date completion aggregates for a workspace.
func (s *SprintCompletionService) Report(userID, workspaceID string) (*SprintCompletionReport, error) {
	if strings.TrimSpace(workspaceID) == "" {
		return nil, workspaces.ErrWorkspaceNotFound
	}
	ownerID, err := workspaces.OwnerIDFromWorkspaceID(workspaceID)
	if err != nil {
		return nil, workspaces.ErrWorkspaceNotFound
	}

	var tenantDB *framework.TenantHandle
	var tenantOpenDB *sql.DB
	var tenantStore *collectionstore.Store
	if s.tenantDB != nil {
		tenantOpenDB = s.tenantDB
		tenantStore = collectionstore.New(s.tenantDB, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
	} else {
		if s.tenants == nil {
			return nil, errors.New("tenant database resolver unavailable")
		}
		tenantDB, err = s.tenants.Open(ownerID)
		if err != nil {
			return nil, err
		}
		defer tenantDB.Release()
		tenantOpenDB = tenantDB.DB
		tenantStore = tenantDB.Store
	}

	ctx := context.Background()
	workspaceRepo := workspaces.NewRepository(tenantOpenDB).WithStore(tenantStore).WithUserDB(s.controlDB)
	if err := workspaceRepo.EnsureCollections(); err != nil {
		return nil, err
	}
	if _, err := workspaces.NewService(workspaceRepo).GetWorkspace(userID, workspaceID); err != nil {
		return nil, err
	}

	sprintRepo := NewRepository(tenantOpenDB).WithStore(tenantStore)
	if err := sprintRepo.EnsureCollections(ctx); err != nil {
		return nil, err
	}
	sprintItems, err := sprintRepo.List(ctx, workspaceID)
	if err != nil {
		return nil, err
	}

	taskRepo := tasks.NewRepository(tenantOpenDB).WithStore(tenantStore).WithUserDB(s.controlDB)
	if err := taskRepo.EnsureCollections(); err != nil {
		return nil, err
	}

	now := chartNow().UTC()
	today := now.Format(time.DateOnly)
	todayDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	referenceDates := make(map[string]string, len(sprintItems))
	batchReferenceDates := make(map[string]string, len(sprintItems))
	for i := range sprintItems {
		sprint := sprintItems[i]
		referenceDate := today
		if sprint.EndDate != nil {
			end, err := time.Parse(time.DateOnly, strings.TrimSpace(*sprint.EndDate))
			if err != nil {
				return nil, err
			}
			referenceDate = end.Format(time.DateOnly)
		}
		referenceDates[sprint.ID] = referenceDate
		if reference, err := time.Parse(time.DateOnly, referenceDate); err == nil &&
			!reference.After(todayDate) {
			batchReferenceDates[sprint.ID] = referenceDate
		}
	}

	projections, daily, err := taskRepo.SprintBurndownVelocityData(workspaceID, batchReferenceDates)
	if err != nil {
		return nil, err
	}

	points := make([]SprintCompletionPoint, 0, len(sprintItems))
	for i := range sprintItems {
		sprint := sprintItems[i]
		referenceDate := referenceDates[sprint.ID]
		projection := projections[sprint.ID]
		point := SprintCompletionPoint{
			ID:                sprint.ID,
			Name:              sprint.Name,
			StartDate:         sprint.StartDate,
			EndDate:           sprint.EndDate,
			ReferenceDate:     referenceDate,
			ProjectionDelayed: projectionDelayed(projection),
		}
		if projection != nil {
			if projection.LastUpdatedAt != "" {
				updated := projection.LastUpdatedAt
				point.ProjectionUpdatedAt = &updated
			}
			if projection.HistoryAvailableFrom != "" {
				if historyStart, err := time.Parse(time.DateOnly, projection.HistoryAvailableFrom); err == nil {
					historyStartRFC3339 := historyStart.Format(time.RFC3339)
					point.HistoryAvailableFrom = &historyStartRFC3339
				}
			}
		}

		s.populateSprintCompletionMetrics(taskRepo, workspaceID, sprint, &point, todayDate)

		reference, parseErr := time.Parse(time.DateOnly, referenceDate)
		if parseErr != nil || reference.After(todayDate) || projection == nil ||
			strings.TrimSpace(projection.HistoryAvailableFrom) == "" {
			points = append(points, point)
			continue
		}
		historyStart, historyErr := time.Parse(time.DateOnly, projection.HistoryAvailableFrom)
		snapshot := daily[sprint.ID]
		if historyErr != nil || reference.Before(historyStart) || snapshot == nil {
			points = append(points, point)
			continue
		}

		completed := snapshot.Completed
		totalScope := snapshot.TotalScope
		point.Completed = &completed
		point.TotalScope = &totalScope
		point.HistoryAvailable = true
		if totalScope > 0 {
			rate := float64(completed) / float64(totalScope) * 100
			point.CompletionRate = &rate
		}
		points = append(points, point)
	}

	return &SprintCompletionReport{
		WorkspaceID: workspaceID,
		Unit:        "tasks",
		GeneratedAt: now.Format(time.RFC3339),
		Points:      points,
	}, nil
}
