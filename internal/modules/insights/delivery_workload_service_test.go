package insights

import (
	"testing"
	"time"

	"github.com/gatralaya/framework/internal/modules/tasks"
)

func TestBuildDeliveryWorkloadReport_Empty(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)

	report := buildDeliveryWorkloadReport("ws-1", start, end, nil, nil, now)

	if report.LeadTime.SampleCount != 0 || report.LeadTime.MedianSeconds != nil || report.LeadTime.P85Seconds != nil {
		t.Fatalf("expected empty lead time, got %+v", report.LeadTime)
	}
	if report.OnTimeDelivery.EligibleCount != 0 || report.OnTimeDelivery.OnTimeRatePct != nil {
		t.Fatalf("expected empty on-time delivery, got %+v", report.OnTimeDelivery)
	}
	if len(report.Workload) != 0 {
		t.Fatalf("expected empty workload, got %+v", report.Workload)
	}
	if report.IncludesSyntheticStarterActivity {
		t.Fatalf("expected includes_synthetic_starter_activity to be false")
	}
}

func TestBuildDeliveryWorkloadReport_MetricsAndWorkload(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)

	active := []tasks.Task{
		{
			ID:          "t1",
			Status:      tasks.TaskStatusDone,
			AssigneeID:  strPtr("u1"),
			Assignee:    &tasks.UserRef{ID: "u1", Email: "alice@example.com"},
			CreatedAt:   "2026-12-01T00:00:00Z",
			CompletedAt: strPtr("2026-12-03T00:00:00Z"), // 2 days = 172800s
			DueDate:     strPtr("2026-12-03"),           // on time
		},
		{
			ID:          "t2",
			Status:      tasks.TaskStatusDone,
			AssigneeID:  strPtr("u1"),
			Assignee:    &tasks.UserRef{ID: "u1", Email: "alice@example.com"},
			CreatedAt:   "2026-12-02T00:00:00Z",
			CompletedAt: strPtr("2026-12-06T00:00:00Z"), // 4 days = 345600s
			DueDate:     strPtr("2026-12-05"),           // late
		},
		{
			ID:         "t3",
			Status:     tasks.TaskStatusInProgress,
			AssigneeID: strPtr("u1"),
			Assignee:   &tasks.UserRef{ID: "u1", Email: "alice@example.com"},
			CreatedAt:  "2026-12-10T00:00:00Z",
			DueDate:    strPtr("2026-12-15"), // overdue
		},
		{
			ID:                       "t4",
			Status:                   tasks.TaskStatusTodo,
			CreatedAt:                "2026-12-12T00:00:00Z",
			SyntheticStarterActivity: true,
		},
		{
			// Invalid negative lead time should be ignored from lead time sample
			ID:          "t5",
			Status:      tasks.TaskStatusDone,
			AssigneeID:  strPtr("u2"),
			Assignee:    &tasks.UserRef{ID: "u2", Email: "bob@example.com"},
			CreatedAt:   "2026-12-10T00:00:00Z",
			CompletedAt: strPtr("2026-12-09T00:00:00Z"),
		},
	}

	report := buildDeliveryWorkloadReport("ws-1", start, end, active, nil, now)

	if report.LeadTime.SampleCount != 2 {
		t.Fatalf("expected 2 valid lead time samples, got %d", report.LeadTime.SampleCount)
	}
	if report.LeadTime.MedianSeconds == nil || *report.LeadTime.MedianSeconds != 172800 {
		t.Fatalf("expected median 172800, got %v", report.LeadTime.MedianSeconds)
	}
	if report.LeadTime.P85Seconds == nil || *report.LeadTime.P85Seconds != 345600 {
		t.Fatalf("expected p85 345600, got %v", report.LeadTime.P85Seconds)
	}

	if report.OnTimeDelivery.EligibleCount != 2 || report.OnTimeDelivery.OnTimeCount != 1 || report.OnTimeDelivery.LateCount != 1 {
		t.Fatalf("unexpected on-time counts: %+v", report.OnTimeDelivery)
	}
	if report.OnTimeDelivery.OnTimeRatePct == nil || *report.OnTimeDelivery.OnTimeRatePct != 50 {
		t.Fatalf("expected on-time rate 50, got %v", report.OnTimeDelivery.OnTimeRatePct)
	}

	if len(report.Workload) != 3 {
		t.Fatalf("expected 3 workload rows, got %d", len(report.Workload))
	}
	// Sorted by ActiveCount desc: Alice (3), then Bob (1) / Unassigned (1)
	if report.Workload[0].AssigneeLabel != "alice@example.com" || report.Workload[0].ActiveCount != 3 || report.Workload[0].OverdueCount != 1 || report.Workload[0].CompletedInPeriodCount != 2 {
		t.Fatalf("unexpected Alice row: %+v", report.Workload[0])
	}
	if !report.IncludesSyntheticStarterActivity {
		t.Fatalf("expected includes_synthetic_starter_activity to be true")
	}
}
