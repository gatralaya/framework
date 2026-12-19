package insights

import (
	"testing"
	"time"

	"github.com/gatralaya/framework/internal/modules/tasks"
)

func TestBuildAgingWIPReport_Empty(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	report := buildAgingWIPReport("ws-1", 7, nil, now)
	if report.ActiveWIPCount != 0 {
		t.Fatalf("expected 0 active wip, got %d", report.ActiveWIPCount)
	}
	if report.MedianAgeSeconds != nil || report.MaxAgeSeconds != nil || report.StaleRatePct != nil {
		t.Fatalf("expected nil metrics when empty, got median=%v max=%v rate=%v", report.MedianAgeSeconds, report.MaxAgeSeconds, report.StaleRatePct)
	}
	if len(report.StaleTasks) != 0 {
		t.Fatalf("expected 0 stale tasks, got %d", len(report.StaleTasks))
	}
}

func TestBuildAgingWIPReport_StaleAndMedian(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	assignee := "u-1"
	active := []tasks.Task{
		{
			ID:        "t-done",
			Title:     "Already done",
			Status:    "done",
			UpdatedAt: now.Add(-20 * 24 * time.Hour).Format(time.RFC3339),
		},
		{
			ID:         "t-stale-1",
			Title:      "Oldest task",
			Status:     "in_progress",
			AssigneeID: &assignee,
			Assignee:   &tasks.UserRef{ID: assignee, Email: "budi@example.com"},
			UpdatedAt:  now.Add(-14 * 24 * time.Hour).Format(time.RFC3339),
		},
		{
			ID:        "t-stale-2",
			Title:     "Second stale",
			Status:    "todo",
			UpdatedAt: now.Add(-8 * 24 * time.Hour).Format(time.RFC3339),
		},
		{
			ID:                       "t-fresh",
			Title:                    "Fresh task",
			Status:                   "in_progress",
			UpdatedAt:                now.Add(-2 * 24 * time.Hour).Format(time.RFC3339),
			SyntheticStarterActivity: true,
		},
	}

	report := buildAgingWIPReport("ws-1", 7, active, now)
	if report.ActiveWIPCount != 3 {
		t.Fatalf("expected 3 active wip, got %d", report.ActiveWIPCount)
	}
	if report.StaleCount != 2 {
		t.Fatalf("expected 2 stale tasks, got %d", report.StaleCount)
	}
	if report.MedianAgeSeconds == nil || *report.MedianAgeSeconds != 8*86400 {
		t.Fatalf("expected median 8d (%d), got %v", 8*86400, report.MedianAgeSeconds)
	}
	if report.MaxAgeSeconds == nil || *report.MaxAgeSeconds != 14*86400 {
		t.Fatalf("expected max 14d (%d), got %v", 14*86400, report.MaxAgeSeconds)
	}
	if !report.IncludesSyntheticStarterActivity {
		t.Fatalf("expected IncludesSyntheticStarterActivity=true")
	}
	if len(report.StaleTasks) != 2 || report.StaleTasks[0].TaskID != "t-stale-1" || report.StaleTasks[0].AssigneeLabel != "budi@example.com" {
		t.Fatalf("unexpected stale tasks order/content: %+v", report.StaleTasks)
	}
}
