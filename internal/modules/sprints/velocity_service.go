// Package insights — kontrak laporan velocity per sprint.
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

// VelocitySprint identifies a sprint in a velocity report.
type VelocitySprint struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	StartDate *string `json:"start_date"`
	EndDate   *string `json:"end_date"`
}

// VelocityPoint contains one sprint velocity sample.
type VelocityPoint struct {
	Sprint               VelocitySprint `json:"sprint"`
	ReferenceDate        string         `json:"reference_date"`
	Velocity             *int64         `json:"velocity"`
	HistoryAvailable     bool           `json:"history_available"`
	HistoryAvailableFrom *string        `json:"history_available_from"`
	ProjectionUpdatedAt  *string        `json:"projection_updated_at"`
	ProjectionDelayed    bool           `json:"projection_delayed"`
}

// VelocityReport is the workspace sprint velocity response.
type VelocityReport struct {
	WorkspaceID                      string          `json:"workspace_id"`
	Unit                             string          `json:"unit"`
	Points                           []VelocityPoint `json:"points"`
	IncludesSyntheticStarterActivity bool            `json:"includes_synthetic_starter_activity"`
	GeneratedAt                      string          `json:"generated_at"`
}

// VelocityService builds velocity reports from sprint chart projections.
type VelocityService struct {
	controlDB *sql.DB
	tenants   *framework.TenantDatabaseResolver
	tenantDB  *sql.DB
}

// NewVelocityService creates a velocity report service.
func NewVelocityService(controlDB *sql.DB, tenants *framework.TenantDatabaseResolver) *VelocityService {
	return &VelocityService{controlDB: controlDB, tenants: tenants}
}

// WithTenantDB configures a direct tenant database for focused tests.
func (s *VelocityService) WithTenantDB(db *sql.DB) *VelocityService {
	s.tenantDB = db
	return s
}

// Report returns authorized sprint velocity for a workspace.
func (s *VelocityService) Report(userID, workspaceID string) (*VelocityReport, error) {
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
	points := make([]VelocityPoint, 0, len(sprintItems))
	includesSyntheticStarterActivity := false
	referenceDates := make(map[string]string, len(sprintItems))
	for i := range sprintItems {
		sprint := sprintItems[i]
		referenceDate := today
		if sprint.EndDate != nil {
			if end, err := time.Parse(time.DateOnly, *sprint.EndDate); err == nil {
				referenceDate = end.Format(time.DateOnly)
			}
		}
		referenceDates[sprint.ID] = referenceDate
	}
	todayDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	batchReferenceDates := make(map[string]string, len(referenceDates))
	for sprintID, referenceDate := range referenceDates {
		reference, err := time.Parse(time.DateOnly, referenceDate)
		if err == nil && !reference.After(todayDate) {
			batchReferenceDates[sprintID] = referenceDate
		}
	}
	projections, daily, err := taskRepo.SprintBurndownVelocityData(workspaceID, batchReferenceDates)
	if err != nil {
		return nil, err
	}

	for i := range sprintItems {
		sprint := sprintItems[i]
		referenceDate := referenceDates[sprint.ID]
		projection := projections[sprint.ID]
		point := VelocityPoint{
			Sprint: VelocitySprint{
				ID: sprint.ID, Name: sprint.Name, StartDate: sprint.StartDate, EndDate: sprint.EndDate,
			},
			ReferenceDate:     referenceDate,
			Velocity:          nil,
			HistoryAvailable:  false,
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
		if parseErr == nil && reference.After(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)) {
			points = append(points, point)
			continue
		}
		if projection != nil && strings.TrimSpace(projection.HistoryAvailableFrom) != "" {
			historyStart, historyErr := time.Parse(time.DateOnly, projection.HistoryAvailableFrom)
			if historyErr == nil {
				historyStartRFC3339 := historyStart.Format(time.RFC3339)
				if !reference.Before(historyStart) {
					if snapshot := daily[sprint.ID]; snapshot != nil {
						point.HistoryAvailable = true
						point.HistoryAvailableFrom = &historyStartRFC3339
						velocity := snapshot.Completed
						point.Velocity = &velocity
						if snapshot.SyntheticCompleted > 0 {
							includesSyntheticStarterActivity = true
						}
					}
				}
			}
		}
		points = append(points, point)
	}

	return &VelocityReport{
		WorkspaceID:                      workspaceID,
		Unit:                             "tasks",
		Points:                           points,
		IncludesSyntheticStarterActivity: includesSyntheticStarterActivity,
		GeneratedAt:                      now.Format(time.RFC3339),
	}, nil
}

func projectionDelayed(projection *tasks.SprintBurndownProjection) bool {
	if projection == nil {
		return true
	}
	if projection.PendingEvents {
		return true
	}
	if strings.TrimSpace(projection.LastEventChangedAt) == "" ||
		strings.TrimSpace(projection.LastProcessedAt) == "" ||
		strings.TrimSpace(projection.LastUpdatedAt) == "" {
		return true
	}
	event, eventErr := time.Parse(time.RFC3339Nano, projection.LastEventChangedAt)
	processed, processedErr := time.Parse(time.RFC3339Nano, projection.LastProcessedAt)
	if eventErr != nil || processedErr != nil {
		return true
	}
	return event.After(processed)
}
