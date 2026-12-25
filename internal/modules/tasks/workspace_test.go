package tasks

import (
	"context"
	"database/sql"
	"errors"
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
	store := collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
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

	memberTask := createTaskInStatusForTest(
		t, service, "member", shared.ID, "Milik member", TaskStatusInProgress, nil,
	)
	if memberTask.CreatedByID != "member" {
		t.Fatalf("member buat task = %+v; want creator member", memberTask)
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
	remaining, err := NewRepository(db).ListWorkspaceTasks(shared.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 0 {
		t.Fatalf("task workspace terhapus tersisa %+v", remaining)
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

func TestWorkspaceAndTaskCollectionsAreIdempotent(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	workspaceRepository := workspaces.NewRepository(db)
	service := workspaces.NewService(workspaceRepository)
	workspace, err := service.CreateWorkspace("owner", "Collection workspace")
	if err != nil {
		t.Fatal(err)
	}
	taskService := NewService(repo)
	task, err := taskService.CreateTaskInWorkspace("owner", workspace.ID, "Persisted", "", TaskStatusTodo, nil)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := repo.EnsureCollections(); err != nil {
			t.Fatalf("ensure collections: %v", err)
		}
	}
	got, err := repo.GetTaskInWorkspace(task.ID, workspace.ID)
	if err != nil || got == nil || got.ID != task.ID {
		t.Fatalf("task after ensuring collections = %+v, err=%v", got, err)
	}
}
