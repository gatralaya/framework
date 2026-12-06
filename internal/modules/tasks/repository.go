// Package tasks — lapisan penyimpanan SQLite untuk tugas.
package tasks

import (
	"context"
	"database/sql"
	"time"
)

// Migrations membuat tabel tugas.
const Migrations = `
CREATE TABLE IF NOT EXISTS tasks (
    id TEXT PRIMARY KEY,
    owner_id TEXT NOT NULL,
    title TEXT NOT NULL,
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
	_, err := r.db.Exec(Migrations)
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
		`SELECT id, owner_id, title, done, created_at, updated_at FROM tasks WHERE owner_id = ? ORDER BY created_at DESC`,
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
		if err := rows.Scan(&t.ID, &t.OwnerID, &t.Title, &done, &t.CreatedAt, &t.UpdatedAt); err != nil {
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
		`SELECT id, owner_id, title, done, created_at, updated_at FROM tasks WHERE id = ? AND owner_id = ?`,
		id, ownerID,
	)
	var t Task
	var done int
	if err := row.Scan(&t.ID, &t.OwnerID, &t.Title, &done, &t.CreatedAt, &t.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	t.Done = done == 1
	return &t, nil
}

// UpdateTask memperbarui judul dan/atau status selesai.
func (r *Repository) UpdateTask(id, ownerID, title string, done *bool, now string) error {
	if done == nil {
		_, err := r.db.Exec(
			`UPDATE tasks SET title = ?, updated_at = ? WHERE id = ? AND owner_id = ?`,
			title, now, id, ownerID,
		)
		return err
	}
	doneVal := 0
	if *done {
		doneVal = 1
	}
	_, err := r.db.Exec(
		`UPDATE tasks SET title = ?, done = ?, updated_at = ? WHERE id = ? AND owner_id = ?`,
		title, doneVal, now, id, ownerID,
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
