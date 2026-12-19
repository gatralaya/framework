// Package insights — laporan completion rate sprint.
package insights

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	framework "github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/sprints"
	"github.com/gatralaya/framework/internal/modules/tasks"
	"github.com/gatralaya/framework/internal/modules/workspaces"
)

// SprintCompletionPoint is the completion aggregate for one sprint.
type SprintCompletionPoint struct {
	ID                   string   `json:"id"`
	Name                 string   `json:"name"`
	StartDate            *string  `json:"start_date"`
	EndDate              *string  `json:"end_date"`
	ReferenceDate        string   `json:"reference_date"`
	Completed            *int64   `json:"completed"`
	TotalScope           *int64   `json:"total_scope"`
	CompletionRate       *float64 `json:"completion_rate"`
	HistoryAvailable     bool     `json:"history_available"`
	HistoryAvailableFrom *string  `json:"history_available_from"`
	ProjectionUpdatedAt  *string  `json:"projection_updated_at"`
	ProjectionDelayed    bool     `json:"projection_delayed"`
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
	if s.tenantDB != nil {
		tenantOpenDB = s.tenantDB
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
	}

	ctx := context.Background()
	workspaceRepo := workspaces.NewRepository(tenantOpenDB).WithUserDB(s.controlDB)
	if err := workspaceRepo.EnsureCollections(); err != nil {
		return nil, err
	}
	if _, err := workspaces.NewService(workspaceRepo).GetWorkspace(userID, workspaceID); err != nil {
		return nil, err
	}

	sprintRepo := sprints.NewRepository(tenantOpenDB)
	if err := sprintRepo.EnsureCollections(ctx); err != nil {
		return nil, err
	}
	sprintItems, err := sprintRepo.List(ctx, workspaceID)
	if err != nil {
		return nil, err
	}

	taskRepo := tasks.NewRepository(tenantOpenDB).WithUserDB(s.controlDB)
	if err := taskRepo.EnsureCollections(); err != nil {
		return nil, err
	}

	now := Now().UTC()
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
