// Package tasks — lapisan penyimpanan SQLite untuk tugas.
package tasks

import (
	"context"
	"database/sql"
	"strings"
	"time"
)

// Migrations membuat tabel tugas.
const Migrations = `
CREATE TABLE IF NOT EXISTS tasks (
    id TEXT PRIMARY KEY,
    owner_id TEXT NOT NULL,
    title TEXT NOT NULL,
    details TEXT NOT NULL DEFAULT '',
    done INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_tasks_owner_id ON tasks(owner_id);
`

// Repository beroperasi pada database tunggal.
type Repository struct {
	db *sql.DB
}

// NewRepository membuat repository tasks.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// RunMigrations menerapkan skema tasks.
func (r *Repository) RunMigrations() error {
	if _, err := r.db.Exec(Migrations); err != nil {
		return err
	}

	rows, err := r.db.Query(`PRAGMA table_info(tasks)`)
	if err != nil {
		return err
	}
	hasDetails := false
	for rows.Next() {
		var cid, notNull, primaryKey int
		var name, columnType string
		var defaultValue sql.NullString
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			_ = rows.Close()
			return err
		}
		if name == "details" {
			hasDetails = true
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if hasDetails {
		return nil
	}
	_, err = r.db.Exec(`ALTER TABLE tasks ADD COLUMN details TEXT NOT NULL DEFAULT ''`)
	return err
}

// CreateTask menyimpan tugas baru.
func (r *Repository) CreateTask(id, ownerID, title, now string) error {
	_, err := r.db.Exec(
		`INSERT INTO tasks (id, owner_id, title, done, created_at, updated_at) VALUES (?, ?, ?, 0, ?, ?)`,
		id, ownerID, title, now, now,
	)
	return err
}

// ListTasks mengembalikan semua tugas milik pengguna.
func (r *Repository) ListTasks(ownerID string) ([]Task, error) {
	rows, err := r.db.Query(
		`SELECT id, owner_id, title, details, done, created_at, updated_at FROM tasks WHERE owner_id = ? ORDER BY created_at DESC`,
		ownerID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var tasks []Task
	for rows.Next() {
		var t Task
		var done int
		if err := rows.Scan(&t.ID, &t.OwnerID, &t.Title, &t.Details, &done, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		t.Done = done == 1
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

// GetTaskByID mencari tugas berdasarkan id dan owner.
func (r *Repository) GetTaskByID(id, ownerID string) (*Task, error) {
	row := r.db.QueryRow(
		`SELECT id, owner_id, title, details, done, created_at, updated_at FROM tasks WHERE id = ? AND owner_id = ?`,
		id, ownerID,
	)
	var t Task
	var done int
	if err := row.Scan(&t.ID, &t.OwnerID, &t.Title, &t.Details, &done, &t.CreatedAt, &t.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	t.Done = done == 1
	return &t, nil
}

// UpdateTask memperbarui hanya field yang diberikan.
func (r *Repository) UpdateTask(id, ownerID string, req UpdateRequest, now string) error {
	sets := []string{"updated_at = ?"}
	args := []any{now}
	if req.Title != nil {
		sets = append(sets, "title = ?")
		args = append(args, *req.Title)
	}
	if req.Details != nil {
		sets = append(sets, "details = ?")
		args = append(args, *req.Details)
	}
	if req.Done != nil {
		sets = append(sets, "done = ?")
		done := 0
		if *req.Done {
			done = 1
		}
		args = append(args, done)
	}
	args = append(args, id, ownerID)
	_, err := r.db.Exec(
		`UPDATE tasks SET `+strings.Join(sets, ", ")+` WHERE id = ? AND owner_id = ?`,
		args...,
	)
	return err
}

// DeleteTask menghapus tugas milik pengguna.
func (r *Repository) DeleteTask(id, ownerID string) error {
	_, err := r.db.Exec(`DELETE FROM tasks WHERE id = ? AND owner_id = ?`, id, ownerID)
	return err
}

// DeleteCompletedOlderThan menghapus tugas selesai yang sudah melewati retensi.
func (r *Repository) DeleteCompletedOlderThan(ctx context.Context, cutoff time.Time) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	res, err := r.db.ExecContext(
		ctx,
		`DELETE FROM tasks WHERE done=1 AND updated_at<=?`,
		cutoff.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
