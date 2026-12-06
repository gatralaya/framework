// Package tasks — lapisan penyimpanan SQLite untuk tugas.
package tasks

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Migrations membuat tabel tugas.
const Migrations = `
CREATE TABLE IF NOT EXISTS tasks (
    id TEXT PRIMARY KEY,
    owner_id TEXT NOT NULL,
    title TEXT NOT NULL,
    details TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'todo' CHECK (status IN ('todo', 'in_progress', 'done')),
    position INTEGER NOT NULL DEFAULT 0,
    completed_at TEXT,
    archived_at TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_tasks_owner_status_position ON tasks(owner_id, status, position);
CREATE INDEX IF NOT EXISTS idx_tasks_owner_archived_at ON tasks(owner_id, archived_at, status);

CREATE TABLE IF NOT EXISTS task_settings (
    owner_id TEXT PRIMARY KEY,
    archive_after_days INTEGER NOT NULL DEFAULT 7 CHECK (archive_after_days > 0),
    updated_at TEXT NOT NULL
);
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
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var exists bool
	if err := tx.QueryRow(`SELECT EXISTS (
		SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = 'tasks'
	)`).Scan(&exists); err != nil {
		return err
	}
	if exists {
		columns, err := taskColumns(tx)
		if err != nil {
			return err
		}
		if columns["done"] && !columns["status"] {
			if _, err := tx.Exec(`DROP TABLE tasks`); err != nil {
				return err
			}
			exists = false
		} else if !columns["status"] {
			return fmt.Errorf("tasks schema is unrecognized: missing status column")
		} else if !columns["details"] || !columns["position"] {
			return fmt.Errorf("tasks schema is incomplete: details and position columns are required")
		}
		if exists {
			columns, err = taskColumns(tx)
			if err != nil {
				return err
			}
			if !columns["completed_at"] {
				if _, err := tx.Exec(`ALTER TABLE tasks ADD COLUMN completed_at TEXT`); err != nil {
					return err
				}
			}
			if !columns["archived_at"] {
				if _, err := tx.Exec(`ALTER TABLE tasks ADD COLUMN archived_at TEXT`); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(
				`UPDATE tasks SET completed_at = updated_at WHERE status = 'done' AND completed_at IS NULL`,
			); err != nil {
				return err
			}
		}
	}

	if _, err := tx.Exec(Migrations); err != nil {
		return err
	}
	return tx.Commit()
}

// SeedStarterTasks menambahkan sepuluh tugas awal ke transaksi pembuatan akun.
func SeedStarterTasks(tx *sql.Tx, ownerID, lang, now string) error {
	titles := starterTaskTitles(lang)
	for position, title := range titles {
		if _, err := tx.Exec(
			`INSERT INTO tasks (id, owner_id, title, details, status, position, created_at, updated_at)
			 VALUES (?, ?, ?, '', ?, ?, ?, ?)`,
			mustID(), ownerID, title, TaskStatusTodo, position, now, now,
		); err != nil {
			return err
		}
	}
	return nil
}

func starterTaskTitles(lang string) []string {
	if lang == "en" {
		return []string{
			"Plan this week's priorities",
			"Break a large task into smaller steps",
			"Schedule focused work time",
			"Review upcoming deadlines",
			"Complete one overdue task",
			"Clean up the task list",
			"Capture an idea to follow up on",
			"Check progress on an active project",
			"Prepare what you need for the next task",
			"Review today's progress and plan tomorrow",
		}
	}
	return []string{
		"Rencanakan prioritas minggu ini",
		"Pecah pekerjaan besar menjadi langkah kecil",
		"Jadwalkan waktu fokus untuk bekerja",
		"Tinjau tenggat waktu yang akan datang",
		"Selesaikan satu tugas yang tertunda",
		"Rapikan daftar tugas",
		"Catat ide yang perlu ditindaklanjuti",
		"Periksa progres proyek yang sedang berjalan",
		"Siapkan kebutuhan untuk tugas berikutnya",
		"Tinjau progres hari ini dan rencanakan besok",
	}
}

type rowScanner interface {
	Scan(dest ...any) error
}

func taskColumns(tx *sql.Tx) (map[string]bool, error) {
	rows, err := tx.Query(`PRAGMA table_info(tasks)`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	columns := make(map[string]bool)
	for rows.Next() {
		var cid, notNull, primaryKey int
		var name, columnType string
		var defaultValue sql.NullString
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			return nil, err
		}
		columns[name] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return columns, nil
}

func scanTask(scanner rowScanner) (*Task, error) {
	var task Task
	var status string
	var completedAt, archivedAt sql.NullString
	if err := scanner.Scan(
		&task.ID,
		&task.OwnerID,
		&task.Title,
		&task.Details,
		&status,
		&task.Position,
		&completedAt,
		&archivedAt,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}
	task.Status = TaskStatus(status)
	if completedAt.Valid {
		task.CompletedAt = &completedAt.String
	}
	if archivedAt.Valid {
		task.ArchivedAt = &archivedAt.String
	}
	return &task, nil
}

// CreateTask menyimpan tugas baru.
func (r *Repository) CreateTask(id, ownerID, title, details string, status TaskStatus, now string) (*Task, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var position int64
	if err := tx.QueryRow(
		`SELECT COALESCE(MAX(position) + 1, 0) FROM tasks
		 WHERE owner_id = ? AND status = ? AND archived_at IS NULL`,
		ownerID,
		status,
	).Scan(&position); err != nil {
		return nil, err
	}
	var completedAt *string
	if status == TaskStatusDone {
		completedAt = &now
	}
	if _, err := tx.Exec(
		`INSERT INTO tasks (id, owner_id, title, details, status, position, completed_at, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, ownerID, title, details, status, position, completedAt, now, now,
	); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &Task{
		ID:          id,
		OwnerID:     ownerID,
		Title:       title,
		Details:     details,
		Status:      status,
		Position:    position,
		CompletedAt: completedAt,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// ListTasks mengembalikan semua tugas milik pengguna.
func (r *Repository) ListTasks(ownerID string) ([]Task, error) {
	rows, err := r.db.Query(
		`SELECT id, owner_id, title, details, status, position, completed_at, archived_at, created_at, updated_at
		 FROM tasks WHERE owner_id = ? AND archived_at IS NULL
		 ORDER BY CASE status WHEN 'todo' THEN 0 WHEN 'in_progress' THEN 1 WHEN 'done' THEN 2 END,
		          position, created_at`,
		ownerID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var tasks []Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *task)
	}
	return tasks, rows.Err()
}

// ListArchivedTasks mengembalikan arsip terbaru milik pengguna.
func (r *Repository) ListArchivedTasks(ownerID string) ([]Task, error) {
	rows, err := r.db.Query(
		`SELECT id, owner_id, title, details, status, position, completed_at, archived_at, created_at, updated_at
		 FROM tasks WHERE owner_id = ? AND archived_at IS NOT NULL
		 ORDER BY archived_at DESC, created_at DESC, id`,
		ownerID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var tasks []Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *task)
	}
	return tasks, rows.Err()
}

// GetTaskByID mencari tugas berdasarkan id dan owner.
func (r *Repository) GetTaskByID(id, ownerID string) (*Task, error) {
	task, err := scanTask(r.db.QueryRow(
		`SELECT id, owner_id, title, details, status, position, completed_at, archived_at, created_at, updated_at
		 FROM tasks WHERE id = ? AND owner_id = ?`,
		id, ownerID,
	))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return task, nil
}

// UpdateTask memperbarui hanya field yang diberikan.
func (r *Repository) UpdateTask(id, ownerID string, req UpdateRequest, now string) (*Task, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	task, err := scanTask(tx.QueryRow(
		`SELECT id, owner_id, title, details, status, position, completed_at, archived_at, created_at, updated_at
		 FROM tasks WHERE id = ? AND owner_id = ? AND archived_at IS NULL`,
		id, ownerID,
	))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	oldStatus, oldPosition := task.Status, task.Position
	newStatus, newPosition := oldStatus, oldPosition
	if req.Status != nil {
		newStatus = *req.Status
	}
	if req.Position != nil {
		newPosition = *req.Position
	}
	if newStatus != oldStatus || newPosition != oldPosition {
		var destinationCount int64
		if err := tx.QueryRow(
			`SELECT COUNT(*) FROM tasks WHERE owner_id = ? AND status = ? AND archived_at IS NULL AND id != ?`,
			ownerID,
			newStatus,
			id,
		).Scan(&destinationCount); err != nil {
			return nil, err
		}
		if req.Position == nil {
			newPosition = destinationCount
		} else if newPosition > destinationCount {
			newPosition = destinationCount
		}

		if newStatus == oldStatus {
			if newPosition < oldPosition {
				_, err = tx.Exec(
					`UPDATE tasks SET position = position + 1
					 WHERE owner_id = ? AND status = ? AND archived_at IS NULL AND id != ? AND position >= ? AND position < ?`,
					ownerID, oldStatus, id, newPosition, oldPosition,
				)
			} else if newPosition > oldPosition {
				_, err = tx.Exec(
					`UPDATE tasks SET position = position - 1
					 WHERE owner_id = ? AND status = ? AND archived_at IS NULL AND id != ? AND position > ? AND position <= ?`,
					ownerID, oldStatus, id, oldPosition, newPosition,
				)
			}
		} else {
			if _, err = tx.Exec(
				`UPDATE tasks SET position = position - 1
				 WHERE owner_id = ? AND status = ? AND archived_at IS NULL AND position > ?`,
				ownerID, oldStatus, oldPosition,
			); err == nil {
				_, err = tx.Exec(
					`UPDATE tasks SET position = position + 1
					 WHERE owner_id = ? AND status = ? AND archived_at IS NULL AND position >= ?`,
					ownerID, newStatus, newPosition,
				)
			}
		}
		if err != nil {
			return nil, err
		}
		task.Status, task.Position = newStatus, newPosition
	}
	if oldStatus != TaskStatusDone && newStatus == TaskStatusDone {
		task.CompletedAt = &now
	} else if oldStatus == TaskStatusDone && newStatus != TaskStatusDone {
		task.CompletedAt = nil
	}
	if req.Title != nil {
		task.Title = *req.Title
	}
	if req.Details != nil {
		task.Details = *req.Details
	}
	task.UpdatedAt = now

	if _, err := tx.Exec(
		`UPDATE tasks SET title = ?, details = ?, status = ?, position = ?, completed_at = ?, updated_at = ?
		 WHERE id = ? AND owner_id = ?`,
		task.Title, task.Details, task.Status, task.Position, task.CompletedAt, now, id, ownerID,
	); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return task, nil
}

// DeleteTask menghapus tugas milik pengguna.
func (r *Repository) DeleteTask(id, ownerID string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var status TaskStatus
	var position int64
	var archivedAt sql.NullString
	if err := tx.QueryRow(
		`SELECT status, position, archived_at FROM tasks WHERE id = ? AND owner_id = ?`,
		id,
		ownerID,
	).Scan(&status, &position, &archivedAt); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM tasks WHERE id = ? AND owner_id = ?`, id, ownerID); err != nil {
		return err
	}
	if !archivedAt.Valid {
		if _, err := tx.Exec(
			`UPDATE tasks SET position = position - 1
			 WHERE owner_id = ? AND status = ? AND archived_at IS NULL AND position > ?`,
			ownerID,
			status,
			position,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// GetArchiveSettings mengembalikan retensi arsip milik pengguna.
func (r *Repository) GetArchiveSettings(ownerID string) (ArchiveSettings, error) {
	settings := ArchiveSettings{ArchiveAfterDays: DefaultArchiveAfterDays}
	err := r.db.QueryRow(
		`SELECT archive_after_days FROM task_settings WHERE owner_id = ?`,
		ownerID,
	).Scan(&settings.ArchiveAfterDays)
	if err != nil && err != sql.ErrNoRows {
		return ArchiveSettings{}, err
	}
	return settings, nil
}

// SaveArchiveSettings menyimpan retensi arsip milik pengguna.
func (r *Repository) SaveArchiveSettings(ownerID string, settings ArchiveSettings, now string) error {
	_, err := r.db.Exec(
		`INSERT INTO task_settings (owner_id, archive_after_days, updated_at)
		 VALUES (?, ?, ?)
		 ON CONFLICT(owner_id) DO UPDATE SET
		   archive_after_days = excluded.archive_after_days,
		   updated_at = excluded.updated_at`,
		ownerID,
		settings.ArchiveAfterDays,
		now,
	)
	return err
}

// ArchiveTask mengarsipkan task Done milik pengguna.
func (r *Repository) ArchiveTask(id, ownerID, now string) (*Task, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	task, err := scanTask(tx.QueryRow(
		`SELECT id, owner_id, title, details, status, position, completed_at, archived_at, created_at, updated_at
		 FROM tasks WHERE id = ? AND owner_id = ? AND archived_at IS NULL`,
		id,
		ownerID,
	))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	if task.Status != TaskStatusDone {
		return nil, ErrTaskNotDone
	}
	if _, err := tx.Exec(
		`UPDATE tasks SET archived_at = ?, updated_at = ? WHERE id = ? AND owner_id = ?`,
		now,
		now,
		id,
		ownerID,
	); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(
		`UPDATE tasks SET position = position - 1
		 WHERE owner_id = ? AND status = ? AND archived_at IS NULL AND position > ?`,
		ownerID,
		TaskStatusDone,
		task.Position,
	); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	task.ArchivedAt = &now
	task.UpdatedAt = now
	return task, nil
}

// RestoreTask mengembalikan task ke kelompok Done aktif.
func (r *Repository) RestoreTask(id, ownerID, now string) (*Task, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	task, err := scanTask(tx.QueryRow(
		`SELECT id, owner_id, title, details, status, position, completed_at, archived_at, created_at, updated_at
		 FROM tasks WHERE id = ? AND owner_id = ? AND archived_at IS NOT NULL`,
		id,
		ownerID,
	))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	var position int64
	if err := tx.QueryRow(
		`SELECT COUNT(*) FROM tasks WHERE owner_id = ? AND status = ? AND archived_at IS NULL`,
		ownerID,
		TaskStatusDone,
	).Scan(&position); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(
		`UPDATE tasks SET archived_at = NULL, completed_at = ?, position = ?, updated_at = ?
		 WHERE id = ? AND owner_id = ?`,
		now,
		position,
		now,
		id,
		ownerID,
	); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	task.ArchivedAt = nil
	task.CompletedAt = &now
	task.Position = position
	task.UpdatedAt = now
	return task, nil
}

// ArchiveExpiredTasks mengarsipkan task Done sesuai retensi tiap pengguna.
func (r *Repository) ArchiveExpiredTasks(ctx context.Context, now time.Time) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	nowText := now.UTC().Format(time.RFC3339)
	rows, err := tx.Query(
		`SELECT id FROM tasks AS t
		 WHERE status = 'done' AND archived_at IS NULL AND completed_at IS NOT NULL
		   AND julianday(completed_at) <= julianday(?) - COALESCE(
		     (SELECT archive_after_days FROM task_settings WHERE owner_id = t.owner_id), ?
		   )
		 ORDER BY owner_id, position, id`,
		nowText,
		DefaultArchiveAfterDays,
	)
	if err != nil {
		return 0, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return 0, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, err
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}

	var archived int64
	for _, id := range ids {
		task, err := scanTask(tx.QueryRow(
			`SELECT id, owner_id, title, details, status, position, completed_at, archived_at, created_at, updated_at
			 FROM tasks WHERE id = ? AND status = 'done' AND archived_at IS NULL`,
			id,
		))
		if err != nil {
			if err == sql.ErrNoRows {
				continue
			}
			return 0, err
		}
		result, err := tx.Exec(
			`UPDATE tasks SET archived_at = ?, updated_at = ? WHERE id = ? AND archived_at IS NULL`,
			nowText,
			nowText,
			id,
		)
		if err != nil {
			return 0, err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return 0, err
		}
		if affected == 0 {
			continue
		}
		if _, err := tx.Exec(
			`UPDATE tasks SET position = position - 1
			 WHERE owner_id = ? AND status = ? AND archived_at IS NULL AND position > ?`,
			task.OwnerID,
			TaskStatusDone,
			task.Position,
		); err != nil {
			return 0, err
		}
		archived += affected
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return archived, nil
}
