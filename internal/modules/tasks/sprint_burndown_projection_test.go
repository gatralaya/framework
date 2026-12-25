package tasks

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
)

func TestSprintBurndownProjectionTracksDailyScopeAndCompletion(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	if err := repo.EnsureCollections(); err != nil {
		t.Fatal(err)
	}
	service := NewService(repo)
	workspace, err := service.PersonalWorkspace("user-1")
	if err != nil {
		t.Fatal(err)
	}
	setSprintBurndownNow(t, "2026-03-01T22:00:00-05:00")
	taskOne, err := service.CreateTaskInWorkspace(
		"user-1", workspace.ID, "First chart task", "", TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	sprintID := "sprint-burndown-test"
	if _, err := repo.SetSprintInWorkspace(
		taskOne.ID, workspace.ID, &sprintID, "2026-03-01T23:30:00-05:00",
	); err != nil {
		t.Fatal(err)
	}

	setSprintBurndownNow(t, "2026-03-03T00:00:00Z")
	taskTwo, err := service.CreateTaskInWorkspace(
		"user-1", workspace.ID, "Second chart task", "", TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetSprintInWorkspace(taskTwo.ID, workspace.ID, &sprintID, "2026-03-03T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	setSprintBurndownNow(t, "2026-03-03T01:00:00Z")
	done := TaskStatusDone
	if _, err := service.UpdateTaskByID(
		"user-1", taskOne.ID, UpdateRequest{Status: &done},
	); err != nil {
		t.Fatal(err)
	}

	processed, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, 50)
	if err != nil {
		t.Fatal(err)
	}
	if processed != 3 {
		t.Fatalf("processed events = %d, want 3", processed)
	}
	projection, daily, err := repo.SprintBurndownDailyInPeriod(
		workspace.ID, sprintID, "2026-03-01", "2026-03-04",
	)
	if err != nil {
		t.Fatal(err)
	}
	if projection == nil || projection.HistoryAvailableFrom != "2026-03-02" {
		t.Fatalf("projection history start = %+v, want 2026-03-02", projection)
	}
	points, err := BuildSprintBurndownPoints(
		"2026-03-01", "2026-03-04", projection.HistoryAvailableFrom, daily,
	)
	if err != nil {
		t.Fatal(err)
	}
	assertSprintBurndownPoint(t, points[0], "2026-03-01", nil, nil, nil)
	assertSprintBurndownPoint(t, points[1], "2026-03-02", int64Pointer(1), int64Pointer(0), int64Pointer(1))
	assertSprintBurndownPoint(t, points[2], "2026-03-03", int64Pointer(1), int64Pointer(1), int64Pointer(2))
	assertSprintBurndownPoint(t, points[3], "2026-03-04", int64Pointer(1), int64Pointer(1), int64Pointer(2))

	schema, err := collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())).CollectionSchema(
		context.Background(), taskSprintBurndownDailyCollection,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !hasCollectionIndex(schema.Indexes, []string{"workspace_id", "sprint_id", "bucket_date"}) {
		t.Fatalf("daily collection lacks workspace+sprint+bucket index: %+v", schema.Indexes)
	}

	beforeRetry := append([]SprintBurndownDailyProjection(nil), daily...)
	processedAgain, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, 50)
	if err != nil {
		t.Fatal(err)
	}
	if processedAgain != 0 {
		t.Fatalf("retry processed %d events, want no pending events", processedAgain)
	}
	_, afterRetry, err := repo.SprintBurndownDailyInPeriod(
		workspace.ID, sprintID, "2026-03-01", "2026-03-04",
	)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(beforeRetry, afterRetry) {
		t.Fatalf("retry changed daily projection: before %+v after %+v", beforeRetry, afterRetry)
	}

	setSprintBurndownNow(t, "2026-03-04T08:00:00Z")
	if _, err := service.ArchiveTaskByID("user-1", taskOne.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.RestoreTaskByID("user-1", taskOne.ID); err != nil {
		t.Fatal(err)
	}
	if got, err := countSprintBurndownEvents(db, workspace.ID, taskOne.ID); err != nil || got != 2 {
		t.Fatalf("archive/restore metric event count = %d, err=%v; want 2", got, err)
	}
	if _, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, 50); err != nil {
		t.Fatal(err)
	}
	_, afterArchiveRestore, err := repo.SprintBurndownDailyInPeriod(
		workspace.ID, sprintID, "2026-03-01", "2026-03-04",
	)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(beforeRetry, afterArchiveRestore) {
		t.Fatalf("archive/restore changed chart projection: before %+v after %+v", beforeRetry, afterArchiveRestore)
	}

	if _, err := repo.SetSprintInWorkspace(taskOne.ID, workspace.ID, nil, "2026-03-04T09:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if _, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, 50); err != nil {
		t.Fatal(err)
	}
	_, afterUnassign, err := repo.SprintBurndownDailyInPeriod(
		workspace.ID, sprintID, "2026-03-04", "2026-03-04",
	)
	if err != nil {
		t.Fatal(err)
	}
	points, err = BuildSprintBurndownPoints("2026-03-04", "2026-03-04", "2026-03-02", afterUnassign)
	if err != nil {
		t.Fatal(err)
	}
	assertSprintBurndownPoint(t, points[0], "2026-03-04", int64Pointer(1), int64Pointer(0), int64Pointer(1))

	setSprintBurndownNow(t, "2026-03-05T07:00:00Z")
	if err := service.DeleteTaskByID("user-1", taskTwo.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, 50); err != nil {
		t.Fatal(err)
	}
	_, afterDelete, err := repo.SprintBurndownDailyInPeriod(
		workspace.ID, sprintID, "2026-03-05", "2026-03-05",
	)
	if err != nil {
		t.Fatal(err)
	}
	points, err = BuildSprintBurndownPoints("2026-03-05", "2026-03-05", "2026-03-02", afterDelete)
	if err != nil {
		t.Fatal(err)
	}
	assertSprintBurndownPoint(t, points[0], "2026-03-05", int64Pointer(0), int64Pointer(0), int64Pointer(0))
}

func TestSprintBurndownProjectionRetriesAfterTransactionRollback(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	if err := repo.EnsureCollections(); err != nil {
		t.Fatal(err)
	}
	store := collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
	workspaceID, taskID, sprintID := "workspace-retry", "task-retry", "sprint-retry"
	changedAt := "2026-04-02T03:00:00Z"
	event := SprintBurndownEvent{
		ID:             "retry-event",
		WorkspaceID:    workspaceID,
		TaskID:         taskID,
		BeforeSprintID: &sprintID,
		BeforeIsDone:   true,
		AfterIsDone:    false,
		ChangedAt:      changedAt,
	}
	eventPayload, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Insert(context.Background(), taskSprintBurndownOutboxCollection, collectionstore.Document{
		ID:          event.ID,
		Payload:     eventPayload,
		ContentType: taskJSONContentType,
		Metadata: map[string]any{
			"workspace_id": workspaceID,
			"task_id":      taskID,
			"changed_at":   changedAt,
			"sort_key":     sprintBurndownEventSortKey(changedAt, time.Now(), event.ID),
			"processed":    false,
		},
	}); err != nil {
		t.Fatal(err)
	}
	state := SprintBurndownTaskState{
		WorkspaceID: workspaceID, TaskID: taskID, SprintID: &sprintID, IsDone: true, LastChangedAt: changedAt,
	}
	statePayload, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Insert(context.Background(), taskSprintBurndownTaskStateCollection, collectionstore.Document{
		ID:          sprintBurndownTaskStateDocumentID(workspaceID, taskID),
		Payload:     statePayload,
		ContentType: taskJSONContentType,
		Metadata: map[string]any{
			"workspace_id":    workspaceID,
			"task_id":         taskID,
			"sprint_id":       sprintID,
			"is_done":         true,
			"last_changed_at": changedAt,
		},
	}); err != nil {
		t.Fatal(err)
	}

	processed, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, 10)
	if processed != 0 || err == nil {
		t.Fatalf("invalid projection processed=%d err=%v; want rollback", processed, err)
	}
	if _, err := store.Get(context.Background(), taskSprintBurndownProcessedCollection, event.ID); !errors.Is(err, collectionstore.ErrDocumentFound) {
		t.Fatalf("failed event has processed marker: %v", err)
	}

	baseline := SprintBurndownDailyProjection{
		WorkspaceID: workspaceID, SprintID: sprintID, BucketDate: "2026-04-01",
		TotalScope: 1, Completed: 1, UpdatedAt: changedAt,
	}
	baselinePayload, err := json.Marshal(baseline)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Insert(context.Background(), taskSprintBurndownDailyCollection, collectionstore.Document{
		ID:          sprintBurndownDailyDocumentID(workspaceID, sprintID, baseline.BucketDate),
		Payload:     baselinePayload,
		ContentType: taskJSONContentType,
		Metadata:    sprintBurndownDailyMetadata(baseline),
	}); err != nil {
		t.Fatal(err)
	}
	processed, err = ProcessSprintBurndownOutboxBatch(context.Background(), db, 10)
	if err != nil || processed != 1 {
		t.Fatalf("retry processed=%d err=%v; want one event and no error", processed, err)
	}
	projection, daily, err := repo.SprintBurndownDailyInPeriod(
		workspaceID, sprintID, "2026-04-02", "2026-04-02",
	)
	if err != nil {
		t.Fatal(err)
	}
	if projection == nil || projection.HistoryAvailableFrom != "2026-04-02" {
		t.Fatalf("retry projection = %+v", projection)
	}
	points, err := BuildSprintBurndownPoints("2026-04-02", "2026-04-02", projection.HistoryAvailableFrom, daily)
	if err != nil {
		t.Fatal(err)
	}
	assertSprintBurndownPoint(t, points[0], "2026-04-02", int64Pointer(0), int64Pointer(0), int64Pointer(0))
}

func TestCreatingTaskAndSubtaskInSprintAddsSeparateScopeItems(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	service := NewService(repo)
	workspace, err := service.PersonalWorkspace("user-1")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.EnsureWorkspaceTaskGroups(workspace.ID, workspace.CreatedByID, "2026-05-01T10:00:00Z"); err != nil {
		t.Fatal(err)
	}
	sprintID := "sprint-created-items"
	createdAt := "2026-05-01T10:00:00Z"
	parent := &Task{
		ID: "created-in-sprint", WorkspaceID: workspace.ID, OwnerID: "user-1", CreatedByID: "user-1",
		SprintID: &sprintID, Title: "Parent", Details: "Parent", Status: TaskStatusTodo,
		CreatedAt: createdAt, UpdatedAt: createdAt,
	}
	child := &Task{
		ID: "subtask-in-sprint", WorkspaceID: workspace.ID, OwnerID: "user-1", CreatedByID: "user-1",
		SprintID: &sprintID, ParentTaskID: parent.ID, Title: "Child", Details: "Child",
		Status: TaskStatusTodo, CreatedAt: createdAt, UpdatedAt: createdAt,
	}
	if err := repo.store.WithTransaction(context.Background(), func(tx *collectionstore.Tx) error {
		if err := insertTask(context.Background(), tx, parent); err != nil {
			return err
		}
		return insertTask(context.Background(), tx, child)
	}); err != nil {
		t.Fatal(err)
	}
	processed, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, 10)
	if err != nil || processed != 2 {
		t.Fatalf("processed=%d err=%v; want two create-in-sprint events", processed, err)
	}
	projection, daily, err := repo.SprintBurndownDailyInPeriod(
		workspace.ID, sprintID, "2026-05-01", "2026-05-01",
	)
	if err != nil {
		t.Fatal(err)
	}
	if projection == nil {
		t.Fatal("create-in-sprint events did not establish history")
	}
	points, err := BuildSprintBurndownPoints(
		"2026-05-01", "2026-05-01", projection.HistoryAvailableFrom, daily,
	)
	if err != nil {
		t.Fatal(err)
	}
	assertSprintBurndownPoint(t, points[0], "2026-05-01", int64Pointer(2), int64Pointer(0), int64Pointer(2))
}

func TestDeletingSprintUnassignsProjectedTasks(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	service := NewService(repo)
	workspace, err := service.PersonalWorkspace("user-1")
	if err != nil {
		t.Fatal(err)
	}
	setSprintBurndownNow(t, "2026-07-01T10:00:00Z")
	task, err := service.CreateTaskInWorkspace(
		"user-1", workspace.ID, "Sprint deletion task", "", TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	sprintID := "sprint-to-delete"
	if _, err := repo.SetSprintInWorkspace(task.ID, workspace.ID, &sprintID, "2026-07-01T11:00:00Z"); err != nil {
		t.Fatal(err)
	}
	setSprintBurndownNow(t, "2026-07-02T10:00:00Z")
	done := TaskStatusDone
	if _, err := service.UpdateTaskByID("user-1", task.ID, UpdateRequest{Status: &done}); err != nil {
		t.Fatal(err)
	}
	if _, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, 50); err != nil {
		t.Fatal(err)
	}

	if err := repo.store.WithTransaction(context.Background(), func(tx *collectionstore.Tx) error {
		return UnassignSprintTasksTx(context.Background(), tx, workspace.ID, sprintID, "2026-07-03T08:00:00Z")
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, 50); err != nil {
		t.Fatal(err)
	}
	projection, daily, err := repo.SprintBurndownDailyInPeriod(
		workspace.ID, sprintID, "2026-07-03", "2026-07-03",
	)
	if err != nil {
		t.Fatal(err)
	}
	if projection == nil {
		t.Fatal("sprint unassignment removed the projection history")
	}
	points, err := BuildSprintBurndownPoints(
		"2026-07-03", "2026-07-03", projection.HistoryAvailableFrom, daily,
	)
	if err != nil {
		t.Fatal(err)
	}
	assertSprintBurndownPoint(t, points[0], "2026-07-03", int64Pointer(0), int64Pointer(0), int64Pointer(0))
}

func TestSprintBurndownOutboxBatchContinuesPastProcessedEvents(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	if err := repo.EnsureCollections(); err != nil {
		t.Fatal(err)
	}
	workspaceID, sprintID := "workspace-batch", "sprint-batch"
	changedAt := "2026-06-02T12:00:00Z"
	if err := repo.store.WithTransaction(context.Background(), func(tx *collectionstore.Tx) error {
		for i := 0; i < sprintBurndownProjectionBatchSize+1; i++ {
			taskID := fmt.Sprintf("task-batch-%02d", i)
			if err := insertSprintBurndownEventTx(
				context.Background(), tx, workspaceID, taskID, nil, false, &sprintID, false, changedAt,
			); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	firstBatch, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, sprintBurndownProjectionBatchSize)
	if err != nil || firstBatch != sprintBurndownProjectionBatchSize {
		t.Fatalf("first batch processed=%d err=%v; want %d", firstBatch, err, sprintBurndownProjectionBatchSize)
	}
	secondBatch, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, sprintBurndownProjectionBatchSize)
	if err != nil || secondBatch != 1 {
		t.Fatalf("second batch processed=%d err=%v; want remaining event", secondBatch, err)
	}
	_, daily, err := repo.SprintBurndownDailyInPeriod(workspaceID, sprintID, "2026-06-02", "2026-06-02")
	if err != nil {
		t.Fatal(err)
	}
	points, err := BuildSprintBurndownPoints("2026-06-02", "2026-06-02", "2026-06-02", daily)
	if err != nil {
		t.Fatal(err)
	}
	assertSprintBurndownPoint(t, points[0], "2026-06-02", int64Pointer(sprintBurndownProjectionBatchSize+1),
		int64Pointer(0), int64Pointer(sprintBurndownProjectionBatchSize+1))
}

func TestSprintBurndownOutboxOrdersEqualTimestampTransitions(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	if err := repo.EnsureCollections(); err != nil {
		t.Fatal(err)
	}
	workspaceID, taskID, sprintID := "workspace-order", "task-order", "sprint-order"
	changedAt := "2026-06-03T12:00:00Z"
	if err := repo.store.WithTransaction(context.Background(), func(tx *collectionstore.Tx) error {
		if err := insertSprintBurndownEventTx(
			context.Background(), tx, workspaceID, taskID, nil, false, &sprintID, false, changedAt,
		); err != nil {
			return err
		}
		return insertSprintBurndownEventTx(
			context.Background(), tx, workspaceID, taskID, &sprintID, false, nil, false, changedAt,
		)
	}); err != nil {
		t.Fatal(err)
	}
	processed, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, 10)
	if err != nil || processed != 2 {
		t.Fatalf("processed=%d err=%v; want two transitions", processed, err)
	}
	projection, daily, err := repo.SprintBurndownDailyInPeriod(
		workspaceID, sprintID, "2026-06-03", "2026-06-03",
	)
	if err != nil {
		t.Fatal(err)
	}
	if projection == nil {
		t.Fatal("equal-time transitions did not establish history")
	}
	points, err := BuildSprintBurndownPoints(
		"2026-06-03", "2026-06-03", projection.HistoryAvailableFrom, daily,
	)
	if err != nil {
		t.Fatal(err)
	}
	assertSprintBurndownPoint(t, points[0], "2026-06-03", int64Pointer(0), int64Pointer(0), int64Pointer(0))
}

func TestSprintBurndownMetricsProjectionTracksBoundaryScopeAndRepeatedTransitions(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	if err := repo.EnsureCollections(); err != nil {
		t.Fatal(err)
	}
	service := NewService(repo)
	workspace, err := service.PersonalWorkspace("user-metrics")
	if err != nil {
		t.Fatal(err)
	}
	sprintID := "sprint-metrics"

	setSprintBurndownNow(t, "2026-09-30T10:00:00Z")
	taskOne, err := service.CreateTaskInWorkspace(
		"user-metrics", workspace.ID, "Initial one", "", TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetSprintInWorkspace(taskOne.ID, workspace.ID, &sprintID, "2026-09-30T11:00:00Z"); err != nil {
		t.Fatal(err)
	}
	taskTwo, err := service.CreateTaskInWorkspace(
		"user-metrics", workspace.ID, "Initial two", "", TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetSprintInWorkspace(taskTwo.ID, workspace.ID, &sprintID, "2026-09-30T12:00:00Z"); err != nil {
		t.Fatal(err)
	}

	setSprintBurndownNow(t, "2026-10-02T10:00:00Z")
	taskThree, err := service.CreateTaskInWorkspace(
		"user-metrics", workspace.ID, "Added later", "", TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetSprintInWorkspace(taskThree.ID, workspace.ID, &sprintID, "2026-10-02T11:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetSprintInWorkspace(taskOne.ID, workspace.ID, nil, "2026-10-03T11:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetSprintInWorkspace(taskOne.ID, workspace.ID, &sprintID, "2026-10-04T11:00:00Z"); err != nil {
		t.Fatal(err)
	}

	setSprintBurndownNow(t, "2026-10-05T11:00:00Z")
	done := TaskStatusDone
	if _, err := service.UpdateTaskByID("user-metrics", taskTwo.ID, UpdateRequest{Status: &done}); err != nil {
		t.Fatal(err)
	}
	setSprintBurndownNow(t, "2026-10-06T11:00:00Z")
	todo := TaskStatusTodo
	if _, err := service.UpdateTaskByID("user-metrics", taskTwo.ID, UpdateRequest{Status: &todo}); err != nil {
		t.Fatal(err)
	}

	processed, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, 50)
	if err != nil || processed != 7 {
		t.Fatalf("processed=%d err=%v; want 7 sprint/status transitions", processed, err)
	}
	metrics, err := repo.SprintBurndownMetricsInPeriod(
		workspace.ID, sprintID, "2026-10-01", "2026-10-06",
	)
	if err != nil {
		t.Fatal(err)
	}
	if !metrics.HistoryAvailable || !metrics.InitialScopeAvailable {
		t.Fatalf("metrics should have complete boundary history: %+v", metrics)
	}
	if got := len(metrics.InitialScopeTaskIDs); got != 2 {
		t.Fatalf("initial scope IDs=%d, want 2", got)
	}
	if metrics.ScopeAdditions == nil || *metrics.ScopeAdditions != 2 {
		t.Fatalf("scope additions=%v, want 2", metrics.ScopeAdditions)
	}
	if metrics.ScopeRemovals == nil || *metrics.ScopeRemovals != 1 {
		t.Fatalf("scope removals=%v, want 1", metrics.ScopeRemovals)
	}
	if state, ok := metrics.EndTaskStates[taskOne.ID]; !ok || state.IsDone || state.Deleted {
		t.Fatalf("task one end state=%+v present=%v; want unfinished normal state", state, ok)
	}
	if state, ok := metrics.EndTaskStates[taskTwo.ID]; !ok || state.IsDone || state.Deleted {
		t.Fatalf("task two end state=%+v present=%v; want reopened unfinished normal state", state, ok)
	}

	processedAgain, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, 50)
	if err != nil || processedAgain != 0 {
		t.Fatalf("retry processed=%d err=%v; want 0", processedAgain, err)
	}
	afterRetry, err := repo.SprintBurndownMetricsInPeriod(
		workspace.ID, sprintID, "2026-10-01", "2026-10-06",
	)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(metrics, afterRetry) {
		t.Fatalf("retry changed metrics: before %+v after %+v", metrics, afterRetry)
	}
}

func TestSprintBurndownMetricsProjectionRejectsPartialAndFutureHistory(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	if err := repo.EnsureCollections(); err != nil {
		t.Fatal(err)
	}
	workspaceID, sprintID := "workspace-metrics-gap", "sprint-metrics-gap"
	metrics, err := repo.SprintBurndownMetricsInPeriod(
		workspaceID, sprintID, "2026-11-01", "2026-11-03",
	)
	if err != nil {
		t.Fatal(err)
	}
	if metrics.HistoryAvailable || metrics.InitialScopeAvailable ||
		metrics.ScopeAdditions != nil || metrics.ScopeRemovals != nil {
		t.Fatalf("missing history returned available metric: %+v", metrics)
	}
}

func TestSprintBurndownMetricsProjectionRejectsFutureEndWithEarlierSnapshot(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	if err := repo.EnsureCollections(); err != nil {
		t.Fatal(err)
	}
	store := collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
	workspaceID, sprintID := "workspace-metrics-future", "sprint-metrics-future"
	projectionPayload, err := json.Marshal(SprintBurndownProjection{
		WorkspaceID:          workspaceID,
		SprintID:             sprintID,
		HistoryAvailableFrom: "2026-10-01",
		LastUpdatedAt:        "2026-12-01T10:00:00Z",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Insert(context.Background(), taskSprintBurndownProjectionCollection, collectionstore.Document{
		ID:          sprintBurndownProjectionDocumentID(workspaceID, sprintID),
		Payload:     projectionPayload,
		ContentType: taskJSONContentType,
		Metadata: map[string]any{
			"workspace_id":           workspaceID,
			"sprint_id":              sprintID,
			"history_available_from": "2026-10-01",
			"last_event_changed_at":  "2026-12-01T10:00:00Z",
			"last_processed_at":      "2026-12-01T10:00:00Z",
			"last_updated_at":        "2026-12-01T10:00:00Z",
		},
	}); err != nil {
		t.Fatal(err)
	}
	dailyPayload, err := json.Marshal(SprintBurndownDailyProjection{
		WorkspaceID:        workspaceID,
		SprintID:           sprintID,
		BucketDate:         "2026-12-01",
		TotalScope:         1,
		Completed:          0,
		ScopeTaskIDs:       []string{"earlier-task"},
		TaskStateAvailable: true,
		UpdatedAt:          "2026-12-01T10:00:00Z",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Insert(context.Background(), taskSprintBurndownDailyCollection, collectionstore.Document{
		ID:          sprintBurndownDailyDocumentID(workspaceID, sprintID, "2026-12-01"),
		Payload:     dailyPayload,
		ContentType: taskJSONContentType,
		Metadata: sprintBurndownDailyMetadata(SprintBurndownDailyProjection{
			WorkspaceID:        workspaceID,
			SprintID:           sprintID,
			BucketDate:         "2026-12-01",
			TotalScope:         1,
			TaskStateAvailable: true,
			UpdatedAt:          "2026-12-01T10:00:00Z",
		}),
	}); err != nil {
		t.Fatal(err)
	}

	metrics, err := repo.SprintBurndownMetricsInPeriod(
		workspaceID, sprintID, "2099-01-01", "2099-01-02",
	)
	if err != nil {
		t.Fatal(err)
	}
	if metrics.HistoryAvailable || metrics.InitialScopeAvailable ||
		metrics.ScopeAdditions != nil || metrics.ScopeRemovals != nil ||
		len(metrics.InitialScopeTaskIDs) != 0 {
		t.Fatalf("future boundaries reused earlier snapshot: %+v", metrics)
	}
}

func TestSprintBurndownMetricsProjectionDistinguishesDeletionFromBacklogMove(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	if err := repo.EnsureCollections(); err != nil {
		t.Fatal(err)
	}
	service := NewService(repo)
	workspace, err := service.PersonalWorkspace("user-deletion-metrics")
	if err != nil {
		t.Fatal(err)
	}
	sprintID := "sprint-deletion-metrics"

	setSprintBurndownNow(t, "2026-10-01T10:00:00Z")
	deletedTask, err := service.CreateTaskInWorkspace(
		"user-deletion-metrics", workspace.ID, "Deleted initial task", "", TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetSprintInWorkspace(
		deletedTask.ID, workspace.ID, &sprintID, "2026-10-01T11:00:00Z",
	); err != nil {
		t.Fatal(err)
	}
	movedTask, err := service.CreateTaskInWorkspace(
		"user-deletion-metrics", workspace.ID, "Moved initial task", "", TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetSprintInWorkspace(
		movedTask.ID, workspace.ID, &sprintID, "2026-10-01T12:00:00Z",
	); err != nil {
		t.Fatal(err)
	}
	if _, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, 50); err != nil {
		t.Fatal(err)
	}

	setSprintBurndownNow(t, "2026-10-03T10:00:00Z")
	if err := service.DeleteTaskByID("user-deletion-metrics", deletedTask.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetSprintInWorkspace(
		movedTask.ID, workspace.ID, nil, "2026-10-03T11:00:00Z",
	); err != nil {
		t.Fatal(err)
	}
	if _, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, 50); err != nil {
		t.Fatal(err)
	}

	metrics, err := repo.SprintBurndownMetricsInPeriod(
		workspace.ID, sprintID, "2026-10-01", "2026-10-03",
	)
	if err != nil {
		t.Fatal(err)
	}
	if !metrics.HistoryAvailable || !metrics.InitialScopeAvailable {
		t.Fatalf("deletion/move metrics unavailable: %+v", metrics)
	}
	if got := len(metrics.InitialScopeTaskIDs); got != 2 {
		t.Fatalf("initial scope IDs=%d, want 2", got)
	}
	deletedState, ok := metrics.EndTaskStates[deletedTask.ID]
	if !ok || !deletedState.Deleted || deletedState.IsDone {
		t.Fatalf("deleted task end state=%+v present=%v, want explicit deleted", deletedState, ok)
	}
	movedState, ok := metrics.EndTaskStates[movedTask.ID]
	if !ok || movedState.Deleted || movedState.IsDone {
		t.Fatalf("backlog-moved task end state=%+v present=%v, want unfinished and not deleted", movedState, ok)
	}
	if metrics.ScopeRemovals == nil || *metrics.ScopeRemovals != 2 {
		t.Fatalf("scope removals=%v, want 2", metrics.ScopeRemovals)
	}
}

func TestSprintBurndownInitializationCapturesExistingScopeWithoutBackfill(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	service := NewService(repo)
	workspace, err := service.PersonalWorkspace("user-1")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.EnsureWorkspaceTaskGroups(workspace.ID, workspace.CreatedByID, Now()); err != nil {
		t.Fatal(err)
	}

	sprintID := "legacy-sprint"
	createdAt := "2026-07-30T10:00:00Z"
	task := &Task{
		ID: "legacy-assigned-task", WorkspaceID: workspace.ID, OwnerID: "user-1", CreatedByID: "user-1",
		SprintID: &sprintID, Title: "Existing sprint work", Details: "Existing sprint work",
		Status: TaskStatusDone, CompletedAt: stringPointer(createdAt), ArchivedAt: stringPointer(createdAt),
		CreatedAt: createdAt, UpdatedAt: createdAt,
	}
	payload, err := taskPayload(task)
	if err != nil {
		t.Fatal(err)
	}
	store := collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
	if _, err := store.Insert(context.Background(), taskItemsCollection, collectionstore.Document{
		ID: task.ID, Payload: payload, ContentType: taskJSONContentType, Metadata: taskMetadata(task),
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete(context.Background(), taskSprintBurndownInitCollection, sprintBurndownBaselineID); err != nil {
		t.Fatal(err)
	}

	setSprintBurndownNow(t, "2026-08-01T10:00:00Z")
	if err := repo.EnsureCollections(); err != nil {
		t.Fatal(err)
	}
	if got, err := countSprintBurndownEvents(db, workspace.ID, task.ID); err != nil || got != 1 {
		t.Fatalf("initial baseline events=%d err=%v; want one event", got, err)
	}
	if _, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, 50); err != nil {
		t.Fatal(err)
	}
	projection, daily, err := repo.SprintBurndownDailyInPeriod(
		workspace.ID, sprintID, "2026-07-31", "2026-08-02",
	)
	if err != nil {
		t.Fatal(err)
	}
	if projection == nil || projection.HistoryAvailableFrom != "2026-08-01" {
		t.Fatalf("initial history = %+v; want baseline on 2026-08-01", projection)
	}
	points, err := BuildSprintBurndownPoints(
		"2026-07-31", "2026-08-02", projection.HistoryAvailableFrom, daily,
	)
	if err != nil {
		t.Fatal(err)
	}
	assertSprintBurndownPoint(t, points[0], "2026-07-31", nil, nil, nil)
	assertSprintBurndownPoint(t, points[1], "2026-08-01", int64Pointer(0), int64Pointer(1), int64Pointer(1))
	assertSprintBurndownPoint(t, points[2], "2026-08-02", int64Pointer(0), int64Pointer(1), int64Pointer(1))
}

func TestBuildSprintBurndownPointsMarksPartialAndUnavailableHistory(t *testing.T) {
	snapshots := []SprintBurndownDailyProjection{
		{BucketDate: "2026-05-03", TotalScope: 3, Completed: 1},
		{BucketDate: "2026-05-04", TotalScope: 4, Completed: 2},
	}
	points, err := BuildSprintBurndownPoints("2026-05-01", "2026-05-05", "2026-05-03", snapshots)
	if err != nil {
		t.Fatal(err)
	}
	assertSprintBurndownPoint(t, points[0], "2026-05-01", nil, nil, nil)
	assertSprintBurndownPoint(t, points[1], "2026-05-02", nil, nil, nil)
	assertSprintBurndownPoint(t, points[2], "2026-05-03", int64Pointer(2), int64Pointer(1), int64Pointer(3))
	assertSprintBurndownPoint(t, points[3], "2026-05-04", int64Pointer(2), int64Pointer(2), int64Pointer(4))
	assertSprintBurndownPoint(t, points[4], "2026-05-05", int64Pointer(2), int64Pointer(2), int64Pointer(4))

	unavailable, err := BuildSprintBurndownPoints("2026-05-01", "2026-05-02", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	assertSprintBurndownPoint(t, unavailable[0], "2026-05-01", nil, nil, nil)

	withinLimit, err := BuildSprintBurndownPoints("2026-01-01", "2027-01-01", "", nil)
	if err != nil || len(withinLimit) != MaxSprintBurndownPeriodDays {
		t.Fatalf("366-day period points=%d err=%v; want %d points",
			len(withinLimit), err, MaxSprintBurndownPeriodDays)
	}
	if _, err := BuildSprintBurndownPoints("2026-01-01", "2027-01-02", "2026-01-01", nil); !errors.Is(err, ErrInvalidSprintBurndownPeriod) {
		t.Fatalf("366-day limit error = %v, want ErrInvalidSprintBurndownPeriod", err)
	}
}

func setSprintBurndownNow(t *testing.T, value string) {
	t.Helper()
	if Now == nil {
		t.Fatal("Now clock is nil")
	}
	previous := Now
	t.Cleanup(func() { Now = previous })
	Now = func() string { return value }
}

func assertSprintBurndownPoint(
	t *testing.T,
	got SprintBurndownPoint,
	date string,
	remaining, completed, total *int64,
) {
	t.Helper()
	if got.BucketDate != date ||
		!equalInt64Pointer(got.Remaining, remaining) ||
		!equalInt64Pointer(got.Completed, completed) ||
		!equalInt64Pointer(got.TotalScope, total) {
		t.Fatalf("point = %+v, want date=%s remaining=%v completed=%v total=%v",
			got, date, remaining, completed, total)
	}
}

func int64Pointer(value int64) *int64 { return &value }

func equalInt64Pointer(left, right *int64) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func hasCollectionIndex(indexes []collectionstore.IndexSpec, fields []string) bool {
	for _, index := range indexes {
		if reflect.DeepEqual(index.Fields, fields) {
			return true
		}
	}
	return false
}

func countSprintBurndownEvents(db *sql.DB, workspaceID, taskID string) (int, error) {
	result, err := collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())).Search(context.Background(), taskSprintBurndownOutboxCollection,
		collectionstore.SearchOptions{
			Filters: []collectionstore.Filter{
				{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
				{Field: "task_id", Op: collectionstore.OpEqual, Value: taskID},
			},
			Limit: collectionstore.MaxSearchLimit,
		})
	if err != nil {
		return 0, err
	}
	return len(result.Documents), nil
}
