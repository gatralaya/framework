package insights

import (
	"database/sql"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	framework "github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/tasks"
	"github.com/gatralaya/framework/internal/modules/workspaces"
)

const (
	defaultStaleDays = 7
	maxStaleDays     = 90
	maxStaleTasks    = 10
)

// StaleTaskItem represents an active non-done task that has exceeded the stale threshold.
type StaleTaskItem struct {
	TaskID        string `json:"task_id"`
	Title         string `json:"title"`
	Status        string `json:"status"`
	AssigneeLabel string `json:"assignee_label"`
	AgeSeconds    int64  `json:"age_seconds"`
	UpdatedAt     string `json:"updated_at"`
}

// AgingWIPReport is the workspace Aging WIP & Stale Tasks response.
type AgingWIPReport struct {
	WorkspaceID                      string          `json:"workspace_id"`
	StaleDays                        int             `json:"stale_days"`
	ActiveWIPCount                   int             `json:"active_wip_count"`
	MedianAgeSeconds                 *int64          `json:"median_age_seconds"`
	MaxAgeSeconds                    *int64          `json:"max_age_seconds"`
	StaleCount                       int             `json:"stale_count"`
	StaleRatePct                     *float64        `json:"stale_rate_pct"`
	IncludesSyntheticStarterActivity bool            `json:"includes_synthetic_starter_activity"`
	StaleTasks                       []StaleTaskItem `json:"stale_tasks"`
}

// AgingWIPService builds Aging WIP and Stale Tasks reports for a workspace.
type AgingWIPService struct {
	controlDB *sql.DB
	tenants   *framework.TenantDatabaseResolver
	tenantDB  *sql.DB
}

// NewAgingWIPService creates an AgingWIPService.
func NewAgingWIPService(controlDB *sql.DB, tenants *framework.TenantDatabaseResolver) *AgingWIPService {
	return &AgingWIPService{controlDB: controlDB, tenants: tenants}
}

// WithTenantDB configures a direct tenant database for focused tests.
func (s *AgingWIPService) WithTenantDB(db *sql.DB) *AgingWIPService {
	s.tenantDB = db
	return s
}

// Report computes Aging WIP and Stale Tasks for a workspace.
func (s *AgingWIPService) Report(userID, workspaceID string, staleDays int) (*AgingWIPReport, error) {
	if strings.TrimSpace(workspaceID) == "" {
		return nil, workspaces.ErrWorkspaceNotFound
	}
	ownerID, err := workspaces.OwnerIDFromWorkspaceID(workspaceID)
	if err != nil {
		return nil, workspaces.ErrWorkspaceNotFound
	}
	if staleDays <= 0 {
		staleDays = defaultStaleDays
	} else if staleDays > maxStaleDays {
		staleDays = maxStaleDays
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

	return buildAgingWIPReport(workspaceID, staleDays, activeTasks, time.Now().UTC()), nil
}

func buildAgingWIPReport(workspaceID string, staleDays int, activeTasks []tasks.Task, now time.Time) *AgingWIPReport {
	if staleDays <= 0 {
		staleDays = defaultStaleDays
	} else if staleDays > maxStaleDays {
		staleDays = maxStaleDays
	}
	staleThresholdSec := int64(staleDays) * 86400

	var ages []int64
	staleTasks := make([]StaleTaskItem, 0)
	includesSynthetic := false

	for _, t := range activeTasks {
		if strings.EqualFold(string(t.Status), "done") {
			continue
		}
		if t.SyntheticStarterActivity {
			includesSynthetic = true
		}

		refStr := strings.TrimSpace(t.UpdatedAt)
		if refStr == "" {
			refStr = strings.TrimSpace(t.CreatedAt)
		}
		refTime, ok := parseFlowTimestamp(refStr)
		if !ok {
			continue
		}

		ageSec := int64(now.Sub(refTime).Seconds())
		if ageSec < 0 {
			ageSec = 0
		}
		ages = append(ages, ageSec)

		if ageSec >= staleThresholdSec {
			label := "Unassigned"
			if t.AssigneeID != nil && strings.TrimSpace(*t.AssigneeID) != "" {
				if t.Assignee != nil && strings.TrimSpace(t.Assignee.Email) != "" {
					label = strings.TrimSpace(t.Assignee.Email)
				} else {
					label = strings.TrimSpace(*t.AssigneeID)
				}
			}
			staleTasks = append(staleTasks, StaleTaskItem{
				TaskID:        t.ID,
				Title:         t.Title,
				Status:        string(t.Status),
				AssigneeLabel: label,
				AgeSeconds:    ageSec,
				UpdatedAt:     refTime.UTC().Format(time.RFC3339),
			})
		}
	}

	sort.Slice(staleTasks, func(i, j int) bool {
		if staleTasks[i].AgeSeconds != staleTasks[j].AgeSeconds {
			return staleTasks[i].AgeSeconds > staleTasks[j].AgeSeconds
		}
		return staleTasks[i].TaskID < staleTasks[j].TaskID
	})

	staleCount := len(staleTasks)
	if len(staleTasks) > maxStaleTasks {
		staleTasks = staleTasks[:maxStaleTasks]
	}

	activeWIPCount := len(ages)
	var medianAge *int64
	var maxAge *int64
	var staleRatePct *float64

	if activeWIPCount > 0 {
		sort.Slice(ages, func(i, j int) bool { return ages[i] < ages[j] })
		med := ages[(len(ages)-1)/2]
		mx := ages[len(ages)-1]
		rate := float64(staleCount) / float64(activeWIPCount) * 100
		medianAge = &med
		maxAge = &mx
		staleRatePct = &rate
	}

	return &AgingWIPReport{
		WorkspaceID:                      workspaceID,
		StaleDays:                        staleDays,
		ActiveWIPCount:                   activeWIPCount,
		MedianAgeSeconds:                 medianAge,
		MaxAgeSeconds:                    maxAge,
		StaleCount:                       staleCount,
		StaleRatePct:                     staleRatePct,
		IncludesSyntheticStarterActivity: includesSynthetic,
		StaleTasks:                       staleTasks,
	}
}
