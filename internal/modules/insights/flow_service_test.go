package insights

import (
	"testing"
	"time"

	"github.com/gatralaya/framework/internal/modules/tasks"
)

func strPtr(s string) *string { return &s }

func TestBuildFlowReport(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC) // Saturday, week of 2026-12-14..2026-12-20
	allTasks := []tasks.Task{
		{
			ID:          "t1",
			CreatedAt:   "2026-12-15T10:00:00Z", // current week (index 3)
			CompletedAt: strPtr("2026-12-16T15:00:00Z"),
		},
		{
			ID:        "t2",
			CreatedAt: "2026-12-08T09:00:00Z", // previous week (index 2)
		},
		{
			ID:                       "t3",
			CreatedAt:                "2026-11-01T00:00:00Z",         // outside 4-week window
			CompletedAt:              strPtr("2026-12-09T11:00:00Z"), // index 2
			SyntheticStarterActivity: true,
		},
	}

	report := buildFlowReport("ws-1", 4, allTasks, now)
	if report.WorkspaceID != "ws-1" {
		t.Fatalf("expected workspace_id ws-1, got %s", report.WorkspaceID)
	}
	if len(report.Buckets) != 4 {
		t.Fatalf("expected 4 buckets, got %d", len(report.Buckets))
	}
	if !report.IncludesSyntheticStarterActivity {
		t.Fatalf("expected IncludesSyntheticStarterActivity=true")
	}
	if report.Summary.TotalCreated != 2 {
		t.Fatalf("expected TotalCreated=2, got %d", report.Summary.TotalCreated)
	}
	if report.Summary.TotalResolved != 2 {
		t.Fatalf("expected TotalResolved=2, got %d", report.Summary.TotalResolved)
	}
	if report.Summary.NetBacklogChange != 0 {
		t.Fatalf("expected NetBacklogChange=0, got %d", report.Summary.NetBacklogChange)
	}
	if report.Summary.AverageWeeklyThroughput != 0.5 {
		t.Fatalf("expected AverageWeeklyThroughput=0.5, got %v", report.Summary.AverageWeeklyThroughput)
	}
	if report.Buckets[2].CreatedCount != 1 || report.Buckets[2].ResolvedCount != 1 {
		t.Fatalf("unexpected bucket[2]: %+v", report.Buckets[2])
	}
	if report.Buckets[3].CreatedCount != 1 || report.Buckets[3].ResolvedCount != 1 {
		t.Fatalf("unexpected bucket[3]: %+v", report.Buckets[3])
	}
}
