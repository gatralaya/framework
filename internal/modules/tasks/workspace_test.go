package tasks

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/modules/workspaces"
	_ "modernc.org/sqlite"
)

func testServiceWithUsers(t *testing.T, users ...UserRef) (*sql.DB, *Service) {
	t.Helper()
	db := testDB(t)
	if len(users) == 0 {
		return db, NewService(NewRepository(db))
	}
	store := collectionstore.New(db)
	for _, user := range users {
		if _, err := store.Insert(context.Background(), collectionstore.UsersCollection, collectionstore.Document{
			ID: user.ID, Payload: []byte(user.Email), ContentType: "text/plain",
			Metadata: map[string]any{"email": user.Email, "email_norm": strings.ToLower(user.Email)},
		}); err != nil {
			t.Fatalf("isi users: %v", err)
		}
	}
	return db, NewService(NewRepository(db))
}

func joinWorkspace(
	t *testing.T,
	service *workspaces.Service,
	ownerID, workspaceID, email, userID string,
) *workspaces.Workspace {
	t.Helper()
	invitation, err := service.InviteWorkspaceMember(ownerID, workspaceID, email)
	if err != nil {
		t.Fatalf("undang anggota: %v", err)
	}
	workspace, err := service.AcceptWorkspaceInvitation(userID, invitation.ID, invitation.Token)
	if err != nil {
		t.Fatalf("terima undangan: %v", err)
	}
	return workspace
}

func TestTaskWorkspaceAccessAndPermissions(t *testing.T) {
	db, service := testServiceWithUsers(t,
		UserRef{ID: "owner", Email: "owner@example.com"},
		UserRef{ID: "member", Email: "member@example.com"},
		UserRef{ID: "outsider", Email: "outsider@example.com"},
	)
	workspaceService := workspaces.NewService(workspaces.NewRepository(db))
	shared, err := workspaceService.CreateWorkspace("owner", "Tim Produk")
	if err != nil {
		t.Fatal(err)
	}
	joinWorkspace(t, workspaceService, "owner", shared.ID, "member@example.com", "member")

	task, err := service.CreateTaskInWorkspace("owner", shared.ID, "Bahasa", "", TaskStatusTodo, nil)
	if err != nil {
		t.Fatalf("buat task workspace: %v", err)
	}
	if task.CreatedByID != "owner" || task.WorkspaceID != shared.ID {
		t.Fatalf("task workspace salah: %+v", task)
	}

	if _, _, err := service.ListTasksInWorkspace("outsider", shared.ID); !errors.Is(err, ErrWorkspaceNotFound) {
		t.Fatalf("bukan anggota list task = %v; want ErrWorkspaceNotFound", err)
	}
	if _, err := service.ListTaskGroupsInWorkspace("outsider", shared.ID); !errors.Is(err, ErrWorkspaceNotFound) {
		t.Fatalf("bukan anggota list grup = %v; want ErrWorkspaceNotFound", err)
	}
	if _, err := service.GetArchiveSettingsInWorkspace("outsider", shared.ID); !errors.Is(err, ErrWorkspaceNotFound) {
		t.Fatalf("bukan anggota settings = %v; want ErrWorkspaceNotFound", err)
	}

	memberTasks, _, err := service.ListTasksInWorkspace("member", shared.ID)
	if err != nil || len(memberTasks) != 1 || memberTasks[0].ID != task.ID {
		t.Fatalf("member list task = %+v err=%v", memberTasks, err)
	}

	assignee := "member"
	assigned, err := service.UpdateTaskByID("member", task.ID, UpdateRequest{
		AssigneeID: NullableString{Set: true, Value: &assignee},
	})
	if err != nil || assigned.Assignee == nil || assigned.Assignee.ID != "member" {
		t.Fatalf("member assign task = %+v err=%v", assigned, err)
	}
	if assigned.AssignedBy == nil || assigned.AssignedBy.ID != "member" {
		t.Fatalf("assigned_by = %+v; want member", assigned.AssignedBy)
	}

	memberTask, err := service.CreateTaskInWorkspace("member", shared.ID, "Milik member", "", TaskStatusInProgress, nil)
	if err != nil || memberTask.CreatedByID != "member" {
		t.Fatalf("member buat task = %+v err=%v", memberTask, err)
	}
	if err := service.DeleteTaskByID("member", task.ID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("member hapus task owner = %v; want ErrForbidden", err)
	}
	if err := service.DeleteTaskByID("member", memberTask.ID); err != nil {
		t.Fatalf("member hapus task sendiri: %v", err)
	}

	if _, err := service.CreateTaskGroupInWorkspace("member", shared.ID, "Review"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("member buat grup = %v; want ErrForbidden", err)
	}
	if _, err := service.UpdateArchiveSettingsInWorkspace("member", shared.ID, ArchiveSettings{ArchiveAfterDays: 3}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("member ubah settings = %v; want ErrForbidden", err)
	}

	if err := workspaceService.DeleteWorkspace("owner", shared.ID); err != nil {
		t.Fatalf("hapus workspace bersama: %v", err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE workspace_id = ?`, shared.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("task workspace terhapus tersisa %d", count)
	}
}

func TestTaskAssignmentAttributionAndMemberRemoval(t *testing.T) {
	db, service := testServiceWithUsers(t,
		UserRef{ID: "owner", Email: "owner@example.com"},
		UserRef{ID: "member", Email: "member@example.com"},
		UserRef{ID: "outsider", Email: "outsider@example.com"},
	)
	workspaceService := workspaces.NewService(workspaces.NewRepository(db))
	shared, err := workspaceService.CreateWorkspace("owner", "Tugas Tim")
	if err != nil {
		t.Fatal(err)
	}
	joinWorkspace(t, workspaceService, "owner", shared.ID, "member@example.com", "member")

	oldNow := Now
	Now = func() string { return "2026-12-07T03:00:00Z" }
	t.Cleanup(func() { Now = oldNow })

	memberID := "member"
	task, err := service.CreateTaskInWorkspace("owner", shared.ID, "Bahas rilis", "", TaskStatusTodo, &memberID)
	if err != nil {
		t.Fatalf("buat task dengan assignee: %v", err)
	}
	if task.Assignee == nil || task.Assignee.ID != "member" || task.Assignee.Email != "member@example.com" {
		t.Fatalf("assignee task = %+v", task.Assignee)
	}
	if task.AssignedBy == nil || task.AssignedBy.ID != "owner" {
		t.Fatalf("assigned_by task = %+v", task.AssignedBy)
	}
	if task.AssignedAt == nil || *task.AssignedAt != "2026-12-07T03:00:00Z" {
		t.Fatalf("assigned_at task = %+v", task.AssignedAt)
	}

	list, _, err := service.ListTasksInWorkspace("member", shared.ID)
	if err != nil || len(list) != 1 {
		t.Fatalf("list enrichment = %+v err=%v", list, err)
	}
	if list[0].Assignee == nil || list[0].AssignedBy == nil {
		t.Fatalf("list tanpa identitas assignment: %+v", list[0])
	}

	title := "Bahas rilis mingguan"
	updated, err := service.UpdateTaskByID("member", task.ID, UpdateRequest{Title: &title})
	if err != nil {
		t.Fatalf("ubah judul: %v", err)
	}
	if updated.Assignee == nil || updated.Assignee.ID != "member" {
		t.Fatalf("assignment hilang setelah ubah judul: %+v", updated.Assignee)
	}
	if updated.AssignedBy == nil || updated.AssignedBy.ID != "owner" {
		t.Fatalf("assigned_by berubah tanpa assignment: %+v", updated.AssignedBy)
	}

	ownerID := "owner"
	reassigned, err := service.UpdateTaskByID("member", task.ID, UpdateRequest{
		AssigneeID: NullableString{Set: true, Value: &ownerID},
	})
	if err != nil || reassigned.Assignee == nil || reassigned.Assignee.ID != "owner" {
		t.Fatalf("reassign = %+v err=%v", reassigned, err)
	}
	if reassigned.AssignedBy == nil || reassigned.AssignedBy.ID != "member" {
		t.Fatalf("assigned_by setelah reassign = %+v; want member", reassigned.AssignedBy)
	}

	unassigned, err := service.UpdateTaskByID("member", task.ID, UpdateRequest{
		AssigneeID: NullableString{Set: true, Value: nil},
	})
	if err != nil {
		t.Fatalf("unassign: %v", err)
	}
	if unassigned.Assignee != nil || unassigned.AssignedBy != nil || unassigned.AssignedAt != nil {
		t.Fatalf("unassign menyisakan data: assignee=%+v by=%+v at=%+v", unassigned.Assignee, unassigned.AssignedBy, unassigned.AssignedAt)
	}

	if _, err := service.UpdateTaskByID("owner", task.ID, UpdateRequest{
		AssigneeID: NullableString{Set: true, Value: &memberID},
	}); err != nil {
		t.Fatalf("assign ulang ke member: %v", err)
	}
	if err := workspaceService.RemoveWorkspaceMember("owner", shared.ID, "member"); err != nil {
		t.Fatalf("keluarkan member: %v", err)
	}
	reloaded, err := NewRepository(db).GetTaskAnyByID(task.ID)
	if err != nil || reloaded == nil {
		t.Fatalf("baca task setelah member keluar: %+v err=%v", reloaded, err)
	}
	if reloaded.AssigneeID != nil || reloaded.AssignedByID != nil || reloaded.AssignedAt != nil {
		t.Fatalf("assignment anggota keluar tidak dibersihkan: %+v", reloaded)
	}
	if _, _, err := service.ListTasksInWorkspace("member", shared.ID); !errors.Is(err, ErrWorkspaceNotFound) {
		t.Fatalf("member keluar masih bisa baca workspace: %v", err)
	}

	outsiderID := "outsider"
	if _, err := service.UpdateTaskByID("owner", task.ID, UpdateRequest{
		AssigneeID: NullableString{Set: true, Value: &outsiderID},
	}); !errors.Is(err, ErrAssigneeNotMember) {
		t.Fatalf("assign outsider = %v; want ErrAssigneeNotMember", err)
	}
	if _, err := service.CreateTaskInWorkspace("owner", shared.ID, "Tanpa akses", "", TaskStatusTodo, &outsiderID); !errors.Is(err, ErrAssigneeNotMember) {
		t.Fatalf("buat task assignee outsider = %v; want ErrAssigneeNotMember", err)
	}
}

func TestWorkspaceMigrationBackfillAndIdempotency(t *testing.T) {
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "legacy.db"))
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
);
INSERT INTO tasks (
	id, owner_id, title, details, status, position, completed_at, archived_at, created_at, updated_at
) VALUES (
	'task-1', 'user-1', 'Tugas lama', 'detail', 'todo', 0, NULL, NULL,
	'2026-01-01T00:00:00Z', '2026-01-02T00:00:00Z'
);

CREATE TABLE task_groups (
	id TEXT NOT NULL,
	owner_id TEXT NOT NULL,
	name TEXT NOT NULL,
	position INTEGER NOT NULL DEFAULT 0,
	is_done INTEGER NOT NULL DEFAULT 0,
	is_default INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	PRIMARY KEY (owner_id, id)
);
INSERT INTO task_groups (
	id, owner_id, name, position, is_done, is_default, created_at, updated_at
) VALUES (
	'review', 'user-1', 'Review', 3, 0, 0,
	'2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z'
);

CREATE TABLE task_settings (
	owner_id TEXT PRIMARY KEY,
	archive_after_days INTEGER NOT NULL DEFAULT 7 CHECK (archive_after_days > 0),
	updated_at TEXT NOT NULL
);
INSERT INTO task_settings (owner_id, archive_after_days, updated_at)
VALUES ('user-1', 21, '2026-01-01T00:00:00Z');
`)
	if err != nil {
		t.Fatalf("buat skema legacy: %v", err)
	}
	store := collectionstore.New(db)
	if _, err := store.EnsureCollection(context.Background(), collectionstore.GlobalCollectionSpecs()[0]); err != nil {
		t.Fatalf("buat koleksi users: %v", err)
	}
	for _, user := range []UserRef{{ID: "user-1", Email: "one@example.com"}, {ID: "user-2", Email: "two@example.com"}} {
		if _, err := store.Insert(context.Background(), collectionstore.UsersCollection, collectionstore.Document{
			ID: user.ID, Payload: []byte(user.Email), ContentType: "text/plain",
			Metadata: map[string]any{"email": user.Email, "email_norm": strings.ToLower(user.Email)},
		}); err != nil {
			t.Fatalf("isi koleksi users: %v", err)
		}
	}

	repo := NewRepository(db)
	if err := repo.RunMigrations(); err != nil {
		t.Fatalf("migrasi: %v", err)
	}
	if err := repo.RunMigrations(); err != nil {
		t.Fatalf("migrasi ulang: %v", err)
	}

	var personalCount int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM workspaces WHERE type = 'personal'`,
	).Scan(&personalCount); err != nil {
		t.Fatal(err)
	}
	if personalCount != 2 {
		t.Fatalf("jumlah workspace personal = %d; want 2", personalCount)
	}

	var personalID, createdBy, workspaceID string
	if err := db.QueryRow(`
		SELECT w.id, t.created_by_id, t.workspace_id
		FROM workspaces AS w
		JOIN workspace_members AS m ON m.workspace_id = w.id
		JOIN tasks AS t ON t.workspace_id = w.id
		WHERE w.type = 'personal' AND m.user_id = 'user-1' AND t.id = 'task-1'
	`).Scan(&personalID, &createdBy, &workspaceID); err != nil {
		t.Fatalf("task legacy tidak termigrasi: %v", err)
	}
	if createdBy != "user-1" || workspaceID != personalID {
		t.Fatalf("backfill task salah: created_by=%q workspace=%q personal=%q", createdBy, workspaceID, personalID)
	}

	tasks, err := repo.ListTasks("user-1")
	if err != nil || len(tasks) != 1 {
		t.Fatalf("task legacy = %+v err=%v", tasks, err)
	}
	if tasks[0].AssigneeID != nil || tasks[0].AssignedByID != nil || tasks[0].AssignedAt != nil {
		t.Fatalf("task legacy punya assignment: %+v", tasks[0])
	}

	groups, err := repo.ListTaskGroups("user-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 4 {
		t.Fatalf("grup setelah migrasi = %d; want 4 (%+v)", len(groups), groups)
	}
	var review *TaskGroup
	for i := range groups {
		if groups[i].ID == "review" {
			review = &groups[i]
		}
	}
	if review == nil || review.Name != "Review" || review.Position != 3 || review.WorkspaceID != personalID {
		t.Fatalf("grup legacy tidak utuh: %+v", review)
	}

	settings, err := repo.GetWorkspaceArchiveSettings(personalID)
	if err != nil || settings.ArchiveAfterDays != 21 {
		t.Fatalf("settings migrasi = %+v err=%v", settings, err)
	}

	var workspaceTotal int
	if err := db.QueryRow(`SELECT COUNT(*) FROM workspaces`).Scan(&workspaceTotal); err != nil {
		t.Fatal(err)
	}
	if workspaceTotal != 2 {
		t.Fatalf("migrasi ulang membuat workspace duplikat: %d", workspaceTotal)
	}
}
