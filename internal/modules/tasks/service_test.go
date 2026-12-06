package tasks

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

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
	repo := NewRepository(db)
	if err := repo.RunMigrations(); err != nil {
		t.Fatalf("migrasi: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestTaskCRUD(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	owner := "user-1"

	task, err := service.CreateTask(owner, "Belajar Go")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if task.Title != "Belajar Go" || task.Done || task.OwnerID != owner {
		t.Fatalf("task awal salah: %+v", task)
	}

	list, err := service.ListTasks(owner)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 || list[0].ID != task.ID {
		t.Fatalf("list salah: %+v", list)
	}

	// update judul + selesai
	updated, err := service.UpdateTask(task.ID, owner, UpdateRequest{Title: strPtr("Belajar Go Dasar"), Done: boolPtr(true)})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Title != "Belajar Go Dasar" || !updated.Done {
		t.Fatalf("update hasil salah: %+v", updated)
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

func errorsIs(err, target error) bool {
	return err == target
}

func strPtr(s string) *string { return &s }
func boolPtr(b bool) *bool    { return &b }

func TestDeleteCompletedOlderThanHonorsCanceledContext(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	deleted, err := repo.DeleteCompletedOlderThan(ctx, time.Now())
	if !errorsIs(err, context.Canceled) {
		t.Fatalf("DeleteCompletedOlderThan error = %v, want context canceled", err)
	}
	if deleted != 0 {
		t.Fatalf("deleted = %d, want 0", deleted)
	}
}
