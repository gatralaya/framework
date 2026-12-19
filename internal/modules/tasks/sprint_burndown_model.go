// Package tasks — model dan proyeksi chart burndown sprint harian.
package tasks

import (
	"errors"
	"sort"
	"time"
)

// MaxSprintBurndownPeriodDays is the largest supported inclusive date range.
const MaxSprintBurndownPeriodDays = 366

// SprintBurndownEvent records a task scope or completion transition.
type SprintBurndownEvent struct {
	ID                       string  `json:"id"`
	WorkspaceID              string  `json:"workspace_id"`
	TaskID                   string  `json:"task_id"`
	BeforeSprintID           *string `json:"before_sprint_id"`
	BeforeIsDone             bool    `json:"before_is_done"`
	AfterSprintID            *string `json:"after_sprint_id"`
	AfterIsDone              bool    `json:"after_is_done"`
	Deleted                  bool    `json:"deleted,omitempty"`
	SyntheticStarterActivity bool    `json:"synthetic_starter_activity,omitempty"`
	ChangedAt                string  `json:"changed_at"`
	ProcessedAt              *string `json:"processed_at,omitempty"`
}

// SprintBurndownTaskState stores the latest projected sprint membership of one task.
type SprintBurndownTaskState struct {
	WorkspaceID              string  `json:"workspace_id"`
	TaskID                   string  `json:"task_id"`
	SprintID                 *string `json:"sprint_id"`
	IsDone                   bool    `json:"is_done"`
	SyntheticStarterActivity bool    `json:"synthetic_starter_activity,omitempty"`
	LastChangedAt            string  `json:"last_changed_at"`
}

// SprintBurndownDailyProjection stores end-of-day scope and completion counts.
type SprintBurndownDailyProjection struct {
	WorkspaceID         string                              `json:"workspace_id"`
	SprintID            string                              `json:"sprint_id"`
	BucketDate          string                              `json:"bucket_date"`
	TotalScope          int64                               `json:"total_scope"`
	Completed           int64                               `json:"completed"`
	SyntheticTotalScope int64                               `json:"synthetic_total_scope,omitempty"`
	SyntheticCompleted  int64                               `json:"synthetic_completed,omitempty"`
	SyntheticEventCount int64                               `json:"synthetic_event_count,omitempty"`
	ScopeTaskIDs        []string                            `json:"scope_task_ids,omitempty"`
	TaskStates          []SprintBurndownTaskStateProjection `json:"task_states,omitempty"`
	TaskStateAvailable  bool                                `json:"task_state_available,omitempty"`
	ScopeAdditions      int64                               `json:"scope_additions,omitempty"`
	ScopeRemovals       int64                               `json:"scope_removals,omitempty"`
	UpdatedAt           string                              `json:"updated_at"`
}

// SprintBurndownTaskStateProjection records one internal task completion state for metric boundaries.
type SprintBurndownTaskStateProjection struct {
	TaskID  string `json:"task_id"`
	IsDone  bool   `json:"is_done"`
	Deleted bool   `json:"deleted,omitempty"`
}

// SprintBurndownProjection records history availability and projection freshness.
type SprintBurndownProjection struct {
	WorkspaceID          string `json:"workspace_id"`
	SprintID             string `json:"sprint_id"`
	HistoryAvailableFrom string `json:"history_available_from"`
	LastEventChangedAt   string `json:"last_event_changed_at"`
	LastProcessedAt      string `json:"last_processed_at"`
	LastUpdatedAt        string `json:"last_updated_at"`
	PendingEvents        bool   `json:"-"`
}

// SprintBurndownMetricsProjection contains indexed boundary and interval data for sprint completion metrics.
// Task IDs remain internal projection data and are never returned by report API aggregates.
type SprintBurndownMetricsProjection struct {
	HistoryAvailable      bool
	HistoryAvailableFrom  *string
	ProjectionUpdatedAt   *string
	InitialScopeAvailable bool
	InitialScopeTaskIDs   []string
	EndTaskStates         map[string]SprintBurndownTaskEndState
	ScopeAdditions        *int64
	ScopeRemovals         *int64
}

// SprintBurndownTaskEndState distinguishes deleted tasks from normally unfinished tasks.
type SprintBurndownTaskEndState struct {
	IsDone  bool
	Deleted bool
}

// SprintBurndownPoint contains daily metrics, or null values before chart history.
type SprintBurndownPoint struct {
	BucketDate string `json:"bucket_date"`
	Remaining  *int64 `json:"remaining"`
	Completed  *int64 `json:"completed"`
	TotalScope *int64 `json:"total_scope"`
}

// SprintBurndownReport contains the projected daily chart data for one sprint.
type SprintBurndownReport struct {
	Unit                             string                `json:"unit"`
	Points                           []SprintBurndownPoint `json:"points"`
	HistoryAvailable                 bool                  `json:"history_available"`
	IncludesSyntheticStarterActivity bool                  `json:"includes_synthetic_starter_activity"`
	HistoryAvailableFrom             *string               `json:"history_available_from"`
	ProjectionUpdatedAt              *string               `json:"projection_updated_at"`
}

// BuildSprintBurndownPoints fills daily points from indexed snapshots and marks pre-history days unavailable.
func BuildSprintBurndownPoints(
	startDate, endDate, historyAvailableFrom string,
	snapshots []SprintBurndownDailyProjection,
) ([]SprintBurndownPoint, error) {
	start, err := time.Parse(time.DateOnly, startDate)
	if err != nil {
		return nil, ErrInvalidSprintBurndownPeriod
	}
	end, err := time.Parse(time.DateOnly, endDate)
	if err != nil || end.Before(start) || end.Sub(start)/(24*time.Hour)+1 > MaxSprintBurndownPeriodDays {
		return nil, ErrInvalidSprintBurndownPeriod
	}

	var historyStart time.Time
	if historyAvailableFrom != "" {
		historyStart, err = time.Parse(time.DateOnly, historyAvailableFrom)
		if err != nil {
			return nil, ErrInvalidSprintBurndownPeriod
		}
	}
	ordered := append([]SprintBurndownDailyProjection(nil), snapshots...)
	sort.Slice(ordered, func(i, j int) bool {
		return ordered[i].BucketDate < ordered[j].BucketDate
	})
	for i := range ordered {
		if _, err := time.Parse(time.DateOnly, ordered[i].BucketDate); err != nil {
			return nil, ErrInvalidSprintBurndownPeriod
		}
		if ordered[i].TotalScope < 0 || ordered[i].Completed < 0 ||
			ordered[i].Completed > ordered[i].TotalScope {
			return nil, errors.New("invalid sprint burndown projection")
		}
	}

	points := make([]SprintBurndownPoint, 0, int(end.Sub(start)/(24*time.Hour))+1)
	snapshotIndex := 0
	var latest *SprintBurndownDailyProjection
	for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
		date := day.Format(time.DateOnly)
		for snapshotIndex < len(ordered) && ordered[snapshotIndex].BucketDate <= date {
			latest = &ordered[snapshotIndex]
			snapshotIndex++
		}
		point := SprintBurndownPoint{BucketDate: date}
		if historyAvailableFrom != "" && !day.Before(historyStart) {
			if latest == nil {
				return nil, errors.New("sprint burndown projection is incomplete")
			}
			total := latest.TotalScope
			completed := latest.Completed
			remaining := total - completed
			point.TotalScope = &total
			point.Completed = &completed
			point.Remaining = &remaining
		}
		points = append(points, point)
	}
	return points, nil
}

func sprintBurndownIncludesSyntheticStarterActivity(
	startDate, endDate string,
	snapshots []SprintBurndownDailyProjection,
) bool {
	start, startErr := time.Parse(time.DateOnly, startDate)
	end, endErr := time.Parse(time.DateOnly, endDate)
	if startErr != nil || endErr != nil {
		return false
	}

	for i := range snapshots {
		bucket, err := time.Parse(time.DateOnly, snapshots[i].BucketDate)
		if err == nil && !bucket.Before(start) && !bucket.After(end) &&
			snapshots[i].SyntheticEventCount > 0 {
			return true
		}
	}
	return false
}
