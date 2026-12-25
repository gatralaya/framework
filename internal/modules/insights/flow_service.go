// Package insights — kontrak laporan flow (Created vs. Resolved & Throughput).
package insights

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	framework "github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/tasks"
	"github.com/gatralaya/framework/internal/modules/workspaces"
)

const defaultFlowWeeks = 8
const maxFlowWeeks = 52

// FlowBucket represents one weekly Created vs. Resolved & Throughput sample.
type FlowBucket struct {
	PeriodStart   string `json:"period_start"`
	PeriodEnd     string `json:"period_end"`
	CreatedCount  int64  `json:"created_count"`
	ResolvedCount int64  `json:"resolved_count"`
}

// FlowSummary summarizes Created vs. Resolved and Throughput over the window.
type FlowSummary struct {
	TotalCreated            int64   `json:"total_created"`
	TotalResolved           int64   `json:"total_resolved"`
	NetBacklogChange        int64   `json:"net_backlog_change"`
	AverageWeeklyThroughput float64 `json:"average_weekly_throughput"`
}

// FlowReport is the workspace flow metrics response.
type FlowReport struct {
	WorkspaceID                      string       `json:"workspace_id"`
	Weeks                            int          `json:"weeks"`
	Buckets                          []FlowBucket `json:"buckets"`
	Summary                          FlowSummary  `json:"summary"`
	IncludesSyntheticStarterActivity bool         `json:"includes_synthetic_starter_activity"`
	GeneratedAt                      string       `json:"generated_at"`
}

// FlowService builds Created vs. Resolved and Throughput reports.
type FlowService struct {
	controlDB *sql.DB
	tenants   *framework.TenantDatabaseResolver
	tenantDB  *sql.DB
}

// NewFlowService creates a FlowService.
func NewFlowService(controlDB *sql.DB, tenants *framework.TenantDatabaseResolver) *FlowService {
	return &FlowService{controlDB: controlDB, tenants: tenants}
}

// WithTenantDB configures a direct tenant database for focused tests.
func (s *FlowService) WithTenantDB(db *sql.DB) *FlowService {
	s.tenantDB = db
	return s
}

// Report computes weekly Created vs. Resolved and Throughput for a workspace.
func (s *FlowService) Report(userID, workspaceID string, weeks int) (*FlowReport, error) {
	if weeks <= 0 {
		weeks = defaultFlowWeeks
	}
	if weeks > maxFlowWeeks {
		weeks = maxFlowWeeks
	}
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
		tenantStore = collectionstore.New(s.tenantDB)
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

	workspaceRepo := workspaces.NewRepository(tenantOpenDB).WithStore(tenantStore).WithUserDB(s.controlDB)
	if err := workspaceRepo.EnsureCollections(); err != nil {
		return nil, err
	}
	if _, err := workspaces.NewService(workspaceRepo).GetWorkspace(userID, workspaceID); err != nil {
		return nil, err
	}

	taskRepo := tasks.NewRepository(tenantOpenDB).WithStore(tenantStore).WithUserDB(s.controlDB)
	if err := taskRepo.EnsureCollections(); err != nil {
		return nil, err
	}
	activeTasks, err := taskRepo.ListWorkspaceTasks(workspaceID)
	if err != nil {
		return nil, err
	}
	archivedTasks, err := taskRepo.ListWorkspaceArchivedTasks(workspaceID)
	if err != nil {
		return nil, err
	}
	allTasks := make([]tasks.Task, 0, len(activeTasks)+len(archivedTasks))
	allTasks = append(allTasks, activeTasks...)
	allTasks = append(allTasks, archivedTasks...)

	now := time.Now().UTC()
	return buildFlowReport(workspaceID, weeks, allTasks, now), nil
}

func buildFlowReport(workspaceID string, weeks int, allTasks []tasks.Task, now time.Time) *FlowReport {
	// Align buckets to Monday-Sunday UTC weeks ending with the current week.
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	offsetFromMonday := (int(today.Weekday()) + 6) % 7
	currentWeekStart := today.AddDate(0, 0, -offsetFromMonday)
	firstWeekStart := currentWeekStart.AddDate(0, 0, -(weeks-1)*7)

	buckets := make([]FlowBucket, weeks)
	for i := 0; i < weeks; i++ {
		start := firstWeekStart.AddDate(0, 0, i*7)
		end := start.AddDate(0, 0, 6)
		buckets[i] = FlowBucket{
			PeriodStart: start.Format("2006-01-02"),
			PeriodEnd:   end.Format("2006-01-02"),
		}
	}

	var summary FlowSummary
	var includesSynthetic bool

	for _, task := range allTasks {
		if task.SyntheticStarterActivity {
			includesSynthetic = true
		}
		if createdAt, ok := parseFlowTimestamp(task.CreatedAt); ok {
			if idx := weekBucketIndex(createdAt, firstWeekStart, weeks); idx >= 0 {
				buckets[idx].CreatedCount++
				summary.TotalCreated++
			}
		}
		if task.CompletedAt != nil && *task.CompletedAt != "" {
			if completedAt, ok := parseFlowTimestamp(*task.CompletedAt); ok {
				if idx := weekBucketIndex(completedAt, firstWeekStart, weeks); idx >= 0 {
					buckets[idx].ResolvedCount++
					summary.TotalResolved++
				}
			}
		}
	}

	summary.NetBacklogChange = summary.TotalCreated - summary.TotalResolved
	if weeks > 0 {
		summary.AverageWeeklyThroughput = float64(summary.TotalResolved) / float64(weeks)
	}

	return &FlowReport{
		WorkspaceID:                      workspaceID,
		Weeks:                            weeks,
		Buckets:                          buckets,
		Summary:                          summary,
		IncludesSyntheticStarterActivity: includesSynthetic,
		GeneratedAt:                      now.Format(time.RFC3339),
	}
}

func weekBucketIndex(ts time.Time, firstWeekStart time.Time, weeks int) int {
	day := time.Date(ts.UTC().Year(), ts.UTC().Month(), ts.UTC().Day(), 0, 0, 0, 0, time.UTC)
	diffDays := int(day.Sub(firstWeekStart).Hours() / 24)
	if diffDays < 0 {
		return -1
	}
	idx := diffDays / 7
	if idx >= weeks {
		return -1
	}
	return idx
}

func parseFlowTimestamp(raw string) (time.Time, bool) {
	if raw == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t, true
	}
	if t, err := time.Parse("2006-01-02", raw); err == nil {
		return t, true
	}
	return time.Time{}, false
}
