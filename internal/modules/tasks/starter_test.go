package tasks

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSeedStarterTasks(t *testing.T) {
	db := testDB(t)
	sprintID := "starter-sprint"
	if err := SeedStarterTasks(db, "new-user", "en", Now(), sprintID); err != nil {
		t.Fatal(err)
	}
	if err := SeedStarterTasks(db, "new-user", "en", Now(), sprintID); err != nil {
		t.Fatal(err)
	}
	processed, err := ProcessStatusOutboxBatch(context.Background(), db, 50)
	if err != nil {
		t.Fatal(err)
	}
	if processed != 0 {
		t.Fatalf("regular starter seed produced %d status events; want none", processed)
	}

	items, err := NewRepository(db).ListTasks("new-user")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 20 {
		t.Fatalf("seeded active tasks = %d; want 20", len(items))
	}
	for _, task := range items {
		if task.OwnerID != "new-user" {
			t.Fatalf("starter active task = %+v; want owner new-user", task)
		}
	}
	statusCounts := map[TaskStatus]int{}
	archivedCount := 0
	for _, task := range items {
		statusCounts[task.Status]++
		if task.ArchivedAt != nil {
			archivedCount++
		}
	}
	if statusCounts[TaskStatusTodo] != 14 ||
		statusCounts[TaskStatusInProgress] != 4 ||
		statusCounts[TaskStatusDone] != 2 ||
		archivedCount != 0 {
		t.Fatalf("starter active status counts = %v, archived = %d; want todo=14, in_progress=4, done=2, archived=0",
			statusCounts, archivedCount)
	}
	archived, err := NewRepository(db).ListArchivedTasks("new-user")
	if err != nil {
		t.Fatal(err)
	}
	if len(archived) != 3 {
		t.Fatalf("seeded archived tasks = %d; want 3", len(archived))
	}
	for _, task := range archived {
		if task.Status != TaskStatusDone || task.CompletedAt == nil || task.ArchivedAt == nil {
			t.Fatalf("seeded archived task = %+v; want done with completed and archived timestamps", task)
		}
	}
	if items[0].Title != "Plan the first week" {
		t.Fatalf("first English starter title = %q", items[0].Title)
	}
}

func TestSeedStarterTasksPreservesExistingTasks(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	existing, err := service.CreateTask("new-user", "Existing work")
	if err != nil {
		t.Fatal(err)
	}

	if err := SeedStarterTasks(db, "new-user", "id", Now(), "starter-sprint"); err != nil {
		t.Fatal(err)
	}
	items, err := NewRepository(db).ListTasks("new-user")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 21 {
		t.Fatalf("active tasks after seed = %d; want existing task plus 20 active starters", len(items))
	}
	got, err := NewRepository(db).GetTaskByID(existing.ID, "new-user")
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != existing.Title || got.Status != TaskStatusTodo || got.SprintID != nil {
		t.Fatalf("existing task changed during seed: %+v", got)
	}
}

func TestSeedStarterTasksPopulatesInsightsIdempotently(t *testing.T) {
	db := testDB(t)
	now := "2026-12-15T12:00:00Z"
	if err := SeedStarterTasksWithStatusHistory(db, "new-user", "en", now, "starter-sprint"); err != nil {
		t.Fatal(err)
	}
	if err := SeedStarterTasksWithStatusHistory(db, "new-user", "en", now, "starter-sprint"); err != nil {
		t.Fatal(err)
	}
	processed, err := ProcessStatusOutboxBatch(context.Background(), db, 50)
	if err != nil {
		t.Fatal(err)
	}
	if processed != 14 {
		t.Fatalf("seed status events processed = %d, want 14", processed)
	}

	service := NewService(NewRepository(db))
	workspace, err := service.PersonalWorkspace("new-user")
	if err != nil {
		t.Fatal(err)
	}
	report, err := service.InsightsReport(
		"new-user",
		workspace.ID,
		"2026-12-08T12:00:00Z",
		"2026-12-15T12:00:00Z",
	)
	if err != nil {
		t.Fatal(err)
	}
	if !report.HistoryAvailable || report.Throughput != 5 ||
		report.CycleTaskCount != 5 || report.CycleMedianSeconds != int64(24*time.Hour.Seconds()) ||
		!report.IncludesSyntheticStarterActivity {
		t.Fatalf("seeded insights metrics = %+v", report)
	}
	excluded, err := service.InsightsReport(
		"new-user",
		workspace.ID,
		"2026-12-16T00:00:00Z",
		"2026-12-17T00:00:00Z",
	)
	if err != nil {
		t.Fatal(err)
	}
	if excluded.IncludesSyntheticStarterActivity {
		t.Fatalf("period excluding starter activity includes synthetic disclosure: %+v", excluded)
	}
	if len(report.ThroughputByDay) != 8 {
		t.Fatalf("daily throughput points = %d, want 8", len(report.ThroughputByDay))
	}
	var dailyTotal int64
	daysWithCompletions := 0
	for _, day := range report.ThroughputByDay {
		dailyTotal += day.ThroughputCount
		if day.ThroughputCount > 0 {
			daysWithCompletions++
		}
	}

	if dailyTotal != report.Throughput || daysWithCompletions != 5 {
		t.Fatalf("daily throughput = %+v; total = %d, nonzero days = %d",
			report.ThroughputByDay, dailyTotal, daysWithCompletions)
	}

	if _, err := ProcessStatusOutboxBatch(context.Background(), db, 50); err != nil {
		t.Fatalf("retry status event delivery: %v", err)
	}
	retriedReport, err := service.InsightsReport(
		"new-user",
		workspace.ID,
		"2026-12-08T12:00:00Z",
		"2026-12-15T12:00:00Z",
	)
	if err != nil {
		t.Fatal(err)
	}
	if retriedReport.Throughput != report.Throughput ||
		retriedReport.CycleTaskCount != report.CycleTaskCount ||
		retriedReport.CycleMedianSeconds != report.CycleMedianSeconds {
		t.Fatalf("metrics changed after duplicate delivery: before=%+v after=%+v", report, retriedReport)
	}
}

func TestSeedStarterTasksDoesNotResetExistingStarterState(t *testing.T) {
	db := testDB(t)
	now := "2026-12-15T12:00:00Z"
	if err := SeedStarterTasksWithStatusHistory(db, "new-user", "en", now, "starter-sprint"); err != nil {
		t.Fatal(err)
	}

	service := NewService(NewRepository(db))
	workspace, err := service.PersonalWorkspace("new-user")
	if err != nil {
		t.Fatal(err)
	}
	taskID := starterTaskID("new-user", workspace.ID, 8)
	todo := TaskStatusTodo
	if _, err := NewRepository(db).UpdateTaskInWorkspace(
		taskID, workspace.ID, "new-user", UpdateRequest{Status: &todo}, now,
	); err != nil {
		t.Fatalf("change starter task state: %v", err)
	}

	if err := SeedStarterTasksWithStatusHistory(db, "new-user", "en", now, "starter-sprint"); err != nil {
		t.Fatal(err)
	}
	got, err := NewRepository(db).GetTaskByID(taskID, "new-user")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != TaskStatusTodo || got.CompletedAt != nil {
		t.Fatalf("seed rerun reset user task state: %+v", got)
	}
	processed, err := ProcessStatusOutboxBatch(context.Background(), db, 50)
	if err != nil {
		t.Fatal(err)
	}
	if processed != 15 {
		t.Fatalf("outbox contains %d events after reseed; want 14 starter plus one real change", processed)
	}
}

func TestInvalidStarterHistorySeedLeavesExistingTasksUntouched(t *testing.T) {
	db := testDB(t)
	existing, err := NewService(NewRepository(db)).CreateTask("existing-user", "Existing work")
	if err != nil {
		t.Fatal(err)
	}
	if err := SeedStarterTasksWithStatusHistory(db, "existing-user", "en", Now()); !errors.Is(err, ErrSprintRequiredForStarterSeed) {
		t.Fatalf("seed without a sprint = %v; want ErrSprintRequiredForStarterSeed", err)
	}

	items, err := NewRepository(db).ListTasks("existing-user")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ID != existing.ID || items[0].Status != existing.Status {
		t.Fatalf("invalid seed changed existing tasks: got %+v, want %+v", items, existing)
	}
	processed, err := ProcessStatusOutboxBatch(context.Background(), db, 50)
	if err != nil {
		t.Fatal(err)
	}
	if processed != 0 {
		t.Fatalf("invalid seed created %d status events; want none", processed)
	}
}
