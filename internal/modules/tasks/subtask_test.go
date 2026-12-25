package tasks

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	framework "github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/workspaces"
)

func TestCreateSubtaskStoresRelationAndForcesTodo(t *testing.T) {
	db, service := testServiceWithUsers(t,
		UserRef{ID: "owner", Email: "owner@example.com"},
		UserRef{ID: "member", Email: "member@example.com"},
		UserRef{ID: "outsider", Email: "outsider@example.com"},
	)
	workspaceService := workspaces.NewService(workspaces.NewRepository(db))
	workspace, err := workspaceService.CreateWorkspace("owner", "Tim Subtask")
	if err != nil {
		t.Fatal(err)
	}
	workspaceID := workspace.ID
	joinWorkspace(t, workspaceService, "owner", workspaceID, "member@example.com", "member")

	// Induk diberi assignee; subtask tidak boleh mewarisinya secara otomatis.
	parent, err := service.CreateTaskInWorkspace("owner", workspaceID, "Siapkan rilis", "", TaskStatusTodo, strPtr("member"))
	if err != nil {
		t.Fatal(err)
	}
	subtask, err := service.CreateTaskInWorkspaceWithParent(
		"owner", workspaceID, "Perbarui catatan rilis", "", TaskStatusInProgress, strPtr("member"), &parent.ID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if subtask.ParentTaskID != parent.ID {
		t.Fatalf("parent_task_id = %q; want %q", subtask.ParentTaskID, parent.ID)
	}
	if subtask.Status != TaskStatusTodo {
		t.Fatalf("status subtask = %q; want todo", subtask.Status)
	}
	if subtask.AssigneeID == nil || *subtask.AssigneeID != "member" {
		t.Fatalf("assignee subtask = %v; want member dari request", subtask.AssigneeID)
	}
	if subtask.Parent == nil || subtask.Parent.ID != parent.ID || subtask.Parent.Title != parent.Title {
		t.Fatalf("parent metadata = %+v; want id/title induk", subtask.Parent)
	}

	withoutAssignee, err := service.CreateTaskInWorkspaceWithParent(
		"owner", workspaceID, "Tanpa assignee", "", TaskStatusDone, nil, &parent.ID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if withoutAssignee.Status != TaskStatusTodo || withoutAssignee.AssigneeID != nil {
		t.Fatalf("subtask tanpa assignee = status %q assignee %v; want todo/nil", withoutAssignee.Status, withoutAssignee.AssigneeID)
	}
	freshParent, err := service.repo.GetTaskAnyByID(parent.ID)
	if err != nil || freshParent.ParentTaskID != "" {
		t.Fatalf("induk berubah menjadi subtask: %+v, err=%v", freshParent, err)
	}

	stored, err := service.repo.GetTaskInWorkspace(subtask.ID, workspaceID)
	if err != nil || stored == nil || stored.ParentTaskID != parent.ID || stored.Parent != nil {
		t.Fatalf("relasi tersimpan = %+v, err=%v", stored, err)
	}
	storedWithout, err := service.repo.GetTaskInWorkspace(withoutAssignee.ID, workspaceID)
	if err != nil || storedWithout == nil || storedWithout.AssigneeID != nil {
		t.Fatalf("subtask tanpa assignee tersimpan = %+v, err=%v", storedWithout, err)
	}

	children, err := service.repo.ListSubtasksByParent(workspaceID, parent.ID)
	if err != nil || len(children) != 2 {
		t.Fatalf("cari anak = %+v, err=%v; want dua subtask", children, err)
	}
	missing, err := service.repo.ListSubtasksByParent(workspaceID, "parent-tidak-ada")
	if err != nil || len(missing) != 0 {
		t.Fatalf("cari anak parent kosong = %+v, err=%v; want kosong", missing, err)
	}
}

func TestCreateSubtaskValidatesAssigneeMembership(t *testing.T) {
	db, service := testServiceWithUsers(t,
		UserRef{ID: "owner", Email: "owner@example.com"},
		UserRef{ID: "member", Email: "member@example.com"},
		UserRef{ID: "outsider", Email: "outsider@example.com"},
	)
	workspaceService := workspaces.NewService(workspaces.NewRepository(db))
	workspace, err := workspaceService.CreateWorkspace("owner", "Tim Validasi Assignee")
	if err != nil {
		t.Fatal(err)
	}
	joinWorkspace(t, workspaceService, "owner", workspace.ID, "member@example.com", "member")
	parent, err := service.CreateTaskInWorkspace("owner", workspace.ID, "Induk", "", TaskStatusTodo, strPtr("member"))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := service.CreateTaskInWorkspaceWithParent(
		"owner", workspace.ID, "Assignee bukan anggota", "", TaskStatusTodo, strPtr("outsider"), &parent.ID,
	); !errorsIs(err, ErrAssigneeNotMember) {
		t.Fatalf("assignee outsider error = %v; want ErrAssigneeNotMember", err)
	}
	accepted, err := service.CreateTaskInWorkspaceWithParent(
		"owner", workspace.ID, "Assignee anggota", "", TaskStatusTodo, strPtr("member"), &parent.ID,
	)
	if err != nil || accepted.AssigneeID == nil || *accepted.AssigneeID != "member" {
		t.Fatalf("assignee anggota = %+v, err=%v; want member", accepted, err)
	}
	unassigned, err := service.CreateTaskInWorkspaceWithParent(
		"owner", workspace.ID, "Tanpa assignee", "", TaskStatusTodo, nil, &parent.ID,
	)
	if err != nil || unassigned.AssigneeID != nil {
		t.Fatalf("tanpa assignee = %+v, err=%v; want nil", unassigned, err)
	}
}

func TestCreateSubtaskRejectsInvalidParents(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	owner := "user-1"
	workspaceID := mustPersonalWorkspaceID(t, service, owner)

	root, err := service.CreateTask(owner, "Induk")
	if err != nil {
		t.Fatal(err)
	}
	otherWorkspaceTask, err := service.CreateTask("user-2", "Task workspace lain")
	if err != nil {
		t.Fatal(err)
	}
	archivedParent := createPersonalTaskInStatusForTest(t, service, owner, "Induk terarsip", TaskStatusDone)
	if _, err := service.ArchiveTaskByID(owner, archivedParent.ID); err != nil {
		t.Fatal(err)
	}
	child, err := service.CreateTaskInWorkspaceWithParent(
		owner, workspaceID, "Anak", "", TaskStatusTodo, nil, &root.ID,
	)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name   string
		parent string
	}{
		{name: "tidak ada", parent: "missing-parent"},
		{name: "lintas workspace", parent: otherWorkspaceTask.ID},
		{name: "terarsip", parent: archivedParent.ID},
		{name: "subtask bertingkat", parent: child.ID},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := service.CreateTaskInWorkspaceWithParent(
				owner, workspaceID, "Subtask ditolak", "", TaskStatusTodo, nil, strPtr(tc.parent),
			)
			if !errorsIs(err, ErrInvalidParentTask) {
				t.Fatalf("error = %v; want ErrInvalidParentTask", err)
			}
		})
	}

	if _, err := service.CreateTaskInWorkspaceWithParent(
		"outsider", workspaceID, "Subtask tanpa akses", "", TaskStatusTodo, nil, &root.ID,
	); !errorsIs(err, ErrWorkspaceNotFound) {
		t.Fatalf("error outsider = %v; want ErrWorkspaceNotFound", err)
	}
}

func TestRepositoryCreateSubtaskRevalidatesParentInTransaction(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	service := NewService(repo)
	workspaceID := mustPersonalWorkspaceID(t, service, "user-1")

	parent, err := service.CreateTask("user-1", "Induk")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteTaskInWorkspace(parent.ID, workspaceID); err != nil {
		t.Fatal(err)
	}

	if _, err := repo.CreateTask(
		"orphan-subtask", workspaceID, "user-1", "Subtask orphan", "",
		TaskStatusTodo, nil, nil, nil, parent.ID, Now(),
	); !errorsIs(err, ErrInvalidParentTask) {
		t.Fatalf("create dengan parent yang sudah dihapus = %v; want ErrInvalidParentTask", err)
	}
}

func TestSubtaskHandlerCreatePatchAndErrorMapping(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	handler := NewHandler(service)

	previousCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "user-1", true }
	t.Cleanup(func() { framework.CurrentUser = previousCurrentUser })

	workspaceID := mustPersonalWorkspaceID(t, service, "user-1")
	parent, err := service.CreateTask("user-1", "Induk rilis")
	if err != nil {
		t.Fatal(err)
	}

	created := runTaskHandler(t, handler.create, http.MethodPost, "",
		`{"title":"Perbarui catatan rilis","status":"done","assignee_id":"user-1","parent_task_id":"`+parent.ID+`"}`,
		workspaceID)
	if created.Code != http.StatusCreated {
		t.Fatalf("create subtask = %d, body=%s", created.Code, created.Body)
	}
	var createdBody struct {
		Task Task `json:"task"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &createdBody); err != nil {
		t.Fatal(err)
	}
	if createdBody.Task.ParentTaskID != parent.ID || createdBody.Task.Status != TaskStatusTodo ||
		createdBody.Task.Assignee == nil || createdBody.Task.Assignee.ID != "user-1" {
		t.Fatalf("create response = %+v; want todo dengan assignee user-1", createdBody.Task)
	}

	patched := runTaskHandler(t, handler.update, http.MethodPatch, createdBody.Task.ID,
		`{"title":"Judul diubah","parent_task_id":"parent-lain","workspace_id":"`+workspaceID+`"}`, workspaceID)
	if patched.Code != http.StatusOK {
		t.Fatalf("patch subtask = %d, body=%s", patched.Code, patched.Body)
	}
	var patchedBody struct {
		Task Task `json:"task"`
	}
	if err := json.Unmarshal(patched.Body.Bytes(), &patchedBody); err != nil {
		t.Fatal(err)
	}
	if patchedBody.Task.ParentTaskID != parent.ID || patchedBody.Task.Parent == nil ||
		patchedBody.Task.Parent.ID != parent.ID {
		t.Fatalf("patch mengubah parent: %+v", patchedBody.Task)
	}

	invalid := runTaskHandler(t, handler.create, http.MethodPost, "",
		`{"title":"Subtask invalid","parent_task_id":"missing-parent"}`, workspaceID)
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("create parent invalid = %d, body=%s", invalid.Code, invalid.Body)
	}
	wantMessage := framework.T(framework.DefaultLang, "err.tasks_invalid_parent")
	if !strings.Contains(invalid.Body.String(), wantMessage) {
		t.Fatalf("pesan error = %s; want %q", invalid.Body, wantMessage)
	}
}

func TestTaskListIncludesParentRelationAndMetadata(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	handler := NewHandler(service)

	previousCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "user-1", true }
	t.Cleanup(func() { framework.CurrentUser = previousCurrentUser })

	workspaceID := mustPersonalWorkspaceID(t, service, "user-1")
	parent := createPersonalTaskInStatusForTest(t, service, "user-1", "Siapkan rilis", TaskStatusDone)
	child, err := service.CreateTaskInWorkspaceWithParent(
		"user-1", workspaceID, "Perbarui catatan rilis", "", TaskStatusTodo, nil, &parent.ID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.ArchiveTaskByID("user-1", parent.ID); err != nil {
		t.Fatal(err)
	}

	var listBody struct {
		Tasks []Task `json:"tasks"`
	}
	active := runTaskHandler(t, handler.list, http.MethodGet, "", "", workspaceID)
	if active.Code != http.StatusOK {
		t.Fatalf("list aktif = %d, body=%s", active.Code, active.Body)
	}
	if err := json.Unmarshal(active.Body.Bytes(), &listBody); err != nil {
		t.Fatal(err)
	}
	var found *Task
	for i := range listBody.Tasks {
		if listBody.Tasks[i].ID == child.ID {
			found = &listBody.Tasks[i]
			break
		}
	}
	if found == nil {
		t.Fatalf("subtask tidak ada di list aktif: %+v", listBody.Tasks)
	}
	if found.ParentTaskID != parent.ID || found.Parent == nil || found.Parent.ID != parent.ID ||
		found.Parent.Title != parent.Title {
		t.Fatalf("relasi list aktif = parent_task_id %q parent %+v", found.ParentTaskID, found.Parent)
	}

	child = assignTaskToSprintForTest(t, service, child)
	if _, err := service.UpdateTaskByID("user-1", child.ID, UpdateRequest{Status: statusPtr(TaskStatusDone)}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.ArchiveTaskByID("user-1", child.ID); err != nil {
		t.Fatal(err)
	}
	archived := runTaskHandler(t, handler.listArchived, http.MethodGet, "", "", workspaceID)
	if archived.Code != http.StatusOK {
		t.Fatalf("list arsip = %d, body=%s", archived.Code, archived.Body)
	}
	listBody.Tasks = nil
	if err := json.Unmarshal(archived.Body.Bytes(), &listBody); err != nil {
		t.Fatal(err)
	}
	found = nil
	for i := range listBody.Tasks {
		if listBody.Tasks[i].ID == child.ID {
			found = &listBody.Tasks[i]
			break
		}
	}
	if found == nil {
		t.Fatalf("subtask tidak ada di list arsip: %+v", listBody.Tasks)
	}
	if found.ParentTaskID != parent.ID || found.Parent == nil || found.Parent.Title != parent.Title {
		t.Fatalf("relasi list arsip = parent_task_id %q parent %+v", found.ParentTaskID, found.Parent)
	}
}

// newLegacyTaskDB membuat tenant DB dengan collection task_items sebelum field parent ditambahkan.
func newLegacyTaskDB(t *testing.T) (*sql.DB, *collectionstore.Store) {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "legacy.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	store := collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
	if _, err := store.EnsureCollection(ctx, collectionstore.GlobalCollectionSpecs()[0]); err != nil {
		t.Fatal(err)
	}

	var legacy collectionstore.CollectionSpec
	for _, spec := range taskCollectionSpecs {
		if spec.Name == taskItemsCollection {
			legacy = spec
			break
		}
	}
	if legacy.Name == "" {
		t.Fatal("task items schema is missing")
	}
	fields := make([]collectionstore.Field, 0, len(legacy.Fields))
	for _, field := range legacy.Fields {
		if field.Key != "parent_task_id" {
			fields = append(fields, field)
		}
	}
	legacy.Fields = fields
	indexes := make([]collectionstore.IndexSpec, 0, len(legacy.Indexes))
	for _, index := range legacy.Indexes {
		if !indexHasField(index, "parent_task_id") {
			indexes = append(indexes, index)
		}
	}
	legacy.Indexes = indexes
	if _, err := store.CreateCollection(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	// Pastikan koleksi workspace sudah ada agar tes konkuren fokus pada migrasi task_items.
	if err := workspaces.NewRepository(db).EnsureCollections(); err != nil {
		t.Fatal(err)
	}
	return db, store
}

func TestLegacyTaskCollectionGetsParentFieldWithoutLosingRecords(t *testing.T) {
	ctx := context.Background()
	db, store := newLegacyTaskDB(t)

	old := &Task{
		ID:          "legacy-1",
		OwnerID:     "owner-1",
		WorkspaceID: "legacy-workspace",
		CreatedByID: "owner-1",
		Title:       "Tugas lama",
		Status:      TaskStatusTodo,
		CreatedAt:   "2026-01-01T00:00:00Z",
		UpdatedAt:   "2026-01-01T00:00:00Z",
	}
	payload, err := json.Marshal(old)
	if err != nil {
		t.Fatal(err)
	}
	var payloadMap map[string]any
	if err := json.Unmarshal(payload, &payloadMap); err != nil {
		t.Fatal(err)
	}
	delete(payloadMap, "parent_task_id")
	payload, err = json.Marshal(payloadMap)
	if err != nil {
		t.Fatal(err)
	}
	metadata := taskMetadata(old)
	delete(metadata, "parent_task_id")
	if _, err := store.Insert(ctx, taskItemsCollection, collectionstore.Document{
		ID: old.ID, Payload: payload, ContentType: taskJSONContentType, Metadata: metadata,
	}); err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db)
	for range 2 {
		if err := repo.EnsureCollections(); err != nil {
			t.Fatalf("migrasi koleksi lama: %v", err)
		}
	}
	schema, err := store.CollectionSchema(ctx, taskItemsCollection)
	if err != nil {
		t.Fatal(err)
	}
	indexed := false
	for _, field := range schema.Fields {
		if field.Key == "parent_task_id" && field.Indexed {
			indexed = true
		}
	}
	if !indexed {
		t.Fatalf("field parent_task_id tidak terindeks: %+v", schema.Fields)
	}

	read, err := repo.GetTaskAnyByID(old.ID)
	if err != nil || read == nil || read.Title != old.Title || read.ParentTaskID != "" {
		t.Fatalf("record lama = %+v, err=%v", read, err)
	}
	listed, err := repo.ListWorkspaceTasks("legacy-workspace")
	if err != nil || len(listed) != 1 || listed[0].ID != old.ID {
		t.Fatalf("list record lama = %+v, err=%v", listed, err)
	}
	empty, err := repo.ListSubtasksByParent("legacy-workspace", old.ID)
	if err != nil || len(empty) != 0 {
		t.Fatalf("belum ada anak = %+v, err=%v", empty, err)
	}

	child, err := repo.CreateTask(
		"legacy-child", "legacy-workspace", "owner-1", "Anak lama", "", TaskStatusTodo,
		nil, nil, nil, old.ID, "2026-01-02T00:00:00Z",
	)
	if err != nil {
		t.Fatal(err)
	}
	children, err := repo.ListSubtasksByParent("legacy-workspace", old.ID)
	if err != nil || len(children) != 1 || children[0].ID != child.ID {
		t.Fatalf("anak record lama = %+v, err=%v", children, err)
	}
	if err := repo.EnrichTask(child); err != nil {
		t.Fatal(err)
	}
	if child.Parent == nil || child.Parent.ID != old.ID || child.Parent.Title != old.Title {
		t.Fatalf("metadata parent dari record lama = %+v", child.Parent)
	}
	read, err = repo.GetTaskAnyByID(old.ID)
	if err != nil || read == nil || read.ParentTaskID != "" {
		t.Fatalf("record lama berubah setelah subtask dibuat: %+v, err=%v", read, err)
	}
}

func TestUnassignedActiveTaskMigrationResetsStatusToTodo(t *testing.T) {
	ctx := context.Background()
	db, store := newLegacyTaskDB(t)
	now := "2026-01-02T00:00:00Z"
	legacy := &Task{
		ID:          "legacy-done",
		OwnerID:     "owner-1",
		WorkspaceID: "legacy-workspace",
		CreatedByID: "owner-1",
		Title:       "Legacy unassigned task",
		Status:      TaskStatusDone,
		Position:    0,
		CompletedAt: &now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	payload, err := taskPayload(legacy)
	if err != nil {
		t.Fatal(err)
	}
	metadata := taskMetadata(legacy)
	delete(metadata, "parent_task_id")
	if _, err := store.Insert(ctx, taskItemsCollection, collectionstore.Document{
		ID: legacy.ID, Payload: payload, ContentType: taskJSONContentType, Metadata: metadata,
	}); err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db)
	if err := repo.EnsureCollections(); err != nil {
		t.Fatal(err)
	}
	if err := repo.EnsureCollections(); err != nil {
		t.Fatal(err)
	}
	migrated, err := repo.GetTaskAnyByID(legacy.ID)
	if err != nil {
		t.Fatal(err)
	}
	if migrated == nil || migrated.Status != TaskStatusTodo || migrated.SprintID != nil ||
		migrated.CompletedAt != nil || migrated.Position != 0 {
		t.Fatalf("migrated legacy task = %+v; want active Todo task in Backlog", migrated)
	}
}

func TestConcurrentLegacyMigrationSucceedsForAllRequests(t *testing.T) {
	ctx := context.Background()
	db, store := newLegacyTaskDB(t)
	repo := NewRepository(db)

	const workers = 8
	var wg sync.WaitGroup
	errs := make([]error, workers)
	start := make(chan struct{})
	for i := range workers {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			<-start
			errs[index] = repo.EnsureCollections()
		}(i)
	}
	close(start)
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("goroutine %d: EnsureCollections gagal: %v", i, err)
		}
	}
	if t.Failed() {
		t.FailNow()
	}

	schema, err := store.CollectionSchema(ctx, taskItemsCollection)
	if err != nil {
		t.Fatal(err)
	}
	indexed := false
	for _, field := range schema.Fields {
		if field.Key == "parent_task_id" && field.Indexed {
			indexed = true
		}
	}
	if !indexed {
		t.Fatalf("field parent_task_id tidak terindeks setelah migrasi konkuren: %+v", schema.Fields)
	}
	for range 2 {
		if err := repo.EnsureCollections(); err != nil {
			t.Fatalf("EnsureCollections ulang: %v", err)
		}
	}
	children, err := repo.ListSubtasksByParent("legacy-workspace", "parent-apa-saja")
	if err != nil || len(children) != 0 {
		t.Fatalf("pencarian anak setelah migrasi konkuren = %+v, err=%v", children, err)
	}
}

func indexHasField(index collectionstore.IndexSpec, key string) bool {
	for _, field := range index.Fields {
		if field == key {
			return true
		}
	}
	return false
}

func assertTaskExists(t *testing.T, service *Service, id string) *Task {
	t.Helper()
	task, err := service.repo.GetTaskAnyByID(id)
	if err != nil || task == nil {
		t.Fatalf("task %s tidak ditemukan: %+v, err=%v", id, task, err)
	}
	return task
}

func TestDeleteParentRejectedWhileSubtaskActive(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	workspaceID := mustPersonalWorkspaceID(t, service, "user-1")

	parent, err := service.CreateTask("user-1", "Induk dengan anak aktif")
	if err != nil {
		t.Fatal(err)
	}
	child, err := service.CreateTaskInWorkspaceWithParent(
		"user-1", workspaceID, "Anak aktif", "", TaskStatusTodo, nil, &parent.ID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := service.DeleteTaskByID("user-1", parent.ID); !errorsIs(err, ErrParentHasSubtasks) {
		t.Fatalf("hapus parent beranak = %v; want ErrParentHasSubtasks", err)
	}

	// Penolakan harus berada di transaksi repository: panggil langsung tanpa
	// melewati service agar tidak ada pre-check di lapisan bisnis yang bisa
	// menjadi satu-satunya penjaga aturan ini.
	if err := service.repo.DeleteTaskInWorkspace(parent.ID, workspaceID); !errorsIs(err, ErrParentHasSubtasks) {
		t.Fatalf("hapus parent lewat repository = %v; want ErrParentHasSubtasks", err)
	}

	assertTaskExists(t, service, parent.ID)
	assertTaskExists(t, service, child.ID)
}

func TestDeleteParentRejectedWhileSubtaskArchived(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	workspaceID := mustPersonalWorkspaceID(t, service, "user-1")

	parent, err := service.CreateTask("user-1", "Induk dengan anak terarsip")
	if err != nil {
		t.Fatal(err)
	}
	child, err := service.CreateTaskInWorkspaceWithParent(
		"user-1", workspaceID, "Anak terarsip", "", TaskStatusTodo, nil, &parent.ID,
	)
	if err != nil {
		t.Fatal(err)
	}
	child = assignTaskToSprintForTest(t, service, child)
	if _, err := service.UpdateTaskByID("user-1", child.ID, UpdateRequest{Status: statusPtr(TaskStatusDone)}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.ArchiveTaskByID("user-1", child.ID); err != nil {
		t.Fatal(err)
	}
	if archived := assertTaskExists(t, service, child.ID); archived.ArchivedAt == nil {
		t.Fatal("anak tidak benar-benar terarsip sebelum pengujian hapus parent")
	}

	if err := service.DeleteTaskByID("user-1", parent.ID); !errorsIs(err, ErrParentHasSubtasks) {
		t.Fatalf("hapus parent beranak terarsip = %v; want ErrParentHasSubtasks", err)
	}
	assertTaskExists(t, service, parent.ID)
	keptChild := assertTaskExists(t, service, child.ID)
	if keptChild.ArchivedAt == nil || keptChild.ParentTaskID != parent.ID {
		t.Fatalf("anak terarsip berubah = %+v", keptChild)
	}

	// Subtask dihapus satu per satu; setelah itu parent boleh dihapus.
	if err := service.DeleteTaskByID("user-1", child.ID); err != nil {
		t.Fatalf("hapus anak terarsip: %v", err)
	}
	if taskExists(service, child.ID) {
		t.Fatal("anak masih ada setelah dihapus")
	}
	if err := service.DeleteTaskByID("user-1", parent.ID); err != nil {
		t.Fatalf("hapus parent setelah anak dihapus: %v", err)
	}
	if taskExists(service, parent.ID) {
		t.Fatal("parent masih ada setelah dihapus")
	}
}

func taskExists(service *Service, id string) bool {
	task, err := service.repo.GetTaskAnyByID(id)
	return err == nil && task != nil
}

func TestDeleteSubtaskIndividuallyAndChildlessParent(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	workspaceID := mustPersonalWorkspaceID(t, service, "user-1")

	parent, err := service.CreateTask("user-1", "Induk")
	if err != nil {
		t.Fatal(err)
	}
	first, err := service.CreateTaskInWorkspaceWithParent(
		"user-1", workspaceID, "Anak pertama", "", TaskStatusTodo, nil, &parent.ID,
	)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.CreateTaskInWorkspaceWithParent(
		"user-1", workspaceID, "Anak kedua", "", TaskStatusTodo, nil, &parent.ID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := service.DeleteTaskByID("user-1", first.ID); err != nil {
		t.Fatalf("hapus subtask pertama: %v", err)
	}
	if err := service.DeleteTaskByID("user-1", parent.ID); !errorsIs(err, ErrParentHasSubtasks) {
		t.Fatalf("parent masih punya satu subtask = %v; want ErrParentHasSubtasks", err)
	}
	if err := service.DeleteTaskByID("user-1", second.ID); err != nil {
		t.Fatalf("hapus subtask kedua: %v", err)
	}
	if err := service.DeleteTaskByID("user-1", parent.ID); err != nil {
		t.Fatalf("hapus parent tanpa subtask: %v", err)
	}

	plain, err := service.CreateTask("user-1", "Task biasa")
	if err != nil {
		t.Fatal(err)
	}
	if err := service.DeleteTaskByID("user-1", plain.ID); err != nil {
		t.Fatalf("hapus task biasa: %v", err)
	}
	if taskExists(service, plain.ID) {
		t.Fatal("task biasa masih ada setelah dihapus")
	}
}

func TestHardDeleteTaskAndSubtaskAlsoDeletesComments(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	workspaceID := mustPersonalWorkspaceID(t, service, "user-1")

	parent, err := service.CreateTask("user-1", "Induk komentar")
	if err != nil {
		t.Fatal(err)
	}
	child, err := service.CreateTaskInWorkspaceWithParent(
		"user-1", workspaceID, "Anak komentar", "", TaskStatusTodo, nil, &parent.ID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateTaskComment("user-1", child.ID, CreateTaskCommentRequest{
		WorkspaceID: workspaceID,
		Body:        "komentar subtask",
	}); err != nil {
		t.Fatalf("buat komentar subtask: %v", err)
	}
	if err := service.DeleteTaskByID("user-1", child.ID); err != nil {
		t.Fatalf("hapus subtask: %v", err)
	}
	childComments, err := service.repo.ListTaskComments(workspaceID, child.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(childComments) != 0 {
		t.Fatalf("komentar subtask yatim setelah hapus: %+v", childComments)
	}

	plain, err := service.CreateTask("user-1", "Task biasa komentar")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateTaskComment("user-1", plain.ID, CreateTaskCommentRequest{
		WorkspaceID: workspaceID,
		Body:        "komentar task",
	}); err != nil {
		t.Fatalf("buat komentar task: %v", err)
	}
	if err := service.DeleteTaskByID("user-1", plain.ID); err != nil {
		t.Fatalf("hapus task biasa: %v", err)
	}
	plainComments, err := service.repo.ListTaskComments(workspaceID, plain.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(plainComments) != 0 {
		t.Fatalf("komentar task yatim setelah hapus: %+v", plainComments)
	}

	if err := service.DeleteTaskByID("user-1", parent.ID); err != nil {
		t.Fatalf("hapus parent setelah anak: %v", err)
	}
}

func TestConcurrentParentDeletesAllRejected(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	workspaceID := mustPersonalWorkspaceID(t, service, "user-1")

	parent, err := service.CreateTask("user-1", "Induk konkuren")
	if err != nil {
		t.Fatal(err)
	}
	for i := range 3 {
		if _, err := service.CreateTaskInWorkspaceWithParent(
			"user-1", workspaceID, "Anak konkuren", "", TaskStatusTodo, nil, &parent.ID,
		); err != nil {
			t.Fatalf("anak %d: %v", i, err)
		}
	}

	const workers = 8
	var wg sync.WaitGroup
	errs := make([]error, workers)
	start := make(chan struct{})
	for i := range workers {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			<-start
			errs[index] = service.DeleteTaskByID("user-1", parent.ID)
		}(i)
	}
	close(start)
	wg.Wait()
	for i, err := range errs {
		if !errorsIs(err, ErrParentHasSubtasks) {
			t.Errorf("goroutine %d: hapus parent = %v; want ErrParentHasSubtasks", i, err)
		}
	}
	if t.Failed() {
		t.FailNow()
	}
	children, err := service.repo.ListSubtasksByParent(workspaceID, parent.ID)
	if err != nil || len(children) != 3 {
		t.Fatalf("anak setelah serangan hapus konkuren = %+v, err=%v", children, err)
	}
	assertTaskExists(t, service, parent.ID)
}

func TestArchiveRestoreKeepsParentRelationAndMetadata(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	workspaceID := mustPersonalWorkspaceID(t, service, "user-1")

	parent := createPersonalTaskInStatusForTest(t, service, "user-1", "Induk diarsipkan", TaskStatusDone)
	child, err := service.CreateTaskInWorkspaceWithParent(
		"user-1", workspaceID, "Anak tetap aktif", "", TaskStatusTodo, nil, &parent.ID,
	)
	if err != nil {
		t.Fatal(err)
	}

	// Arsip parent tidak mengarsipkan subtask dan tidak memutus relasi.
	if _, err := service.ArchiveTaskByID("user-1", parent.ID); err != nil {
		t.Fatal(err)
	}
	active, _, err := service.ListTasksInWorkspace("user-1", workspaceID)
	if err != nil {
		t.Fatal(err)
	}
	found := findTaskByID(active, child.ID)
	if found == nil {
		t.Fatalf("subtask hilang dari list aktif: %+v", active)
	}
	if found.ParentTaskID != parent.ID || found.Parent == nil ||
		found.Parent.ID != parent.ID || found.Parent.Title != parent.Title {
		t.Fatalf("relasi setelah arsip parent = parent_task_id %q parent %+v", found.ParentTaskID, found.Parent)
	}

	// Pulihkan parent; relasi masih terbaca dari record tersimpan.
	if _, err := service.RestoreTaskByID("user-1", parent.ID); err != nil {
		t.Fatal(err)
	}
	storedChild := assertTaskExists(t, service, child.ID)
	if storedChild.ParentTaskID != parent.ID {
		t.Fatalf("parent_task_id setelah restore parent = %q", storedChild.ParentTaskID)
	}
	if err := service.repo.EnrichTask(storedChild); err != nil {
		t.Fatal(err)
	}
	if storedChild.Parent == nil || storedChild.Parent.Title != parent.Title {
		t.Fatalf("metadata parent setelah restore parent = %+v", storedChild.Parent)
	}

	// Arsip subtask (harus Done) lalu pulihkan: parent tetap terbaca.
	child = assignTaskToSprintForTest(t, service, child)
	if _, err := service.UpdateTaskByID("user-1", child.ID, UpdateRequest{Status: statusPtr(TaskStatusDone)}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.ArchiveTaskByID("user-1", child.ID); err != nil {
		t.Fatal(err)
	}
	archived, _, err := service.ListArchivedTasksInWorkspace("user-1", workspaceID)
	if err != nil {
		t.Fatal(err)
	}
	found = findTaskByID(archived, child.ID)
	if found == nil {
		t.Fatalf("subtask tidak ada di arsip: %+v", archived)
	}
	if found.ParentTaskID != parent.ID || found.Parent == nil || found.Parent.Title != parent.Title {
		t.Fatalf("relasi subtask terarsip = parent_task_id %q parent %+v", found.ParentTaskID, found.Parent)
	}

	if _, err := service.RestoreTaskByID("user-1", child.ID); err != nil {
		t.Fatal(err)
	}
	storedChild = assertTaskExists(t, service, child.ID)
	if storedChild.ArchivedAt != nil || storedChild.ParentTaskID != parent.ID {
		t.Fatalf("subtask dipulihkan = %+v", storedChild)
	}
	if err := service.repo.EnrichTask(storedChild); err != nil {
		t.Fatal(err)
	}
	if storedChild.Parent == nil || storedChild.Parent.ID != parent.ID {
		t.Fatalf("metadata parent setelah restore subtask = %+v", storedChild.Parent)
	}
}

func TestRetentionArchiveKeepsParentRelation(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	service := NewService(repo)
	workspaceID := mustPersonalWorkspaceID(t, service, "user-1")

	parent := createPersonalTaskInStatusForTest(t, service, "user-1", "Induk retention", TaskStatusDone)
	child, err := service.CreateTaskInWorkspaceWithParent(
		"user-1", workspaceID, "Anak retention", "", TaskStatusTodo, nil, &parent.ID,
	)
	if err != nil {
		t.Fatal(err)
	}
	child = assignTaskToSprintForTest(t, service, child)
	child, err = service.UpdateTaskByID("user-1", child.ID, UpdateRequest{Status: statusPtr(TaskStatusDone)})
	if err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 1, 20, 12, 0, 0, 0, time.UTC)
	oldCompleted := now.Add(-8 * 24 * time.Hour).Format(time.RFC3339)
	child.CompletedAt = &oldCompleted
	if err := repo.setTask(child); err != nil {
		t.Fatal(err)
	}
	parent.CompletedAt = strPtr(now.Format(time.RFC3339))
	if err := repo.setTask(parent); err != nil {
		t.Fatal(err)
	}

	archived, err := service.ArchiveExpiredTasks(context.Background(), now)
	if err != nil {
		t.Fatal(err)
	}
	if archived != 1 {
		t.Fatalf("jumlah task terarsip oleh retensi = %d; want 1", archived)
	}
	storedChild := assertTaskExists(t, service, child.ID)
	if storedChild.ArchivedAt == nil || storedChild.ParentTaskID != parent.ID {
		t.Fatalf("anak setelah retensi = %+v", storedChild)
	}
	if err := repo.EnrichTask(storedChild); err != nil {
		t.Fatal(err)
	}
	if storedChild.Parent == nil || storedChild.Parent.ID != parent.ID || storedChild.Parent.Title != parent.Title {
		t.Fatalf("metadata parent setelah retensi = %+v", storedChild.Parent)
	}
	if storedParent := assertTaskExists(t, service, parent.ID); storedParent.ArchivedAt != nil || storedParent.ParentTaskID != "" {
		t.Fatalf("parent tidak boleh ikut terarsip atau berubah relasi: %+v", storedParent)
	}
}

func findTaskByID(tasks []Task, id string) *Task {
	for i := range tasks {
		if tasks[i].ID == id {
			return &tasks[i]
		}
	}
	return nil
}

func TestDeleteParentHandlerMappingAndAuthorization(t *testing.T) {
	db, service := testServiceWithUsers(t,
		UserRef{ID: "owner", Email: "owner@example.com"},
		UserRef{ID: "member", Email: "member@example.com"},
	)
	workspaceService := workspaces.NewService(workspaces.NewRepository(db))
	workspace, err := workspaceService.CreateWorkspace("owner", "Tim Hapus")
	if err != nil {
		t.Fatal(err)
	}
	joinWorkspace(t, workspaceService, "owner", workspace.ID, "member@example.com", "member")

	parent, err := service.CreateTaskInWorkspace("owner", workspace.ID, "Induk", "", TaskStatusTodo, nil)
	if err != nil {
		t.Fatal(err)
	}
	child, err := service.CreateTaskInWorkspaceWithParent(
		"owner", workspace.ID, "Anak", "", TaskStatusTodo, nil, &parent.ID,
	)
	if err != nil {
		t.Fatal(err)
	}

	handler := NewHandler(service)
	previousCurrentUser := framework.CurrentUser
	t.Cleanup(func() { framework.CurrentUser = previousCurrentUser })

	framework.CurrentUser = func(*http.Request) (string, bool) { return "owner", true }
	conflict := runTaskHandler(t, handler.delete, http.MethodDelete, parent.ID, "", workspace.ID)
	if conflict.Code != http.StatusConflict {
		t.Fatalf("hapus parent lewat handler = %d, body=%s; want 409", conflict.Code, conflict.Body)
	}
	wantMessage := framework.T(framework.DefaultLang, "err.tasks_parent_has_subtasks")
	if !strings.Contains(conflict.Body.String(), wantMessage) {
		t.Fatalf("pesan error = %s; want %q", conflict.Body, wantMessage)
	}

	// Anggota bukan pembuat tetap tidak boleh menghapus parent orang lain.
	framework.CurrentUser = func(*http.Request) (string, bool) { return "member", true }
	forbidden := runTaskHandler(t, handler.delete, http.MethodDelete, parent.ID, "", workspace.ID)
	if forbidden.Code != http.StatusForbidden {
		t.Fatalf("hapus parent oleh member = %d, body=%s; want 403", forbidden.Code, forbidden.Body)
	}

	framework.CurrentUser = func(*http.Request) (string, bool) { return "owner", true }
	if ok := runTaskHandler(t, handler.delete, http.MethodDelete, child.ID, "", workspace.ID); ok.Code != http.StatusNoContent {
		t.Fatalf("hapus subtask lewat handler = %d, body=%s; want 204", ok.Code, ok.Body)
	}
	if ok := runTaskHandler(t, handler.delete, http.MethodDelete, parent.ID, "", workspace.ID); ok.Code != http.StatusNoContent {
		t.Fatalf("hapus parent tanpa anak lewat handler = %d, body=%s; want 204", ok.Code, ok.Body)
	}
	missing := runTaskHandler(t, handler.delete, http.MethodDelete, parent.ID, "", workspace.ID)
	if missing.Code != http.StatusNotFound {
		t.Fatalf("hapus parent yang sudah hilang = %d, body=%s; want 404", missing.Code, missing.Body)
	}
	if taskExists(service, child.ID) || taskExists(service, parent.ID) {
		t.Fatal("parent atau subtask masih ada setelah dihapus lewat handler")
	}
}
