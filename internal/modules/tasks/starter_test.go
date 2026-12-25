package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
)

func TestSeedStarterTasks(t *testing.T) {
	db := testDB(t)
	sprintID := "starter-sprint"
	if err := SeedStarterTasks(db, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), "new-user", "en", Now(), sprintID); err != nil {
		t.Fatal(err)
	}
	if err := SeedStarterTasks(db, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), "new-user", "en", Now(), sprintID); err != nil {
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

	if err := SeedStarterTasks(db, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), "new-user", "id", Now(), "starter-sprint"); err != nil {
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
	sprintIDs := []string{"sprint-1", "sprint-2", "sprint-3", "sprint-4", "sprint-5"}
	if err := SeedStarterTasksWithStatusHistory(db, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), "new-user", "en", now, sprintIDs...); err != nil {
		t.Fatal(err)
	}
	if err := SeedStarterTasksWithStatusHistory(db, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), "new-user", "en", now, sprintIDs...); err != nil {
		t.Fatal(err)
	}
	statusEvents, err := collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())).Search(
		context.Background(), taskStatusOutboxCollection, collectionstore.SearchOptions{Limit: 50},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(statusEvents.Documents) != 14 {
		t.Fatalf("seed status outbox events = %d, want 14", len(statusEvents.Documents))
	}
	for i := range statusEvents.Documents {
		var event StatusChangeEvent
		if err := json.Unmarshal(statusEvents.Documents[i].Payload, &event); err != nil {
			t.Fatal(err)
		}
		if !event.SyntheticStarterActivity {
			t.Fatalf("seed status event %s lacks synthetic provenance", event.ID)
		}
	}
	sprintEvents, err := collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())).Search(
		context.Background(), taskSprintBurndownOutboxCollection, collectionstore.SearchOptions{Limit: 100},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(sprintEvents.Documents) == 0 {
		t.Fatal("seed did not create sprint burndown outbox events")
	}
	for i := range sprintEvents.Documents {
		var event SprintBurndownEvent
		if err := json.Unmarshal(sprintEvents.Documents[i].Payload, &event); err != nil {
			t.Fatal(err)
		}
		if !event.SyntheticStarterActivity {
			t.Fatalf("seed sprint event %s lacks synthetic provenance", event.ID)
		}
	}
	processed, err := ProcessStatusOutboxBatch(context.Background(), db, 50)
	if err != nil {
		t.Fatal(err)
	}
	if processed != 14 {
		t.Fatalf("seed status events processed = %d, want 14", processed)
	}
	sprintProcessed, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, 50)
	if err != nil {
		t.Fatal(err)
	}
	if sprintProcessed == 0 {
		t.Fatal("seed did not produce sprint projection events")
	}

	service := NewService(NewRepository(db))
	workspace, err := service.PersonalWorkspace("new-user")
	if err != nil {
		t.Fatal(err)
	}
	report, err := service.InsightsReport(
		"new-user",
		workspace.ID,
		"2026-12-07T00:00:00Z",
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
	otherWorkspace, err := service.PersonalWorkspace("other-user")
	if err != nil {
		t.Fatal(err)
	}
	otherReport, err := service.InsightsReport(
		"other-user", otherWorkspace.ID, "2026-12-07T00:00:00Z", "2026-12-15T12:00:00Z",
	)
	if err != nil {
		t.Fatal(err)
	}
	if otherReport.IncludesSyntheticStarterActivity {
		t.Fatalf("starter activity leaked into another workspace report: %+v", otherReport)
	}
	chart, err := service.SprintBurndownReport(
		"new-user", workspace.ID, "sprint-3", "2026-12-08", "2026-12-15",
	)
	if err != nil {
		t.Fatal(err)
	}
	if !chart.HistoryAvailable || !chart.IncludesSyntheticStarterActivity || len(chart.Points) != 8 {
		t.Fatalf("seeded sprint chart = %+v", chart)
	}
	lastPoint := chart.Points[len(chart.Points)-1]
	if lastPoint.TotalScope == nil || *lastPoint.TotalScope != 3 ||
		lastPoint.Completed == nil || *lastPoint.Completed != 0 ||
		lastPoint.Remaining == nil || *lastPoint.Remaining != 3 {
		t.Fatalf("seeded current sprint chart last point = %+v, want total=3 completed=0 remaining=3", lastPoint)
	}
	laterChart, err := service.SprintBurndownReport(
		"new-user", workspace.ID, "sprint-3", "2026-12-16", "2026-12-17",
	)
	if err != nil {
		t.Fatal(err)
	}
	laterPoint := laterChart.Points[len(laterChart.Points)-1]
	if !laterChart.HistoryAvailable || laterChart.IncludesSyntheticStarterActivity ||
		laterPoint.TotalScope == nil || *laterPoint.TotalScope != 3 {
		t.Fatalf("later chart should retain seeded scope without a period disclosure: %+v", laterChart)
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
	if len(report.ThroughputByDay) != 9 {
		t.Fatalf("daily throughput points = %d, want 9", len(report.ThroughputByDay))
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
	if processed, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, 50); err != nil {
		t.Fatalf("retry sprint event delivery: %v", err)
	} else if processed != 0 {
		t.Fatalf("retry projected %d sprint events, want no pending events", processed)
	}
	retriedReport, err := service.InsightsReport(
		"new-user",
		workspace.ID,
		"2026-12-07T00:00:00Z",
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
	retriedChart, err := service.SprintBurndownReport(
		"new-user", workspace.ID, "sprint-3", "2026-12-08", "2026-12-15",
	)
	if err != nil {
		t.Fatal(err)
	}
	lastRetriedPoint := retriedChart.Points[len(retriedChart.Points)-1]
	if lastRetriedPoint.TotalScope == nil || *lastRetriedPoint.TotalScope != *lastPoint.TotalScope ||
		lastRetriedPoint.Completed == nil || *lastRetriedPoint.Completed != *lastPoint.Completed ||
		lastRetriedPoint.Remaining == nil || *lastRetriedPoint.Remaining != *lastPoint.Remaining ||
		retriedChart.IncludesSyntheticStarterActivity != chart.IncludesSyntheticStarterActivity {
		t.Fatalf("sprint chart changed after duplicate delivery: before=%+v after=%+v", chart, retriedChart)
	}
}

func TestInsightsDisclosureIncludesSyntheticStartWithoutCompletion(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	workspace, err := service.PersonalWorkspace("new-user")
	if err != nil {
		t.Fatal(err)
	}
	changedAt := "2026-12-11T12:00:00Z"
	if err := NewRepository(db).store.WithTransaction(context.Background(), func(tx *collectionstore.Tx) error {
		return insertStatusChangeEventTx(
			context.Background(),
			tx,
			workspace.ID,
			"synthetic-start-only",
			TaskStatusTodo,
			TaskStatusInProgress,
			false,
			false,
			changedAt,
			true,
		)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := ProcessStatusOutboxBatch(context.Background(), db, 50); err != nil {
		t.Fatal(err)
	}

	report, err := service.InsightsReport(
		"new-user", workspace.ID, "2026-12-11T00:00:00Z", "2026-12-11T23:59:59Z",
	)
	if err != nil {
		t.Fatal(err)
	}
	if report.Throughput != 0 || !report.IncludesSyntheticStarterActivity {
		t.Fatalf("synthetic start-only report = %+v, want zero throughput and disclosure", report)
	}
}

func TestCycleTimeIncludesOnlyCompletionsInPeriod(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	workspace, err := service.PersonalWorkspace("new-user")
	if err != nil {
		t.Fatal(err)
	}
	events := []struct {
		taskID                string
		before                TaskStatus
		after                 TaskStatus
		doneBefore, doneAfter bool
		changedAt             string
	}{
		{"completed-in-period", TaskStatusTodo, TaskStatusInProgress, false, false, "2026-12-09T09:00:00Z"},
		{"completed-in-period", TaskStatusInProgress, TaskStatusDone, false, true, "2026-12-10T09:00:00Z"},
		{"completed-after-period", TaskStatusTodo, TaskStatusInProgress, false, false, "2026-12-10T10:00:00Z"},
		{"completed-after-period", TaskStatusInProgress, TaskStatusDone, false, true, "2026-12-12T10:00:00Z"},
	}
	if err := NewRepository(db).store.WithTransaction(context.Background(), func(tx *collectionstore.Tx) error {
		for _, event := range events {
			if err := insertStatusChangeEventTx(
				context.Background(),
				tx,
				workspace.ID,
				event.taskID,
				event.before,
				event.after,
				event.doneBefore,
				event.doneAfter,
				event.changedAt,
				false,
			); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := ProcessStatusOutboxBatch(context.Background(), db, 50); err != nil {
		t.Fatal(err)
	}

	report, err := service.InsightsReport(
		"new-user", workspace.ID, "2026-12-10T00:00:00Z", "2026-12-10T23:59:59Z",
	)
	if err != nil {
		t.Fatal(err)
	}
	if report.CycleTaskCount != 1 || report.CycleMedianSeconds != int64(24*time.Hour.Seconds()) {
		t.Fatalf("cycle metrics included completion outside period: count=%d median=%d",
			report.CycleTaskCount, report.CycleMedianSeconds)
	}
}

func TestSeedRetryPreservesStarterSprintReassignment(t *testing.T) {
	db := testDB(t)
	now := "2026-12-15T12:00:00Z"
	sprintIDs := []string{"past-1", "past-2", "current", "future-1", "future-2"}
	if err := SeedStarterTasksWithStatusHistory(db, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), "new-user", "en", now, sprintIDs...); err != nil {
		t.Fatal(err)
	}
	service := NewService(NewRepository(db))
	workspace, err := service.PersonalWorkspace("new-user")
	if err != nil {
		t.Fatal(err)
	}
	taskID := starterTaskID("new-user", workspace.ID, 4)
	reassigned, err := NewRepository(db).SetSprintInWorkspace(taskID, workspace.ID, stringPointer("future-1"), now)
	if err != nil {
		t.Fatal(err)
	}
	if reassigned == nil || reassigned.SprintID == nil || *reassigned.SprintID != "future-1" {
		t.Fatalf("starter task reassignment = %+v", reassigned)
	}
	editedTitle := "User renamed starter task"
	edited, err := NewRepository(db).UpdateTaskInWorkspace(taskID, workspace.ID, "new-user", UpdateRequest{Title: &editedTitle}, now)
	if err != nil {
		t.Fatal(err)
	}
	if edited == nil || edited.Title != editedTitle {
		t.Fatalf("starter task title edit = %+v", edited)
	}
	unrelated, err := service.CreateTask("new-user", "Unrelated user work")
	if err != nil {
		t.Fatal(err)
	}

	if err := SeedStarterTasksWithStatusHistory(db, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), "new-user", "en", now, sprintIDs...); err != nil {
		t.Fatalf("seed retry after sprint reassignment: %v", err)
	}
	got, err := NewRepository(db).GetTaskByID(taskID, "new-user")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.SprintID == nil || *got.SprintID != "future-1" || got.Title != editedTitle {
		t.Fatalf("seed retry changed reassigned starter task: %+v", got)
	}
	preserved, err := NewRepository(db).GetTaskByID(unrelated.ID, "new-user")
	if err != nil {
		t.Fatal(err)
	}
	if preserved == nil || preserved.Title != unrelated.Title {
		t.Fatalf("seed retry changed unrelated task: %+v", preserved)
	}
}

func TestDeletedStarterTaskIsNotRecreated(t *testing.T) {
	db := testDB(t)
	now := "2026-12-15T12:00:00Z"
	if err := SeedStarterTasksWithStatusHistory(db, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), "new-user", "en", now, "past-1", "past-2", "current", "future-1", "future-2"); err != nil {
		t.Fatal(err)
	}
	service := NewService(NewRepository(db))
	workspace, err := service.PersonalWorkspace("new-user")
	if err != nil {
		t.Fatal(err)
	}
	taskID := starterTaskID("new-user", workspace.ID, 4)
	if err := NewRepository(db).DeleteTaskInWorkspace(taskID, workspace.ID); err != nil {
		t.Fatal(err)
	}
	if err := SeedStarterTasksWithStatusHistory(db, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), "new-user", "en", now, "past-1", "past-2", "current", "future-1", "future-2"); err != nil {
		t.Fatal(err)
	}
	got, err := NewRepository(db).GetTaskByID(taskID, "new-user")
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatalf("deleted starter task was recreated: %+v", got)
	}
}

func TestSeedStarterTimelineIsHistoryReadyAndFutureHasNoCompletions(t *testing.T) {
	db := testDB(t)
	now := "2026-12-15T12:00:00Z"
	sprintIDs := []string{"past-1", "past-2", "current", "future-1", "future-2"}
	if err := SeedStarterTasksWithStatusHistory(db, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), "new-user", "en", now, sprintIDs...); err != nil {
		t.Fatal(err)
	}

	items, err := NewRepository(db).ListTasks("new-user")
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range items {
		if task.SprintID != nil && *task.SprintID == "future-1" && task.CompletedAt != nil {
			t.Fatalf("future sprint task has completion: %+v", task)
		}
		if task.SprintID != nil && *task.SprintID == "future-1" && task.Status == TaskStatusDone {
			t.Fatalf("future sprint task is done: %+v", task)
		}
	}
	archived, err := NewRepository(db).ListArchivedTasks("new-user")
	if err != nil {
		t.Fatal(err)
	}
	if len(archived) != 3 {
		t.Fatalf("archived tasks = %d, want 3", len(archived))
	}
	processed, err := ProcessStatusOutboxBatch(context.Background(), db, 50)
	if err != nil {
		t.Fatal(err)
	}
	if processed != 14 {
		t.Fatalf("seed future timeline status events = %d, want 14 starter history events", processed)
	}
	if _, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, 100); err != nil {
		t.Fatal(err)
	}

	service := NewService(NewRepository(db))
	workspace, err := service.PersonalWorkspace("new-user")
	if err != nil {
		t.Fatal(err)
	}
	for _, sample := range []struct {
		sprintID string
		start    string
		end      string
	}{
		{sprintID: "past-1", start: "2026-12-01", end: "2026-12-07"},
		{sprintID: "past-2", start: "2026-12-08", end: "2026-12-14"},
	} {
		report, err := service.SprintBurndownReport(
			"new-user", workspace.ID, sample.sprintID, sample.start, sample.end,
		)
		if err != nil {
			t.Fatalf("sprint %s report: %v", sample.sprintID, err)
		}
		if !report.HistoryAvailable || len(report.Points) == 0 {
			t.Fatalf("sprint %s has no seeded history: %+v", sample.sprintID, report)
		}
		completed := false
		for _, point := range report.Points {
			if point.Completed != nil && *point.Completed > 0 {
				completed = true
			}
		}
		if !completed {
			t.Fatalf("sprint %s has no completed task in its history: %+v", sample.sprintID, report.Points)
		}
	}
}

func TestSeedStarterTasksDoesNotResetExistingStarterState(t *testing.T) {
	db := testDB(t)
	now := "2026-12-15T12:00:00Z"
	if err := SeedStarterTasksWithStatusHistory(db, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), "new-user", "en", now, "starter-sprint"); err != nil {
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

	if err := SeedStarterTasksWithStatusHistory(db, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), "new-user", "en", now, "starter-sprint"); err != nil {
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
	if err := SeedStarterTasksWithStatusHistory(db, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), "existing-user", "en", Now()); !errors.Is(err, ErrSprintRequiredForStarterSeed) {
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
