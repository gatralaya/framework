// Package sprints — tes logika dan persistence sprint.
package sprints

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/modules/tasks"
	"github.com/gatralaya/framework/internal/modules/workspaces"
	_ "modernc.org/sqlite"
)

func sprintTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	store := collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
	if _, err := store.EnsureCollection(context.Background(), collectionstore.GlobalCollectionSpecs()[0]); err != nil {
		t.Fatalf("ensure users: %v", err)
	}
	if err := workspaces.NewRepository(db).EnsureCollections(); err != nil {
		t.Fatalf("ensure workspaces: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestNormalizeSprintDates(t *testing.T) {
	start := "2026-01-10"
	end := "2026-01-10"
	normalizedStart, normalizedEnd, err := normalizeSprintDates(&start, &end)
	if err != nil {
		t.Fatalf("equal dates: %v", err)
	}
	if normalizedStart == nil || normalizedEnd == nil {
		t.Fatalf("equal dates normalized to nil")
	}

	invalidEnd := "2026-01-09"
	if _, _, err := normalizeSprintDates(&start, &invalidEnd); !errors.Is(err, ErrSprintDateRange) {
		t.Fatalf("date range error = %v", err)
	}
	if _, _, err := normalizeSprintDates(nil, stringPointer("2026-99-99")); !errors.Is(err, ErrSprintInvalidDate) {
		t.Fatalf("invalid date error = %v", err)
	}
}

func TestSprintRepositoryListPaginatesAndOrders(t *testing.T) {
	db := sprintTestDB(t)
	repo := NewRepository(db)
	if err := repo.EnsureCollections(context.Background()); err != nil {
		t.Fatal(err)
	}
	workspaceService := workspaces.NewService(workspaces.NewRepository(db))
	workspace, err := workspaceService.PersonalWorkspace("owner")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 101; i++ {
		start := "2026-01-" + fmt.Sprintf("%02d", i%28+1)
		sprint := &Sprint{
			ID:          fmt.Sprintf("sprint-%03d", i),
			WorkspaceID: workspace.ID,
			Name:        fmt.Sprintf("Sprint %03d", i),
			StartDate:   &start,
			CreatedAt:   "2026-01-01T00:00:00Z",
		}
		if err := repo.Insert(context.Background(), sprint); err != nil {
			t.Fatal(err)
		}
	}
	items, err := repo.List(context.Background(), workspace.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 101 {
		t.Fatalf("sprint count = %d, want 101", len(items))
	}
	for i := 1; i < len(items); i++ {
		if sprintOrderDate(items[i-1]) > sprintOrderDate(items[i]) {
			t.Fatalf("sprints are not chronologically ordered: %q then %q", sprintOrderDate(items[i-1]), sprintOrderDate(items[i]))
		}
	}
}

func stringPointer(value string) *string {
	return &value
}

func TestSprintAssignMoveAndDelete(t *testing.T) {
	db := sprintTestDB(t)
	workspaceService := workspaces.NewService(workspaces.NewRepository(db))
	workspace, err := workspaceService.PersonalWorkspace("owner")
	if err != nil {
		t.Fatalf("personal workspace: %v", err)
	}

	sprintService := NewService(NewRepository(db))
	first, err := sprintService.Create("owner", CreateSprintRequest{WorkspaceID: workspace.ID, Name: " Sprint A "})
	if err != nil {
		t.Fatalf("create sprint: %v", err)
	}
	second, err := sprintService.Create("owner", CreateSprintRequest{WorkspaceID: workspace.ID, Name: "Sprint B"})
	if err != nil {
		t.Fatalf("create second sprint: %v", err)
	}

	taskRepo := tasks.NewRepository(db)
	if err := taskRepo.EnsureCollections(); err != nil {
		t.Fatalf("ensure tasks: %v", err)
	}
	taskService := tasks.NewService(taskRepo)
	task, err := taskService.CreateTaskInWorkspace("owner", workspace.ID, "Task 1", "", tasks.TaskStatusTodo, nil)
	if err != nil {
		t.Fatalf("create task: %v", err)
	}

	assigned, err := sprintService.AssignTask("owner", workspace.ID, task.ID, &first.ID)
	if err != nil {
		t.Fatalf("assign task: %v", err)
	}
	if assigned.SprintID == nil || *assigned.SprintID != first.ID {
		t.Fatalf("assigned sprint = %v", assigned.SprintID)
	}

	moved, err := sprintService.AssignTask("owner", workspace.ID, task.ID, &second.ID)
	if err != nil || moved.SprintID == nil || *moved.SprintID != second.ID {
		t.Fatalf("move task = %+v, err=%v", moved, err)
	}
	done := tasks.TaskStatusDone
	updated, err := taskService.UpdateTaskByID("owner", task.ID, tasks.UpdateRequest{Status: &done})
	if err != nil || updated.Status != tasks.TaskStatusDone {
		t.Fatalf("mark assigned task done = %+v, err=%v", updated, err)
	}
	unassigned, err := sprintService.AssignTask("owner", workspace.ID, task.ID, nil)
	if err != nil || unassigned.Status != tasks.TaskStatusTodo || unassigned.SprintID != nil {
		t.Fatalf("unassign task = %+v, err=%v; want Todo without sprint", unassigned, err)
	}
	if _, err := sprintService.AssignTask("owner", workspace.ID, task.ID, &second.ID); err != nil {
		t.Fatalf("reassign task: %v", err)
	}
	_, err = taskService.UpdateTaskByID("owner", task.ID, tasks.UpdateRequest{Status: &done})
	if err != nil {
		t.Fatalf("mark task done before delete: %v", err)
	}
	if err := sprintService.Delete("owner", workspace.ID, second.ID); err != nil {
		t.Fatalf("delete sprint: %v", err)
	}
	reloaded, err := taskRepo.GetTaskInWorkspace(task.ID, workspace.ID)
	if err != nil {
		t.Fatalf("reload task: %v", err)
	}
	if reloaded.SprintID != nil {
		t.Fatalf("deleted sprint left task association: %v", reloaded.SprintID)
	}
	if reloaded.Status != tasks.TaskStatusTodo || reloaded.CompletedAt != nil {
		t.Fatalf("deleted sprint task = %+v; want Todo without completion timestamp", reloaded)
	}
}

func TestSeedStarterSprintIsIdempotent(t *testing.T) {
	db := sprintTestDB(t)
	first, err := SeedStarterSprint(db, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), "owner", tasks.Now())
	if err != nil {
		t.Fatal(err)
	}
	second, err := SeedStarterSprint(db, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), "owner", tasks.Now())
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != second.ID || first.Name != "Sprint 1" || second.Name != "Sprint 1" {
		t.Fatalf("starter sprints = %+v and %+v; want same Sprint 1", first, second)
	}

	workspace, err := workspaces.NewService(workspaces.NewRepository(db)).PersonalWorkspace("owner")
	if err != nil {
		t.Fatal(err)
	}
	sprints, err := NewRepository(db).List(context.Background(), workspace.ID)
	if err != nil || len(sprints) != 5 {
		t.Fatalf("sprint list = %+v, err=%v; want exactly five", sprints, err)
	}
	sprintIDs := make([]string, 0, len(sprints))
	for _, sprint := range sprints {
		sprintIDs = append(sprintIDs, sprint.ID)
	}
	if err := tasks.SeedStarterTasks(db, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), "owner", "en", tasks.Now(), sprintIDs...); err != nil {
		t.Fatal(err)
	}
	if err := tasks.SeedStarterTasks(db, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), "owner", "en", tasks.Now(), sprintIDs...); err != nil {
		t.Fatal(err)
	}
	items, err := tasks.NewRepository(db).ListWorkspaceTasks(workspace.ID)
	if err != nil || len(items) != 20 {
		t.Fatalf("seed active tasks = %d, err=%v; want 20", len(items), err)
	}
	assigned, backlog := 0, 0
	for _, item := range items {
		if item.SprintID == nil {
			backlog++
		} else if *item.SprintID == first.ID {
			assigned++
		}
	}
	if assigned != 10 || backlog != 1 {
		t.Fatalf("seed active distribution = %d sprint, %d backlog; want 10 and 1", assigned, backlog)
	}
}

func TestDeletedStarterSprintIsNotRecreated(t *testing.T) {
	db := sprintTestDB(t)
	repo := NewRepository(db)
	if err := repo.EnsureCollections(context.Background()); err != nil {
		t.Fatal(err)
	}
	seeded, err := repo.EnsureStarterSprints(context.Background(), "owner-workspace", "2026-12-13T10:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Delete(context.Background(), "owner-workspace", seeded[0].ID); err != nil {
		t.Fatal(err)
	}
	reloaded, err := repo.EnsureStarterSprints(context.Background(), "owner-workspace", "2026-12-13T10:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	for _, sprint := range reloaded {
		if sprint != nil && sprint.ID == seeded[0].ID {
			t.Fatalf("deleted starter sprint was recreated: %+v", sprint)
		}
	}
}

func TestSeedStarterSprintsIncludeStartAndEndDates(t *testing.T) {
	db := sprintTestDB(t)
	const now = "2026-12-13T10:00:00Z"
	seeded, err := SeedStarterSprints(db, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), "owner", now)
	if err != nil {
		t.Fatal(err)
	}
	if len(seeded) != 5 {
		t.Fatalf("seeded sprints = %d; want 5", len(seeded))
	}

	base := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	for index, sprint := range seeded {
		if sprint.StartDate == nil || sprint.EndDate == nil {
			t.Fatalf("starter sprint %d = %+v; start and end dates must be set", index+1, sprint)
		}
		wantStart := base.AddDate(0, 0, index*7).Format("2006-01-02")
		wantEnd := base.AddDate(0, 0, index*7+6).Format("2006-01-02")
		if *sprint.StartDate != wantStart || *sprint.EndDate != wantEnd {
			t.Fatalf("starter sprint %d dates = %s - %s; want %s - %s",
				index+1, *sprint.StartDate, *sprint.EndDate, wantStart, wantEnd)
		}
	}

	seeded[0].StartDate = nil
	seeded[0].EndDate = nil
	if err := NewRepository(db).Update(context.Background(), seeded[0]); err != nil {
		t.Fatal(err)
	}
	reloaded, err := SeedStarterSprints(db, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), "owner", now)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded[0].StartDate != nil || reloaded[0].EndDate != nil {
		t.Fatalf("retry reset edited starter sprint dates: %+v", reloaded[0])
	}
}
