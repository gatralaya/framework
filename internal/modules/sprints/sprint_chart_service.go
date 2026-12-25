// Package insights — endpoint chart burndown dan burnup sprint.
package sprints

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/tasks"
	"github.com/gatralaya/framework/internal/modules/workspaces"
)

var (
	// ErrSprintChartPeriodInvalid is returned for invalid chart date ranges.
	ErrSprintChartPeriodInvalid = tasks.ErrInvalidSprintBurndownPeriod
	// ErrSprintChartPeriodTooLong is returned when a chart range exceeds 366 inclusive days.
	ErrSprintChartPeriodTooLong = errors.New("sprint chart period exceeds 366 days")
)

// Now returns the UTC time used for sprint chart period defaults.
var chartNow = time.Now

// SprintChartSprint is the sprint metadata included in the chart response.
type SprintChartSprint struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	StartDate *string `json:"start_date"`
	EndDate   *string `json:"end_date"`
}

// SprintChartPeriod is an RFC3339 UTC chart range.
type SprintChartPeriod struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// SprintChartReport is the chart response shared by burndown and burnup views.
type SprintChartReport struct {
	Sprint                           SprintChartSprint           `json:"sprint"`
	Period                           SprintChartPeriod           `json:"period"`
	Unit                             string                      `json:"unit"`
	Points                           []tasks.SprintBurndownPoint `json:"points"`
	HistoryAvailable                 bool                        `json:"history_available"`
	IncludesSyntheticStarterActivity bool                        `json:"includes_synthetic_starter_activity"`
	HistoryAvailableFrom             *string                     `json:"history_available_from"`
	ProjectionUpdatedAt              *string                     `json:"projection_updated_at"`
}

// SprintChartService coordinates sprint chart authorization, period validation, and projections.
type SprintChartService struct {
	controlDB *sql.DB
	tenants   *framework.TenantDatabaseResolver
	tenantDB  *sql.DB
}

// NewSprintChartService creates the sprint chart service.
func NewSprintChartService(controlDB *sql.DB, tenants *framework.TenantDatabaseResolver) *SprintChartService {
	return &SprintChartService{controlDB: controlDB, tenants: tenants}
}

// WithTenantDB configures a direct tenant database for focused service tests.
func (s *SprintChartService) WithTenantDB(db *sql.DB) *SprintChartService {
	s.tenantDB = db
	return s
}

// ResolveSprintChartPeriod applies sprint defaults and optional date overrides.
func ResolveSprintChartPeriod(sprint *Sprint, startOverride, endOverride string) (time.Time, time.Time, error) {
	if sprint == nil {
		return time.Time{}, time.Time{}, ErrSprintChartPeriodInvalid
	}

	startText := strings.TrimSpace(startOverride)
	var start time.Time
	if startText == "" {
		if sprint.StartDate != nil {
			startText = strings.TrimSpace(*sprint.StartDate)
		}
	}
	if startText == "" {
		createdAt, err := parseSprintCreatedAt(sprint.CreatedAt)
		if err != nil {
			return time.Time{}, time.Time{}, ErrSprintChartPeriodInvalid
		}
		start = time.Date(createdAt.Year(), createdAt.Month(), createdAt.Day(), 0, 0, 0, 0, time.UTC)
	} else {
		parsed, err := time.Parse(time.DateOnly, startText)
		if err != nil {
			return time.Time{}, time.Time{}, ErrSprintChartPeriodInvalid
		}
		start = parsed
	}

	endText := strings.TrimSpace(endOverride)
	var end time.Time
	if endText == "" && sprint.EndDate != nil {
		endText = strings.TrimSpace(*sprint.EndDate)
	}
	if endText == "" {
		now := chartNow().UTC()
		end = time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, time.UTC)
	} else {
		parsed, err := time.Parse(time.DateOnly, endText)
		if err != nil {
			return time.Time{}, time.Time{}, ErrSprintChartPeriodInvalid
		}
		end = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 23, 59, 59, 0, time.UTC)
	}

	start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
	if end.Before(start) {
		return time.Time{}, time.Time{}, ErrSprintChartPeriodInvalid
	}
	inclusiveDays := end.Truncate(24*time.Hour).Sub(start)/(24*time.Hour) + 1
	if inclusiveDays > tasks.MaxSprintBurndownPeriodDays {
		return time.Time{}, time.Time{}, ErrSprintChartPeriodTooLong
	}
	return start, end, nil
}

func parseSprintCreatedAt(value string) (time.Time, error) {
	if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return parsed.UTC(), nil
	}
	return time.Parse(time.RFC3339, value)
}

// SprintBurndownReport returns the sprint chart after canonical workspace and sprint authorization.
func (s *SprintChartService) SprintBurndownReport(
	userID, workspaceID, sprintID, startOverride, endOverride string,
) (*SprintChartReport, error) {
	if strings.TrimSpace(workspaceID) == "" {
		return nil, workspaces.ErrWorkspaceNotFound
	}
	if strings.TrimSpace(sprintID) == "" {
		return nil, ErrSprintNotFound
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
	workspaceService := workspaces.NewService(workspaceRepo)
	if _, err := workspaceService.GetWorkspace(userID, workspaceID); err != nil {
		return nil, err
	}

	sprintRepo := NewRepository(tenantOpenDB).WithStore(tenantStore)
	if err := sprintRepo.EnsureCollections(ctx); err != nil {
		return nil, err
	}
	sprint, err := sprintRepo.Get(ctx, workspaceID, sprintID)
	if err != nil {
		return nil, err
	}
	if sprint == nil {
		return nil, ErrSprintNotFound
	}

	start, end, err := ResolveSprintChartPeriod(sprint, startOverride, endOverride)
	if err != nil {
		return nil, err
	}

	taskRepo := tasks.NewRepository(tenantOpenDB).WithStore(tenantStore).WithUserDB(s.controlDB)
	if err := taskRepo.EnsureCollections(); err != nil {
		return nil, err
	}
	taskService := tasks.NewService(taskRepo)
	chart, err := taskService.SprintBurndownReport(
		userID,
		workspaceID,
		sprintID,
		start.Format(time.DateOnly),
		end.Format(time.DateOnly),
	)
	if err != nil {
		return nil, err
	}

	return &SprintChartReport{
		Sprint: SprintChartSprint{
			ID:        sprint.ID,
			Name:      sprint.Name,
			StartDate: sprint.StartDate,
			EndDate:   sprint.EndDate,
		},
		Period: SprintChartPeriod{
			Start: start.Format(time.RFC3339),
			End:   end.Format(time.RFC3339),
		},
		Unit:                             chart.Unit,
		Points:                           chart.Points,
		HistoryAvailable:                 chart.HistoryAvailable,
		IncludesSyntheticStarterActivity: chart.IncludesSyntheticStarterActivity,
		HistoryAvailableFrom:             chart.HistoryAvailableFrom,
		ProjectionUpdatedAt:              chart.ProjectionUpdatedAt,
	}, nil
}
