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
	if len(items) != 23 {
		t.Fatalf("seeded tasks = %d; want 23", len(items))
	}
	for position, task := range items {
		if task.OwnerID != "new-user" || task.Status != TaskStatusTodo || task.Position != int64(position) {
			t.Fatalf("starter task at %d = %+v; want owner new-user, todo, position %d", position, task, position)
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
	if len(items) != 24 {
		t.Fatalf("tasks after seed = %d; want existing task plus 23 starters", len(items))
	}
	got, err := NewRepository(db).GetTaskByID(existing.ID, "new-user")
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != existing.Title || got.Status != TaskStatusTodo || got.SprintID != nil {
		t.Fatalf("existing task changed during seed: %+v", got)
	}
}
