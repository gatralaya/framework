package tasks

import (
	"testing"
)

func TestSeedStarterTasks(t *testing.T) {
	db := testDB(t)
	if err := SeedStarterTasks(db, "new-user", "en", Now()); err != nil {
		t.Fatal(err)
	}

	items, err := NewRepository(db).ListTasks("new-user")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 10 {
		t.Fatalf("seeded tasks = %d; want 10", len(items))
	}
	for position, task := range items {
		if task.OwnerID != "new-user" || task.Status != TaskStatusTodo || task.Position != int64(position) {
			t.Fatalf("starter task at %d = %+v; want owner new-user, todo, position %d", position, task, position)
		}
	}
	if items[0].Title != "Plan this week's priorities" {
		t.Fatalf("first English starter title = %q", items[0].Title)
	}
}
