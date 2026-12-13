package tasks

import (
	"testing"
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
