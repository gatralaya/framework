// Package insights — layanan laporan Lead Time, On-Time Delivery Rate, dan Workload per Assignee.
package insights

import (
	"database/sql"
	"errors"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	framework "github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/tasks"
	"github.com/gatralaya/framework/internal/modules/workspaces"
)

const defaultDeliveryWindowDays = 30

// LeadTimeSummary summarizes lead time (completed_at - created_at) for tasks completed in the period.
type LeadTimeSummary struct {
	SampleCount   int64    `json:"sample_count"`
	MedianSeconds *float64 `json:"median_seconds"`
	P85Seconds    *float64 `json:"p85_seconds"`
}

// OnTimeDeliverySummary summarizes on-time completion for tasks with a due_date completed in the period.
type OnTimeDeliverySummary struct {
	EligibleCount int64    `json:"eligible_count"`
	OnTimeCount   int64    `json:"on_time_count"`
	LateCount     int64    `json:"late_count"`
	OnTimeRatePct *float64 `json:"on_time_rate_pct"`
}

// WorkloadRow summarizes active, overdue, and period-completed tasks for one assignee.
type WorkloadRow struct {
	AssigneeID             string `json:"assignee_id"`
	AssigneeLabel          string `json:"assignee_label"`
	ActiveCount            int64  `json:"active_count"`
	OverdueCount           int64  `json:"overdue_count"`
	CompletedInPeriodCount int64  `json:"completed_in_period_count"`
}

// DeliveryWorkloadReport is the workspace delivery and workload metrics response.
type DeliveryWorkloadReport struct {
	WorkspaceID                      string                `json:"workspace_id"`
	Start                            string                `json:"start"`
	End                              string                `json:"end"`
	LeadTime                         LeadTimeSummary       `json:"lead_time"`
	OnTimeDelivery                   OnTimeDeliverySummary `json:"on_time_delivery"`
	Workload                         []WorkloadRow         `json:"workload"`
	IncludesSyntheticStarterActivity bool                  `json:"includes_synthetic_starter_activity"`
	GeneratedAt                      string                `json:"generated_at"`
}

// DeliveryWorkloadService builds Lead Time, On-Time Delivery Rate, and Workload per Assignee reports.
type DeliveryWorkloadService struct {
	controlDB *sql.DB
	tenants   *framework.TenantDatabaseResolver
	tenantDB  *sql.DB
}

// NewDeliveryWorkloadService creates a DeliveryWorkloadService.
func NewDeliveryWorkloadService(controlDB *sql.DB, tenants *framework.TenantDatabaseResolver) *DeliveryWorkloadService {
	return &DeliveryWorkloadService{controlDB: controlDB, tenants: tenants}
}

// WithTenantDB configures a direct tenant database for focused tests.
func (s *DeliveryWorkloadService) WithTenantDB(db *sql.DB) *DeliveryWorkloadService {
	s.tenantDB = db
	return s
}

// Report computes Lead Time, On-Time Delivery Rate, and Workload per Assignee for a workspace.
func (s *DeliveryWorkloadService) Report(userID, workspaceID, startStr, endStr string) (*DeliveryWorkloadReport, error) {
	if strings.TrimSpace(workspaceID) == "" {
		return nil, workspaces.ErrWorkspaceNotFound
	}
	ownerID, err := workspaces.OwnerIDFromWorkspaceID(workspaceID)
	if err != nil {
		return nil, workspaces.ErrWorkspaceNotFound
	}

	now := time.Now().UTC()
	startDay, endDay, err := resolveUTCDateRange(startStr, endStr, now)
	if err != nil {
		return nil, err
	}

	var tenantHandle *framework.TenantHandle
	var tenantOpenDB *sql.DB
	var tenantStore *collectionstore.Store
	if s.tenantDB != nil {
		tenantOpenDB = s.tenantDB
		tenantStore = collectionstore.New(s.tenantDB)
	} else {
		if s.tenants == nil {
			return nil, errors.New("tenant database resolver unavailable")
		}
		tenantHandle, err = s.tenants.Open(ownerID)
		if err != nil {
			return nil, err
		}
		defer tenantHandle.Release()
		tenantOpenDB = tenantHandle.DB
		tenantStore = tenantHandle.Store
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

	return buildDeliveryWorkloadReport(workspaceID, startDay, endDay, activeTasks, archivedTasks, now), nil
}

func resolveUTCDateRange(startStr, endStr string, now time.Time) (time.Time, time.Time, error) {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	var startDay, endDay time.Time
	var err error

	if strings.TrimSpace(endStr) == "" {
		endDay = today
	} else {
		endDay, err = time.Parse("2006-01-02", strings.TrimSpace(endStr))
		if err != nil {
			return time.Time{}, time.Time{}, errors.New("invalid end date")
		}
		endDay = time.Date(endDay.Year(), endDay.Month(), endDay.Day(), 0, 0, 0, 0, time.UTC)
	}

	if strings.TrimSpace(startStr) == "" {
		startDay = endDay.AddDate(0, 0, -(defaultDeliveryWindowDays - 1))
	} else {
		startDay, err = time.Parse("2006-01-02", strings.TrimSpace(startStr))
		if err != nil {
			return time.Time{}, time.Time{}, errors.New("invalid start date")
		}
		startDay = time.Date(startDay.Year(), startDay.Month(), startDay.Day(), 0, 0, 0, 0, time.UTC)
	}

	if startDay.After(endDay) {
		return time.Time{}, time.Time{}, errors.New("start date must not be after end date")
	}
	return startDay, endDay, nil
}

func buildDeliveryWorkloadReport(
	workspaceID string,
	startDay time.Time,
	endDay time.Time,
	activeTasks []tasks.Task,
	archivedTasks []tasks.Task,
	now time.Time,
) *DeliveryWorkloadReport {
	periodEndInclusive := endDay.Add(24*time.Hour - time.Nanosecond)
	today := time.Date(now.UTC().Year(), now.UTC().Month(), now.UTC().Day(), 0, 0, 0, 0, time.UTC)

	var leadTimes []float64
	var onTime OnTimeDeliverySummary
	var includesSynthetic bool

	workloadMap := make(map[string]*WorkloadRow)
	ensureWorkloadRow := func(t tasks.Task) *WorkloadRow {
		assigneeID := ""
		if t.AssigneeID != nil {
			assigneeID = strings.TrimSpace(*t.AssigneeID)
		}
		row, ok := workloadMap[assigneeID]
		if !ok {
			label := "Unassigned"
			if assigneeID != "" {
				label = assigneeID
				if t.Assignee != nil {
					if email := strings.TrimSpace(t.Assignee.Email); email != "" {
						label = email
					}
				}
			}
			row = &WorkloadRow{
				AssigneeID:    assigneeID,
				AssigneeLabel: label,
			}
			workloadMap[assigneeID] = row
		}
		return row
	}

	processCompleted := func(t tasks.Task) {
		if t.CompletedAt == nil || strings.TrimSpace(*t.CompletedAt) == "" {
			return
		}
		completedAt, ok := parseFlowTimestamp(*t.CompletedAt)
		if !ok {
			return
		}
		completedUTC := completedAt.UTC()
		if completedUTC.Before(startDay) || completedUTC.After(periodEndInclusive) {
			return
		}

		if t.SyntheticStarterActivity {
			includesSynthetic = true
		}

		// Lead Time
		if createdAt, ok := parseFlowTimestamp(t.CreatedAt); ok {
			diff := completedUTC.Sub(createdAt.UTC()).Seconds()
			if diff >= 0 {
				leadTimes = append(leadTimes, diff)
			}
		}

		// On-Time Delivery
		if t.DueDate != nil && strings.TrimSpace(*t.DueDate) != "" {
			if due, ok := parseFlowTimestamp(strings.TrimSpace(*t.DueDate)); ok {
				dueDay := time.Date(due.UTC().Year(), due.UTC().Month(), due.UTC().Day(), 0, 0, 0, 0, time.UTC)
				dueEnd := dueDay.Add(24*time.Hour - time.Nanosecond)
				onTime.EligibleCount++
				if !completedUTC.After(dueEnd) {
					onTime.OnTimeCount++
				} else {
					onTime.LateCount++
				}
			}
		}

		// Completed count in period for assignee
		row := ensureWorkloadRow(t)
		row.CompletedInPeriodCount++
	}

	for _, t := range activeTasks {
		if t.SyntheticStarterActivity {
			includesSynthetic = true
		}
		row := ensureWorkloadRow(t)
		row.ActiveCount++

		isDone := strings.EqualFold(string(t.Status), string(tasks.TaskStatusDone)) ||
			(t.CompletedAt != nil && strings.TrimSpace(*t.CompletedAt) != "")
		if !isDone && t.DueDate != nil && strings.TrimSpace(*t.DueDate) != "" {
			if due, ok := parseFlowTimestamp(strings.TrimSpace(*t.DueDate)); ok {
				dueDay := time.Date(due.UTC().Year(), due.UTC().Month(), due.UTC().Day(), 0, 0, 0, 0, time.UTC)
				if dueDay.Before(today) {
					row.OverdueCount++
				}
			}
		}

		processCompleted(t)
	}

	for _, t := range archivedTasks {
		processCompleted(t)
	}

	var leadSummary LeadTimeSummary
	if len(leadTimes) > 0 {
		sort.Float64s(leadTimes)
		leadSummary.SampleCount = int64(len(leadTimes))
		med := percentileNearestRank(leadTimes, 50)
		p85 := percentileNearestRank(leadTimes, 85)
		leadSummary.MedianSeconds = &med
		leadSummary.P85Seconds = &p85
	}

	if onTime.EligibleCount > 0 {
		pct := (float64(onTime.OnTimeCount) / float64(onTime.EligibleCount)) * 100
		onTime.OnTimeRatePct = &pct
	}

	workload := make([]WorkloadRow, 0, len(workloadMap))
	for _, row := range workloadMap {
		if row.ActiveCount > 0 || row.CompletedInPeriodCount > 0 {
			workload = append(workload, *row)
		}
	}
	sort.Slice(workload, func(i, j int) bool {
		if workload[i].ActiveCount != workload[j].ActiveCount {
			return workload[i].ActiveCount > workload[j].ActiveCount
		}
		if workload[i].CompletedInPeriodCount != workload[j].CompletedInPeriodCount {
			return workload[i].CompletedInPeriodCount > workload[j].CompletedInPeriodCount
		}
		return workload[i].AssigneeLabel < workload[j].AssigneeLabel
	})

	return &DeliveryWorkloadReport{
		WorkspaceID:                      workspaceID,
		Start:                            startDay.Format("2006-01-02"),
		End:                              endDay.Format("2006-01-02"),
		LeadTime:                         leadSummary,
		OnTimeDelivery:                   onTime,
		Workload:                         workload,
		IncludesSyntheticStarterActivity: includesSynthetic,
		GeneratedAt:                      now.UTC().Format(time.RFC3339),
	}
}

func percentileNearestRank(sorted []float64, pct float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if len(sorted) == 1 {
		return sorted[0]
	}
	rank := int(math.Ceil((pct / 100.0) * float64(len(sorted))))
	if rank < 1 {
		rank = 1
	}
	if rank > len(sorted) {
		rank = len(sorted)
	}
	return sorted[rank-1]
}
