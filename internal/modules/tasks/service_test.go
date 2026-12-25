package tasks

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/modules/workspaces"
	_ "modernc.org/sqlite"
)

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "app.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("buka db: %v", err)
	}
	store := collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
	if _, err := store.EnsureCollection(context.Background(), collectionstore.GlobalCollectionSpecs()[0]); err != nil {
		t.Fatalf("buat koleksi users: %v", err)
	}
	repo := NewRepository(db)
	if err := repo.EnsureCollections(); err != nil {
		t.Fatalf("migrasi: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestEnsureTaskGroupsCreatesDefaultsIdempotently(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	for range 2 {
		if err := repo.EnsureTaskGroups("owner-1", Now()); err != nil {
			t.Fatalf("ensure task groups: %v", err)
		}
	}
	groups, err := repo.ListTaskGroups("owner-1")
	if err != nil {
		t.Fatalf("list groups: %v", err)
	}
	if len(groups) != 3 {
		t.Fatalf("grup bawaan = %d; want 3", len(groups))
	}
	if groups[0].ID != "todo" || groups[1].ID != "in_progress" || groups[2].ID != "done" {
		t.Fatalf("urutan grup salah: %+v", groups)
	}
}

func TestTaskGroupCRUD(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	owner := "owner-1"

	groups, err := service.ListTaskGroups(owner)
	if err != nil {
		t.Fatalf("list groups: %v", err)
	}
	if len(groups) != 3 || !groups[2].IsDone || !groups[0].IsDefault {
		t.Fatalf("default groups wrong: %+v", groups)
	}

	review, err := service.CreateTaskGroup(owner, "Review")
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	if review.Name != "Review" || review.Position != 3 {
		t.Fatalf("created group wrong: %+v", review)
	}
	if _, err := service.CreateTaskGroup(owner, " review "); !errorsIs(err, ErrDuplicateTaskGroupName) {
		t.Fatalf("duplicate name error = %v", err)
	}

	name := "In Review"
	updated, err := service.UpdateTaskGroup(review.ID, owner, UpdateTaskGroupRequest{Name: &name})
	if err != nil {
		t.Fatalf("rename group: %v", err)
	}
	if updated.Name != name {
		t.Fatalf("renamed group = %+v", updated)
	}
	task := createPersonalTaskInStatusForTest(t, service, owner, "Review me", TaskStatus(review.ID))
	if task.Status != TaskStatus(review.ID) {
		t.Fatalf("task custom status = %q", task.Status)
	}
	if err := service.DeleteTaskGroup(review.ID, owner); !errorsIs(err, ErrTaskGroupNotEmpty) {
		t.Fatalf("delete non-empty group error = %v", err)
	}
	if err := service.DeleteTask(task.ID, owner); err != nil {
		t.Fatalf("delete task before group: %v", err)
	}
	if err := service.DeleteTaskGroup("todo", owner); !errorsIs(err, ErrTaskGroupDefault) {
		t.Fatalf("delete default error = %v", err)
	}
	if err := service.DeleteTaskGroup(review.ID, owner); err != nil {
		t.Fatalf("delete empty group: %v", err)
	}

	if _, err := service.CreateTaskGroup(owner, ""); !errorsIs(err, ErrEmptyTaskGroupName) {
		t.Fatalf("empty name error = %v", err)
	}
}

func TestTaskCRUD(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	owner := "user-1"

	task, err := service.CreateTask(owner, "Belajar Go")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if task.Title != "Belajar Go" || task.Details != "Belajar Go" || task.Status != TaskStatusTodo || task.Position != 0 || task.OwnerID != owner {
		t.Fatalf("task awal salah: %+v", task)
	}

	list, err := service.ListTasks(owner)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 || list[0].ID != task.ID {
		t.Fatalf("list salah: %+v", list)
	}

	// update judul + status selesai
	details := "Baca bab pengantar dan kerjakan latihan."
	task = assignTaskToSprintForTest(t, service, task)
	updated, err := service.UpdateTask(task.ID, owner, UpdateRequest{
		Title:   strPtr("Belajar Go Dasar"),
		Details: &details,
		Status:  statusPtr(TaskStatusDone),
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Title != "Belajar Go Dasar" || updated.Details != details || updated.Status != TaskStatusDone {
		t.Fatalf("update hasil salah: %+v", updated)
	}

	list, err = service.ListTasks(owner)
	if err != nil || len(list) != 1 || list[0].Details != details {
		t.Fatalf("detail tidak tersimpan: tasks=%+v err=%v", list, err)
	}

	emptyDetails := ""
	updated, err = service.UpdateTask(task.ID, owner, UpdateRequest{Details: &emptyDetails})
	if err != nil {
		t.Fatalf("hapus detail: %v", err)
	}
	if updated.Details != "" || updated.Status != TaskStatusDone || updated.Title != "Belajar Go Dasar" {
		t.Fatalf("detail terhapus atau field lain berubah: %+v", updated)
	}

	emptyTitle := "  "
	if _, err := service.UpdateTask(task.ID, owner, UpdateRequest{Title: &emptyTitle}); !errorsIs(err, ErrEmptyTitle) {
		t.Fatalf("harap ErrEmptyTitle untuk judul kosong, dapat %v", err)
	}

	// bukan milik owner → tidak ditemukan
	if _, err := service.UpdateTask(task.ID, "user-2", UpdateRequest{}); !errorsIs(err, ErrTaskNotFound) {
		t.Fatalf("harap ErrTaskNotFound untuk orang lain, dapat %v", err)
	}
	if err := service.DeleteTask(task.ID, "user-2"); !errorsIs(err, ErrTaskNotFound) {
		t.Fatalf("harap ErrTaskNotFound delete orang lain, dapat %v", err)
	}

	// delete sendiri
	if err := service.DeleteTask(task.ID, owner); err != nil {
		t.Fatalf("delete: %v", err)
	}
	list, err = service.ListTasks(owner)
	if err != nil {
		t.Fatalf("list setelah delete: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("harap kosong setelah delete, dapat %d", len(list))
	}

	// judul kosong ditolak
	if _, err := service.CreateTask(owner, ""); !errorsIs(err, ErrEmptyTitle) {
		t.Fatalf("harap ErrEmptyTitle, dapat %v", err)
	}
}

func TestTaskStatusAndPositionWorkflow(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	service := NewService(repo)
	owner := "user-1"

	first, err := service.CreateTask(owner, "First")
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.CreateTask(owner, "Second")
	if err != nil {
		t.Fatal(err)
	}
	third, err := service.CreateTask(owner, "Third")
	if err != nil {
		t.Fatal(err)
	}

	if first.Position != 0 || second.Position != 1 || third.Position != 2 {
		t.Fatalf("new task positions = %d, %d, %d; want 0, 1, 2", first.Position, second.Position, third.Position)
	}

	second = assignTaskToSprintForTest(t, service, second)
	second, err = service.UpdateTask(second.ID, owner, UpdateRequest{Status: statusPtr(TaskStatusInProgress)})
	if err != nil {
		t.Fatal(err)
	}
	if second.Status != TaskStatusInProgress || second.Position != 0 {
		t.Fatalf("moved task = %+v; want in_progress at position 0", second)
	}

	fourth, err := service.CreateTask(owner, "Fourth")
	if err != nil {
		t.Fatal(err)
	}
	if fourth.Position != 2 {
		t.Fatalf("new todo position = %d; want 2", fourth.Position)
	}

	zero := int64(0)
	third = assignTaskToSprintForTest(t, service, third)
	third, err = service.UpdateTask(third.ID, owner, UpdateRequest{
		Status:   statusPtr(TaskStatusInProgress),
		Position: &zero,
	})
	if err != nil {
		t.Fatal(err)
	}
	second, err = repo.GetTaskByID(second.ID, owner)
	if err != nil {
		t.Fatal(err)
	}
	if third.Position != 0 || second.Position != 1 {
		t.Fatalf("cross-status reorder positions = %d, %d; want 0, 1", third.Position, second.Position)
	}

	zero = 0
	second, err = service.UpdateTask(second.ID, owner, UpdateRequest{Position: &zero})
	if err != nil {
		t.Fatal(err)
	}
	third, err = repo.GetTaskByID(third.ID, owner)
	if err != nil {
		t.Fatal(err)
	}
	if second.Position != 0 || third.Position != 1 {
		t.Fatalf("same-status reorder positions = %d, %d; want 0, 1", second.Position, third.Position)
	}

	first = assignTaskToSprintForTest(t, service, first)
	first, err = service.UpdateTask(first.ID, owner, UpdateRequest{Status: statusPtr(TaskStatusDone)})
	if err != nil {
		t.Fatal(err)
	}
	if first.Status != TaskStatusDone || first.Position != 0 {
		t.Fatalf("completed task = %+v; want done at position 0", first)
	}

	updated, err := service.ListTasks(owner)
	if err != nil {
		t.Fatal(err)
	}
	wantIDs := []string{fourth.ID, second.ID, third.ID, first.ID}
	if len(updated) != len(wantIDs) {
		t.Fatalf("listed %d tasks; want %d", len(updated), len(wantIDs))
	}
	for i, wantID := range wantIDs {
		if updated[i].ID != wantID {
			t.Fatalf("task at list index %d = %q; want %q", i, updated[i].ID, wantID)
		}
	}
}

func TestCreateTaskInStatus(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))

	if _, err := service.CreateTaskInStatus("user-1", "Started task", TaskStatusInProgress); !errorsIs(err, ErrTaskRequiresSprint) {
		t.Fatalf("create non-Todo task without sprint error = %v; want ErrTaskRequiresSprint", err)
	}
	task := createPersonalTaskInStatusForTest(t, service, "user-1", "Started task", TaskStatusInProgress)
	if task.Status != TaskStatusInProgress || task.Position != 0 {
		t.Fatalf("created task = %+v; want in_progress at position 0", task)
	}

	if _, err := service.CreateTaskInStatus("user-1", "Invalid task", TaskStatus("blocked")); !errorsIs(err, ErrInvalidStatus) {
		t.Fatalf("invalid create status error = %v; want ErrInvalidStatus", err)
	}
}

func TestCreateTaskWithMarkdownDetails(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))

	task, err := service.CreateTaskWithDetailsInStatus(
		"user-1",
		"Task with details",
		"## Notes\n\n- First item",
		TaskStatusTodo,
	)
	if err != nil {
		t.Fatal(err)
	}
	if task.Details != "## Notes\n\n- First item" {
		t.Fatalf("created details = %q", task.Details)
	}
	listed, err := service.ListTasks("user-1")
	if err != nil || len(listed) != 1 || listed[0].Details != task.Details {
		t.Fatalf("listed task = %+v, err=%v; want persisted details", listed, err)
	}
}

func TestTaskScheduleCreateUpdateAndValidation(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	originalNow := Now
	Now = func() string { return "2026-12-10T00:00:00Z" }
	t.Cleanup(func() { Now = originalNow })

	startedAt := "2026-12-09T10:30:00+07:00"
	dueDate := "2026-12-11T12:00:00+07:00"
	task, err := service.CreateTaskInWorkspaceWithSchedule(
		"user-1", mustPersonalWorkspaceID(t, service, "user-1"),
		"Scheduled task", "", TaskStatusTodo, nil, &startedAt, &dueDate, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if task.StartedAt == nil || *task.StartedAt != "2026-12-09T03:30:00Z" ||
		task.DueDate == nil || *task.DueDate != "2026-12-11T05:00:00Z" {
		t.Fatalf("created schedule = started %v, due date %v", task.StartedAt, task.DueDate)
	}

	newStartedAt := "2026-12-10T06:00:00Z"
	updated, err := service.UpdateTask(task.ID, "user-1", UpdateRequest{
		StartedAt: NullableString{Set: true, Value: &newStartedAt},
		DueDate:   NullableString{Set: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.StartedAt == nil || *updated.StartedAt != newStartedAt || updated.DueDate != nil {
		t.Fatalf("updated schedule = started %v, due date %v", updated.StartedAt, updated.DueDate)
	}

	taskWithoutStart, err := service.CreateTaskInWorkspaceWithSchedule(
		"user-1", task.WorkspaceID, "Not started", "", TaskStatusTodo, nil, nil, nil, nil,
	)
	if err != nil || taskWithoutStart.StartedAt != nil {
		t.Fatalf("task without start = %+v, err=%v; want nil start", taskWithoutStart, err)
	}
	cleared, err := service.UpdateTask(task.ID, "user-1", UpdateRequest{
		StartedAt: NullableString{Set: true},
	})
	if err != nil || cleared.StartedAt != nil {
		t.Fatalf("cleared start = %+v, err=%v; want nil start", cleared, err)
	}

	if _, err := service.CreateTaskInWorkspaceWithSchedule(
		"user-1", task.WorkspaceID, "Invalid date", "", TaskStatusTodo, nil, strPtr("not-a-date"), nil, nil,
	); !errorsIs(err, ErrInvalidTaskDateTime) {
		t.Fatalf("invalid create date error = %v; want ErrInvalidTaskDateTime", err)
	}
	invalidEnd := "not-a-date"
	if _, err := service.CreateTaskInWorkspaceWithSchedule(
		"user-1", task.WorkspaceID, "Invalid end", "", TaskStatusTodo, nil, &startedAt, &invalidEnd, nil,
	); !errorsIs(err, ErrInvalidTaskDateTime) {
		t.Fatalf("invalid due date error = %v; want ErrInvalidTaskDateTime", err)
	}
	invalidStart := "invalid"
	if _, err := service.UpdateTask(task.ID, "user-1", UpdateRequest{
		StartedAt: NullableString{Set: true, Value: &invalidStart},
	}); !errorsIs(err, ErrInvalidTaskDateTime) {
		t.Fatalf("invalid update start error = %v; want ErrInvalidTaskDateTime", err)
	}
}

func TestDeleteTaskCompactsStatusPositions(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))

	first, err := service.CreateTask("user-1", "First")
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.CreateTask("user-1", "Second")
	if err != nil {
		t.Fatal(err)
	}
	third, err := service.CreateTask("user-1", "Third")
	if err != nil {
		t.Fatal(err)
	}
	if err := service.DeleteTask(second.ID, "user-1"); err != nil {
		t.Fatal(err)
	}

	tasks, err := service.ListTasks("user-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 2 || tasks[0].ID != first.ID || tasks[1].ID != third.ID ||
		tasks[0].Position != 0 || tasks[1].Position != 1 {
		t.Fatalf("tasks after delete = %+v; want positions 0 and 1", tasks)
	}
}

func TestUpdateTaskRejectsInvalidWorkflowFields(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	service := NewService(repo)
	task, err := service.CreateTask("user-1", "Valid task")
	if err != nil {
		t.Fatal(err)
	}

	invalidStatus := TaskStatus("blocked")
	if _, err := service.UpdateTask(task.ID, "user-1", UpdateRequest{Status: &invalidStatus}); !errorsIs(err, ErrInvalidStatus) {
		t.Fatalf("invalid status error = %v; want ErrInvalidStatus", err)
	}
	negativePosition := int64(-1)
	if _, err := service.UpdateTask(task.ID, "user-1", UpdateRequest{Position: &negativePosition}); !errorsIs(err, ErrInvalidPosition) {
		t.Fatalf("negative position error = %v; want ErrInvalidPosition", err)
	}

	got, err := repo.GetTaskByID(task.ID, "user-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != TaskStatusTodo || got.Position != 0 {
		t.Fatalf("invalid update changed task: %+v", got)
	}
}

func TestNoSprintTaskStatusIsLockedUntilSprintAssignment(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	service := NewService(repo)
	task, err := service.CreateTask("user-1", "Backlog task")
	if err != nil {
		t.Fatal(err)
	}

	inProgress := TaskStatusInProgress
	if _, err := service.UpdateTaskByID("user-1", task.ID, UpdateRequest{Status: &inProgress}); !errorsIs(err, ErrTaskRequiresSprint) {
		t.Fatalf("no-sprint status update error = %v; want ErrTaskRequiresSprint", err)
	}
	if _, err := service.CreateTaskInStatus("user-1", "Invalid backlog task", TaskStatusDone); !errorsIs(err, ErrTaskRequiresSprint) {
		t.Fatalf("no-sprint create status error = %v; want ErrTaskRequiresSprint", err)
	}

	assigned := assignTaskToSprintForTest(t, service, task)
	updated, err := service.UpdateTaskByID("user-1", assigned.ID, UpdateRequest{Status: &inProgress})
	if err != nil || updated.Status != TaskStatusInProgress {
		t.Fatalf("assigned status update = %+v, err=%v; want in_progress", updated, err)
	}
	backlog, err := repo.SetSprintInWorkspace(updated.ID, updated.WorkspaceID, nil, Now())
	if err != nil || backlog.Status != TaskStatusTodo || backlog.SprintID != nil || backlog.CompletedAt != nil {
		t.Fatalf("sprint removal = %+v, err=%v; want Todo without sprint", backlog, err)
	}
}

func TestArchiveExpiredTasksUsesPerUserRetention(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	service := NewService(repo)

	defaultRetentionTask := createPersonalTaskInStatusForTest(t, service, "user-1", "Default retention", TaskStatusDone)
	customRetentionTask := createPersonalTaskInStatusForTest(t, service, "user-2", "Custom retention", TaskStatusDone)
	now := time.Date(2026, 1, 20, 12, 0, 0, 0, time.UTC)
	completed := now.Add(-8 * 24 * time.Hour).Format(time.RFC3339)
	for _, task := range []*Task{defaultRetentionTask, customRetentionTask} {
		task.CompletedAt = &completed
		if err := repo.setTask(task); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.SaveArchiveSettings("user-2", ArchiveSettings{ArchiveAfterDays: 30}, now.Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}

	archived, err := service.ArchiveExpiredTasks(context.Background(), now)
	if err != nil {
		t.Fatal(err)
	}
	if archived != 1 {
		t.Fatalf("archived tasks = %d; want 1", archived)
	}
	userOneArchive, err := service.ListArchivedTasks("user-1")
	if err != nil || len(userOneArchive) != 1 || userOneArchive[0].ID != defaultRetentionTask.ID {
		t.Fatalf("user 1 archive = %+v, err=%v; want default-retention task", userOneArchive, err)
	}
	userTwoTasks, err := service.ListTasks("user-2")
	if err != nil || len(userTwoTasks) != 1 || userTwoTasks[0].ID != customRetentionTask.ID {
		t.Fatalf("user 2 active tasks = %+v, err=%v; want custom-retention task", userTwoTasks, err)
	}
}

func TestManualArchiveAndRestore(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	service := NewService(repo)
	originalNow := Now
	Now = func() string { return "2026-01-20T12:00:00Z" }
	t.Cleanup(func() { Now = originalNow })

	done := createPersonalTaskInStatusForTest(t, service, "user-1", "Done task", TaskStatusDone)
	doneAfter := createPersonalTaskInStatusForTest(t, service, "user-1", "Done task after", TaskStatusDone)
	todo, err := service.CreateTask("user-1", "Todo task")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.ArchiveTask(todo.ID, "user-1"); !errorsIs(err, ErrTaskNotDone) {
		t.Fatalf("archive todo error = %v; want ErrTaskNotDone", err)
	}
	archived, err := service.ArchiveTask(done.ID, "user-1")
	if err != nil {
		t.Fatal(err)
	}
	if archived.ArchivedAt == nil || *archived.ArchivedAt != Now() {
		t.Fatalf("archived task timestamp = %v; want %q", archived.ArchivedAt, Now())
	}
	active, err := service.ListTasks("user-1")
	if err != nil || len(active) != 2 {
		t.Fatalf("active tasks after archive = %+v, err=%v", active, err)
	}
	activeDone, err := repo.GetTaskByID(doneAfter.ID, "user-1")
	if err != nil || activeDone.Position != 0 {
		t.Fatalf("remaining done task = %+v, err=%v; want position 0", activeDone, err)
	}
	archives, err := service.ListArchivedTasks("user-1")
	if err != nil || len(archives) != 1 || archives[0].ID != done.ID {
		t.Fatalf("archive list = %+v, err=%v", archives, err)
	}

	Now = func() string { return "2026-01-21T12:00:00Z" }
	restored, err := service.RestoreTask(done.ID, "user-1")
	if err != nil {
		t.Fatal(err)
	}
	if restored.ArchivedAt != nil || restored.CompletedAt == nil || *restored.CompletedAt != Now() {
		t.Fatalf("restored task timestamps = archived:%v completed:%v", restored.ArchivedAt, restored.CompletedAt)
	}
	if restored.Position != 1 {
		t.Fatalf("restored position = %d; want 1", restored.Position)
	}
}

func TestArchivedTasksAreListedNewestFirst(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	now := "2026-01-20T12:00:00Z"
	originalNow := Now
	Now = func() string { return now }
	t.Cleanup(func() { Now = originalNow })

	var tasks []*Task
	for _, title := range []string{"First", "Second", "Third"} {
		task := createPersonalTaskInStatusForTest(t, service, "user-1", title, TaskStatusDone)
		tasks = append(tasks, task)
	}

	archiveTimes := []string{
		"2026-01-21T12:00:00Z",
		"2026-01-22T12:00:00Z",
		"2026-01-23T12:00:00Z",
	}
	for i, task := range tasks {
		now = archiveTimes[i]
		if _, err := service.ArchiveTask(task.ID, "user-1"); err != nil {
			t.Fatal(err)
		}
	}
	archives, err := service.ListArchivedTasks("user-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(archives) != 3 || archives[0].ID != tasks[2].ID ||
		archives[1].ID != tasks[1].ID || archives[2].ID != tasks[0].ID {
		t.Fatalf("archive order = %+v; want newest first", archives)
	}
}

func TestEnsureCollectionsIsIdempotentAndPreservesTasks(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	service := NewService(repo)
	task, err := service.CreateTask("user-1", "Persisted task")
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := repo.EnsureCollections(); err != nil {
			t.Fatalf("ensure collections: %v", err)
		}
	}
	tasks, err := repo.ListTasks("user-1")
	if err != nil || len(tasks) != 1 || tasks[0].ID != task.ID {
		t.Fatalf("tasks after ensuring collections = %+v, err=%v", tasks, err)
	}
}

func TestArchiveSettingsDefaultPerUserAndValidation(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))

	defaultSettings, err := service.GetArchiveSettings("user-1")
	if err != nil || defaultSettings.ArchiveAfterDays != DefaultArchiveAfterDays {
		t.Fatalf("default settings = %+v, err=%v", defaultSettings, err)
	}
	updated, err := service.UpdateArchiveSettings("user-1", ArchiveSettings{ArchiveAfterDays: 30})
	if err != nil || updated.ArchiveAfterDays != 30 {
		t.Fatalf("updated settings = %+v, err=%v", updated, err)
	}
	otherUser, err := service.GetArchiveSettings("user-2")
	if err != nil || otherUser.ArchiveAfterDays != DefaultArchiveAfterDays {
		t.Fatalf("other user settings = %+v, err=%v", otherUser, err)
	}
	if _, err := service.UpdateArchiveSettings("user-1", ArchiveSettings{ArchiveAfterDays: 0}); !errorsIs(err, ErrInvalidArchiveAfterDays) {
		t.Fatalf("zero-day settings error = %v; want ErrInvalidArchiveAfterDays", err)
	}
}

func TestEnsureCollectionsDoesNotChangeExistingCollectionDocuments(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	service := NewService(repo)
	newTask, err := service.CreateTask("user-1", "Tugas baru")
	if err != nil {
		t.Fatalf("buat task: %v", err)
	}
	if err := repo.EnsureCollections(); err != nil {
		t.Fatalf("ensure collections ulang: %v", err)
	}
	tasks, err := repo.ListTasks("user-1")
	if err != nil {
		t.Fatalf("baca task setelah ensure ulang: %v", err)
	}
	if len(tasks) != 1 || tasks[0].ID != newTask.ID {
		t.Fatalf("task berubah setelah ensure ulang: %+v", tasks)
	}
}

func errorsIs(err, target error) bool {
	return err == target
}

func strPtr(s string) *string            { return &s }
func statusPtr(s TaskStatus) *TaskStatus { return &s }

func mustPersonalWorkspaceID(t *testing.T, service *Service, userID string) string {
	t.Helper()
	workspace, err := service.PersonalWorkspace(userID)
	if err != nil {
		t.Fatal(err)
	}
	return workspace.ID
}

func TestArchiveExpiredTasksHonorsCanceledContext(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	archived, err := repo.ArchiveExpiredTasks(ctx, time.Now())
	if !errorsIs(err, context.Canceled) {
		t.Fatalf("ArchiveExpiredTasks error = %v, want context canceled", err)
	}
	if archived != 0 {
		t.Fatalf("archived = %d, want 0", archived)
	}
}

func TestStatusChangeOutboxIsAtomicAndDeletedWithTask(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	service := NewService(repo)

	workspace, err := service.PersonalWorkspace("user-1")
	if err != nil {
		t.Fatal(err)
	}
	task, err := service.CreateTaskInWorkspace(
		"user-1", workspace.ID, "Status event task", "", TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	task = assignTaskToSprintForTest(t, service, task)

	review, err := service.CreateTaskGroup("user-1", "Review")
	if err != nil {
		t.Fatal(err)
	}
	reviewStatus := TaskStatus(review.ID)
	updated, err := service.UpdateTaskByID("user-1", task.ID, UpdateRequest{Status: &reviewStatus})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != reviewStatus {
		t.Fatalf("status = %q, want %q", updated.Status, reviewStatus)
	}

	store := collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
	result, err := store.Search(context.Background(), taskStatusOutboxCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{
			{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspace.ID},
			{Field: "task_id", Op: collectionstore.OpEqual, Value: task.ID},
		},
		Limit: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Documents) != 1 {
		t.Fatalf("status events = %d, want 1", len(result.Documents))
	}
	event := result.Documents[0].Metadata
	if event["before_status"] != "todo" || event["after_status"] != string(reviewStatus) ||
		event["before_is_done"] != false || event["after_is_done"] != false {
		t.Fatalf("status event metadata = %+v", event)
	}

	title := "Title changed only"
	if _, err := service.UpdateTaskByID("user-1", task.ID, UpdateRequest{Title: &title}); err != nil {
		t.Fatal(err)
	}
	result, err = store.Search(context.Background(), taskStatusOutboxCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{
			{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspace.ID},
			{Field: "task_id", Op: collectionstore.OpEqual, Value: task.ID},
		},
		Limit: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Documents) != 1 {
		t.Fatalf("non-status update created event; events = %d", len(result.Documents))
	}

	if err := service.DeleteTaskByID("user-1", task.ID); err != nil {
		t.Fatal(err)
	}
	result, err = store.Search(context.Background(), taskStatusOutboxCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{
			{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspace.ID},
			{Field: "task_id", Op: collectionstore.OpEqual, Value: task.ID},
		},
		Limit: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Documents) != 0 {
		t.Fatalf("status events remain after task delete = %d", len(result.Documents))
	}
}

func TestStatusProjectionBatchIsIdempotent(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	service := NewService(repo)
	workspace, err := service.PersonalWorkspace("user-1")
	if err != nil {
		t.Fatal(err)
	}
	task, err := service.CreateTaskInWorkspace(
		"user-1", workspace.ID, "Projection task", "", TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	task = assignTaskToSprintForTest(t, service, task)

	inProgress := TaskStatusInProgress
	task, err = service.UpdateTaskByID("user-1", task.ID, UpdateRequest{Status: &inProgress})
	if err != nil {
		t.Fatal(err)
	}
	done := TaskStatusDone
	task, err = service.UpdateTaskByID("user-1", task.ID, UpdateRequest{Status: &done})
	if err != nil {
		t.Fatal(err)
	}

	processed, err := ProcessStatusOutboxBatch(context.Background(), db, 50)
	if err != nil {
		t.Fatal(err)
	}
	if processed != 2 {
		t.Fatalf("processed events = %d, want 2", processed)
	}

	store := collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
	stateRecord, err := store.Get(context.Background(), taskStatusTaskStateCollection,
		statusTaskStateDocumentID(workspace.ID, task.ID))
	if err != nil {
		t.Fatal(err)
	}
	var state StatusTaskState
	if err := json.Unmarshal(stateRecord.Payload, &state); err != nil {
		t.Fatal(err)
	}
	if state.FirstStartedAt == nil || state.FirstCompletedAt == nil {
		t.Fatalf("state missing start/completion: %+v", state)
	}

	projectionRecord, err := store.Get(context.Background(), taskStatusProjectionCollection, workspace.ID)
	if err != nil {
		t.Fatal(err)
	}
	var projection StatusProjection
	if err := json.Unmarshal(projectionRecord.Payload, &projection); err != nil {
		t.Fatal(err)
	}
	if projection.LastUpdatedAt == "" || projection.LastProcessedAt == "" {
		t.Fatalf("projection freshness missing: %+v", projection)
	}

	processedAgain, err := ProcessStatusOutboxBatch(context.Background(), db, 50)
	if err != nil {
		t.Fatal(err)
	}
	if processedAgain != 2 {
		t.Fatalf("second batch processed = %d, want 2 (events are retried but deduplicated)", processedAgain)
	}
	dailyResult, err := store.Search(context.Background(), taskStatusDailyCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{
			{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspace.ID},
		},
		Limit: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(dailyResult.Documents) != 1 {
		t.Fatalf("daily projections = %d, want 1", len(dailyResult.Documents))
	}
	var daily StatusDailyProjection
	if err := json.Unmarshal(dailyResult.Documents[0].Payload, &daily); err != nil {
		t.Fatal(err)
	}
	if daily.ThroughputCount != 1 {
		t.Fatalf("throughput count = %d, want 1", daily.ThroughputCount)
	}

	if err := service.DeleteTaskByID("user-1", task.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(context.Background(), taskStatusTaskStateCollection,
		statusTaskStateDocumentID(workspace.ID, task.ID)); !errors.Is(err, collectionstore.ErrDocumentFound) {
		t.Fatalf("task state remained after delete: %v", err)
	}
}

func TestInsightsReportUsesProjectionAndSnapshot(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	service := NewService(repo)
	workspace, err := service.PersonalWorkspace("user-1")
	if err != nil {
		t.Fatal(err)
	}
	task, err := service.CreateTaskInWorkspace(
		"user-1", workspace.ID, "Insights task", "", TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	task = assignTaskToSprintForTest(t, service, task)
	inProgress := TaskStatusInProgress
	if _, err := service.UpdateTaskByID("user-1", task.ID, UpdateRequest{Status: &inProgress}); err != nil {
		t.Fatal(err)
	}
	done := TaskStatusDone
	if _, err := service.UpdateTaskByID("user-1", task.ID, UpdateRequest{Status: &done}); err != nil {
		t.Fatal(err)
	}
	if _, err := ProcessStatusOutboxBatch(context.Background(), db, 50); err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()
	startTime := time.Date(now.Year(), now.Month(), now.Day()-2, 0, 0, 0, 0, time.UTC)
	start := startTime.Format(time.RFC3339)
	end := now.Format(time.RFC3339)
	report, err := service.InsightsReport("user-1", workspace.ID, start, end)
	if err != nil {
		t.Fatal(err)
	}
	if report.Snapshot.ActiveTotal != 1 {
		t.Fatalf("active total = %d, want 1", report.Snapshot.ActiveTotal)
	}
	if report.Snapshot.StatusCounts[string(done)] != 1 {
		t.Fatalf("done count = %d, want 1", report.Snapshot.StatusCounts[string(done)])
	}
	if len(report.Groups) != 3 || report.Groups[2].ID != "done" || report.Groups[2].Name != "Done" {
		t.Fatalf("report groups = %+v, want ordered workflow groups with Done last", report.Groups)
	}
	if report.Throughput != 1 {
		t.Fatalf("throughput = %d, want 1", report.Throughput)
	}
	if len(report.ThroughputByDay) != 3 {
		t.Fatalf("daily throughput points = %d, want 3: %+v", len(report.ThroughputByDay), report.ThroughputByDay)
	}
	if report.ThroughputByDay[0].BucketDate != startTime.Format(time.DateOnly) ||
		report.ThroughputByDay[0].ThroughputCount != 0 ||
		report.ThroughputByDay[1].ThroughputCount != 0 ||
		report.ThroughputByDay[2].BucketDate != now.Format(time.DateOnly) ||
		report.ThroughputByDay[2].ThroughputCount != 1 {
		t.Fatalf("daily throughput = %+v, want zero-filled range with one completion today", report.ThroughputByDay)
	}
	if !report.HistoryAvailable || report.ProjectionUpdatedAt == nil {
		t.Fatalf("projection freshness missing: %+v", report)
	}
	if report.CycleTaskCount != 1 || report.CycleMedianSeconds < 0 {
		t.Fatalf("cycle report = %+v", report)
	}

	if _, err := service.InsightsReport("other-user", workspace.ID, start, end); !errors.Is(err, workspaces.ErrWorkspaceNotFound) {
		t.Fatalf("non-member report error = %v, want workspace not found", err)
	}
	if _, err := service.InsightsReport("user-1", workspace.ID, end, start); !errors.Is(err, ErrInvalidInsightsPeriod) {
		t.Fatalf("invalid period error = %v, want ErrInvalidInsightsPeriod", err)
	}
}

func TestInsightsReportHasEmptyDailySeriesWithoutHistory(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	workspace, err := service.PersonalWorkspace("user-1")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	start := now.AddDate(0, 0, -2).Format(time.RFC3339)
	report, err := service.InsightsReport(
		"user-1", workspace.ID, start, now.Format(time.RFC3339),
	)
	if err != nil {
		t.Fatal(err)
	}
	if report.HistoryAvailable {
		t.Fatal("history is available without a status projection")
	}
	if report.Throughput != 0 || len(report.ThroughputByDay) != 0 {
		t.Fatalf("throughput report without history = %+v", report)
	}
	tooLongStart := now.AddDate(-3, 0, 0).Format(time.RFC3339)
	if _, err := service.InsightsReport(
		"user-1", workspace.ID, tooLongStart, now.Format(time.RFC3339),
	); !errors.Is(err, ErrInvalidInsightsPeriod) {
		t.Fatalf("period over two years error = %v, want ErrInvalidInsightsPeriod", err)
	}
}

func TestSprintBurndownReportHidesFuturePeriods(t *testing.T) {
	oldNow := Now
	Now = func() string { return "2026-03-05T12:00:00Z" }
	t.Cleanup(func() { Now = oldNow })

	db := testDB(t)
	service := NewService(NewRepository(db))
	workspace, err := service.PersonalWorkspace("user-1")
	if err != nil {
		t.Fatal(err)
	}
	task, err := service.CreateTaskInWorkspace(
		"user-1", workspace.ID, "Burndown task", "", TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	assignTaskToSprintForTest(t, service, task)
	if _, err := ProcessSprintBurndownOutboxBatch(context.Background(), db, 50); err != nil {
		t.Fatal(err)
	}

	for _, period := range [][2]string{
		{"2026-03-01", "2026-03-06"},
		{"2026-03-06", "2026-03-07"},
	} {
		report, err := service.SprintBurndownReport(
			"user-1", workspace.ID, "test-sprint", period[0], period[1],
		)
		if err != nil {
			t.Fatalf("future report for %s through %s: %v", period[0], period[1], err)
		}
		if report.HistoryAvailable || report.IncludesSyntheticStarterActivity ||
			report.HistoryAvailableFrom != nil {
			t.Fatalf("future report exposes history: %+v", report)
		}
		for _, point := range report.Points {
			if point.Remaining != nil || point.Completed != nil || point.TotalScope != nil {
				t.Fatalf("future report contains synthetic point values: %+v", point)
			}
		}
	}

	current, err := service.SprintBurndownReport(
		"user-1", workspace.ID, "test-sprint", "2026-03-01", "2026-03-05",
	)
	if err != nil {
		t.Fatal(err)
	}
	if !current.HistoryAvailable {
		t.Fatalf("current-period history became unavailable: %+v", current)
	}
	lastPoint := current.Points[len(current.Points)-1]
	if lastPoint.TotalScope == nil || *lastPoint.TotalScope != 1 ||
		lastPoint.Completed == nil || *lastPoint.Completed != 0 ||
		lastPoint.Remaining == nil || *lastPoint.Remaining != 1 {
		t.Fatalf("current-period point = %+v, want total=1 completed=0 remaining=1", lastPoint)
	}
}
