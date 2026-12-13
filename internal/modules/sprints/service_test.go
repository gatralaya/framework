// Package sprints — tes logika dan persistence sprint.
package sprints

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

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
	store := collectionstore.New(db)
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
	first, err := SeedStarterSprint(db, "owner", tasks.Now())
	if err != nil {
		t.Fatal(err)
	}
	second, err := SeedStarterSprint(db, "owner", tasks.Now())
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != second.ID || first.Name != "Sprint 1" || second.Name != "Sprint 1" {
		t.Fatalf("starter sprints = %+v and %+v; want same Sprint 1", first, second)
	}

	if err := tasks.SeedStarterTasks(db, "owner", "en", tasks.Now(), first.ID); err != nil {
		t.Fatal(err)
	}
	if err := tasks.SeedStarterTasks(db, "owner", "en", tasks.Now(), first.ID); err != nil {
		t.Fatal(err)
	}
	workspace, err := workspaces.NewService(workspaces.NewRepository(db)).PersonalWorkspace("owner")
	if err != nil {
		t.Fatal(err)
	}
	sprints, err := NewRepository(db).List(context.Background(), workspace.ID)
	if err != nil || len(sprints) != 5 {
		t.Fatalf("sprint list = %+v, err=%v; want exactly five", sprints, err)
	}
	items, err := tasks.NewRepository(db).ListWorkspaceTasks(workspace.ID)
	if err != nil || len(items) != 23 {
		t.Fatalf("seed tasks = %d, err=%v; want 23", len(items), err)
	}
	assigned, backlog := 0, 0
	for _, item := range items {
		if item.SprintID == nil {
			backlog++
		} else if *item.SprintID == first.ID {
			assigned++
		}
	}
	if assigned != 12 || backlog != 11 {
		t.Fatalf("seed distribution = %d sprint, %d backlog; want 12 and 11", assigned, backlog)
	}
}
