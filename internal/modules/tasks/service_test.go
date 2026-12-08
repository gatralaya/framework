package tasks

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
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
	store := collectionstore.New(db)
	if _, err := store.EnsureCollection(context.Background(), collectionstore.GlobalCollectionSpecs()[0]); err != nil {
		t.Fatalf("buat koleksi users: %v", err)
	}
	repo := NewRepository(db)
	if err := repo.RunMigrations(); err != nil {
		t.Fatalf("migrasi: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestLegacyStatusMigrationPreservesTasksAndSeedsGroups(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("buka db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.Exec(`
		CREATE TABLE tasks (
			id TEXT PRIMARY KEY,
			owner_id TEXT NOT NULL,
			title TEXT NOT NULL,
			details TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'todo' CHECK (status IN ('todo', 'in_progress', 'done')),
			position INTEGER NOT NULL DEFAULT 0,
			completed_at TEXT,
			archived_at TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("buat skema lama: %v", err)
	}
	_, err = db.Exec(`
		INSERT INTO tasks (
			id, owner_id, title, details, status, position, completed_at, archived_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, NULL, NULL, ?, ?)
	`, "task-1", "owner-1", "Task lama", "", "todo", 0, "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatalf("isi task lama: %v", err)
	}

	repo := NewRepository(db)
	if err := repo.RunMigrations(); err != nil {
		t.Fatalf("migrasi: %v", err)
	}

	tasks, err := repo.ListTasks("owner-1")
	if err != nil {
		t.Fatalf("list task: %v", err)
	}
	if len(tasks) != 1 || tasks[0].ID != "task-1" {
		t.Fatalf("task lama hilang setelah migrasi: %+v", tasks)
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
	task, err := service.CreateTaskInStatus(owner, "Review me", TaskStatus(review.ID))
	if err != nil {
		t.Fatalf("create task in custom group: %v", err)
	}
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
	if task.Title != "Belajar Go" || task.Details != "" || task.Status != TaskStatusTodo || task.Position != 0 || task.OwnerID != owner {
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

	task, err := service.CreateTaskInStatus("user-1", "Started task", TaskStatusInProgress)
	if err != nil {
		t.Fatal(err)
	}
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
		TaskStatusInProgress,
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

func TestArchiveExpiredTasksUsesPerUserRetention(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	service := NewService(repo)

	defaultRetentionTask, err := service.CreateTaskInStatus("user-1", "Default retention", TaskStatusDone)
	if err != nil {
		t.Fatal(err)
	}
	customRetentionTask, err := service.CreateTaskInStatus("user-2", "Custom retention", TaskStatusDone)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 20, 12, 0, 0, 0, time.UTC)
	completed := now.Add(-8 * 24 * time.Hour).Format(time.RFC3339)
	for _, task := range []*Task{defaultRetentionTask, customRetentionTask} {
		if _, err := db.Exec(`UPDATE tasks SET completed_at = ? WHERE id = ?`, completed, task.ID); err != nil {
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

	done, err := service.CreateTaskInStatus("user-1", "Done task", TaskStatusDone)
	if err != nil {
		t.Fatal(err)
	}
	doneAfter, err := service.CreateTaskInStatus("user-1", "Done task after", TaskStatusDone)
	if err != nil {
		t.Fatal(err)
	}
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
		task, err := service.CreateTaskInStatus("user-1", title, TaskStatusDone)
		if err != nil {
			t.Fatal(err)
		}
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

func TestRunMigrationsAddsArchiveColumnsAndBackfillsCompletion(t *testing.T) {
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "archive-legacy.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.Exec(`
CREATE TABLE tasks (
    id TEXT PRIMARY KEY,
    owner_id TEXT NOT NULL,
    title TEXT NOT NULL,
    details TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
INSERT INTO tasks (id, owner_id, title, status, created_at, updated_at)
VALUES
    ('done-task', 'user-1', 'Done', 'done', '2026-01-01T00:00:00Z', '2026-01-03T00:00:00Z'),
    ('todo-task', 'user-1', 'Todo', 'todo', '2026-01-01T00:00:00Z', '2026-01-02T00:00:00Z');
`)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db)
	if err := repo.RunMigrations(); err != nil {
		t.Fatalf("migrate archive columns: %v", err)
	}
	tasks, err := repo.ListTasks("user-1")
	if err != nil || len(tasks) != 2 {
		t.Fatalf("migrated active tasks = %+v, err=%v", tasks, err)
	}
	done, err := repo.GetTaskByID("done-task", "user-1")
	if err != nil || done.CompletedAt == nil || *done.CompletedAt != "2026-01-03T00:00:00Z" {
		t.Fatalf("migrated completed task = %+v, err=%v", done, err)
	}
	if done.ArchivedAt != nil {
		t.Fatalf("migrated task unexpectedly archived at %v", done.ArchivedAt)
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

func TestRunMigrationsResetsLegacyTasksOnce(t *testing.T) {
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "legacy.db"))
	if err != nil {
		t.Fatalf("buka db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.Exec(`
CREATE TABLE app_settings (key TEXT PRIMARY KEY, value TEXT NOT NULL);
INSERT INTO app_settings (key, value) VALUES ('keep', 'untouched');
CREATE TABLE tasks (
    id TEXT PRIMARY KEY,
    owner_id TEXT NOT NULL,
    title TEXT NOT NULL,
    done INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
INSERT INTO tasks (id, owner_id, title, created_at, updated_at)
VALUES ('task-1', 'user-1', 'Tugas lama', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z');
`)
	if err != nil {
		t.Fatalf("buat skema lama: %v", err)
	}

	repo := NewRepository(db)
	if err := repo.RunMigrations(); err != nil {
		t.Fatalf("migrasi skema lama: %v", err)
	}
	if err := repo.RunMigrations(); err != nil {
		t.Fatalf("migrasi ulang skema lama: %v", err)
	}
	tasks, err := repo.ListTasks("user-1")
	if err != nil {
		t.Fatalf("baca tasks setelah reset: %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("data legacy tasks seharusnya dihapus: %+v", tasks)
	}
	var keptValue string
	if err := db.QueryRow(`SELECT value FROM app_settings WHERE key = 'keep'`).Scan(&keptValue); err != nil {
		t.Fatalf("data tabel lain hilang: %v", err)
	}
	if keptValue != "untouched" {
		t.Fatalf("nilai tabel lain berubah: %q", keptValue)
	}
	service := NewService(repo)
	newTask, err := service.CreateTask("user-1", "Tugas baru")
	if err != nil {
		t.Fatalf("buat task setelah reset: %v", err)
	}
	if err := repo.RunMigrations(); err != nil {
		t.Fatalf("migrasi ulang skema baru: %v", err)
	}
	tasks, err = repo.ListTasks("user-1")
	if err != nil {
		t.Fatalf("baca task setelah migrasi ulang: %v", err)
	}
	if len(tasks) != 1 || tasks[0].ID != newTask.ID {
		t.Fatalf("task baru terhapus pada migrasi ulang: %+v", tasks)
	}
}

func errorsIs(err, target error) bool {
	return err == target
}

func strPtr(s string) *string            { return &s }
func statusPtr(s TaskStatus) *TaskStatus { return &s }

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
