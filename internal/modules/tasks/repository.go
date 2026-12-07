// Package tasks — lapisan penyimpanan SQLite untuk tugas, grup, dan workspace.
package tasks

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/gatralaya/framework/internal/modules/workspaces"
)

// Migrations membuat skema tugas yang mengikuti workspace.
// Tabel workspace dikelola modul workspaces dan diterapkan lebih dulu.
const Migrations = `
CREATE TABLE IF NOT EXISTS tasks (
    id TEXT PRIMARY KEY,
    owner_id TEXT NOT NULL,
    workspace_id TEXT,
    created_by_id TEXT,
    title TEXT NOT NULL,
    details TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'todo',
    position INTEGER NOT NULL DEFAULT 0,
    assignee_id TEXT,
    assigned_by_id TEXT,
    assigned_at TEXT,
    completed_at TEXT,
    archived_at TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS task_settings (
    workspace_id TEXT PRIMARY KEY,
    archive_after_days INTEGER NOT NULL DEFAULT 7 CHECK (archive_after_days > 0),
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS task_groups (
    id TEXT NOT NULL,
    workspace_id TEXT NOT NULL,
    owner_id TEXT NOT NULL,
    name TEXT NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    is_done INTEGER NOT NULL DEFAULT 0,
    is_default INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (workspace_id, id)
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

// RunMigrations menerapkan skema tasks dan memigrasikan data lama ke workspace.
func (r *Repository) RunMigrations() error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// Skema workspace harus tersedia sebelum migrasi data tugas lama.
	if err := workspaces.ApplySchema(tx); err != nil {
		return err
	}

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

	renamedTasks, err := renameTasksWithStatusCheck(tx)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(Migrations); err != nil {
		return err
	}
	if renamedTasks {
		if err := copyLegacyTasks(tx); err != nil {
			return err
		}
	}

	columns, err := taskColumns(tx)
	if err != nil {
		return err
	}
	additions := []struct {
		name string
		sql  string
	}{
		{"workspace_id", `ALTER TABLE tasks ADD COLUMN workspace_id TEXT`},
		{"created_by_id", `ALTER TABLE tasks ADD COLUMN created_by_id TEXT`},
		{"assignee_id", `ALTER TABLE tasks ADD COLUMN assignee_id TEXT`},
		{"assigned_by_id", `ALTER TABLE tasks ADD COLUMN assigned_by_id TEXT`},
		{"assigned_at", `ALTER TABLE tasks ADD COLUMN assigned_at TEXT`},
	}
	for _, addition := range additions {
		if columns[addition.name] {
			continue
		}
		if _, err := tx.Exec(addition.sql); err != nil {
			return err
		}
	}

	now := Now()
	if err := seedPersonalWorkspaces(tx, now); err != nil {
		return err
	}
	if err := migrateTaskGroupsSchema(tx); err != nil {
		return err
	}
	if err := migrateTaskSettingsSchema(tx); err != nil {
		return err
	}
	if _, err := tx.Exec(`
		UPDATE tasks
		SET workspace_id = (
			SELECT w.id FROM workspaces AS w
			JOIN workspace_members AS m ON m.workspace_id = w.id
			WHERE w.type = 'personal' AND m.user_id = tasks.owner_id
			LIMIT 1
		)
		WHERE workspace_id IS NULL
	`); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`UPDATE tasks SET created_by_id = owner_id WHERE created_by_id IS NULL`,
	); err != nil {
		return err
	}
	if err := seedDefaultGroupsForAllWorkspaces(tx, now); err != nil {
		return err
	}
	if _, err := tx.Exec(`
		CREATE INDEX IF NOT EXISTS idx_tasks_workspace_status_position
			ON tasks(workspace_id, status, position);
		CREATE INDEX IF NOT EXISTS idx_tasks_workspace_archived
			ON tasks(workspace_id, archived_at, status);
		CREATE INDEX IF NOT EXISTS idx_tasks_assignee
			ON tasks(assignee_id);
	`); err != nil {
		return err
	}
	return tx.Commit()
}

// SeedStarterTasks menambahkan personal workspace, grup, dan sepuluh tugas awal.
func SeedStarterTasks(tx *sql.Tx, ownerID, lang, now string) error {
	workspace, err := workspaces.EnsurePersonalWorkspaceTx(tx, ownerID, now)
	if err != nil {
		return err
	}
	if err := seedDefaultTaskGroups(tx, workspace.ID, ownerID, now); err != nil {
		return err
	}
	titles := starterTaskTitles(lang)
	for position, title := range titles {
		if _, err := tx.Exec(
			`INSERT INTO tasks (
				id, owner_id, workspace_id, created_by_id, title, details, status, position,
				created_at, updated_at
			 ) VALUES (?, ?, ?, ?, ?, '', ?, ?, ?, ?)`,
			mustID(), ownerID, workspace.ID, ownerID, title, TaskStatusTodo, position, now, now,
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
	return tableColumns(tx, "tasks")
}

func tableColumns(tx *sql.Tx, table string) (map[string]bool, error) {
	rows, err := tx.Query(`PRAGMA table_info(` + table + `)`)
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

func tableExists(tx *sql.Tx, name string) (bool, error) {
	var exists bool
	err := tx.QueryRow(
		`SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?)`,
		name,
	).Scan(&exists)
	return exists, err
}

func tableExistsDB(db *sql.DB, name string) (bool, error) {
	var exists bool
	err := db.QueryRow(
		`SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?)`,
		name,
	).Scan(&exists)
	return exists, err
}

func renameTasksWithStatusCheck(tx *sql.Tx) (bool, error) {
	var schema sql.NullString
	if err := tx.QueryRow(
		`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'tasks'`,
	).Scan(&schema); err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	if !schema.Valid || !strings.Contains(strings.ToUpper(schema.String), "CHECK") {
		return false, nil
	}
	if _, err := tx.Exec(`ALTER TABLE tasks RENAME TO tasks_legacy_status`); err != nil {
		return false, err
	}
	return true, nil
}

func copyLegacyTasks(tx *sql.Tx) error {
	if _, err := tx.Exec(`
		INSERT INTO tasks (
			id, owner_id, title, details, status, position,
			completed_at, archived_at, created_at, updated_at
		)
		SELECT
			id, owner_id, title, details, status, position,
			completed_at, archived_at, created_at, updated_at
		FROM tasks_legacy_status
	`); err != nil {
		return err
	}
	_, err := tx.Exec(`DROP TABLE tasks_legacy_status`)
	return err
}

func migrateTaskGroupsSchema(tx *sql.Tx) error {
	exists, err := tableExists(tx, "task_groups")
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	columns, err := tableColumns(tx, "task_groups")
	if err != nil {
		return err
	}
	if !columns["workspace_id"] {
		if _, err := tx.Exec(`
			CREATE TABLE task_groups_workspace (
				id TEXT NOT NULL,
				workspace_id TEXT NOT NULL,
				owner_id TEXT NOT NULL,
				name TEXT NOT NULL,
				position INTEGER NOT NULL DEFAULT 0,
				is_done INTEGER NOT NULL DEFAULT 0,
				is_default INTEGER NOT NULL DEFAULT 0,
				created_at TEXT NOT NULL,
				updated_at TEXT NOT NULL,
				PRIMARY KEY (workspace_id, id)
			)
		`); err != nil {
			return err
		}
		if _, err := tx.Exec(`
			INSERT INTO task_groups_workspace (
				id, workspace_id, owner_id, name, position, is_done, is_default, created_at, updated_at
			)
			SELECT
				g.id,
				COALESCE((
					SELECT w.id FROM workspaces AS w
					JOIN workspace_members AS m ON m.workspace_id = w.id
					WHERE w.type = 'personal' AND m.user_id = g.owner_id
					LIMIT 1
				), ''),
				g.owner_id, g.name, g.position, g.is_done, g.is_default, g.created_at, g.updated_at
			FROM task_groups AS g
		`); err != nil {
			return err
		}
		if _, err := tx.Exec(`DROP TABLE task_groups`); err != nil {
			return err
		}
		if _, err := tx.Exec(`ALTER TABLE task_groups_workspace RENAME TO task_groups`); err != nil {
			return err
		}
	}
	_, err = tx.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS idx_task_groups_workspace_name_nocase
			ON task_groups(workspace_id, name COLLATE NOCASE);
		CREATE INDEX IF NOT EXISTS idx_task_groups_workspace_position
			ON task_groups(workspace_id, position);
	`)
	return err
}

func migrateTaskSettingsSchema(tx *sql.Tx) error {
	exists, err := tableExists(tx, "task_settings")
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	columns, err := tableColumns(tx, "task_settings")
	if err != nil {
		return err
	}
	if !columns["workspace_id"] {
		if _, err := tx.Exec(`
			CREATE TABLE task_settings_workspace (
				workspace_id TEXT PRIMARY KEY,
				archive_after_days INTEGER NOT NULL DEFAULT 7 CHECK (archive_after_days > 0),
				updated_at TEXT NOT NULL
			)
		`); err != nil {
			return err
		}
		if _, err := tx.Exec(`
			INSERT INTO task_settings_workspace (workspace_id, archive_after_days, updated_at)
			SELECT
				COALESCE((
					SELECT w.id FROM workspaces AS w
					JOIN workspace_members AS m ON m.workspace_id = w.id
					WHERE w.type = 'personal' AND m.user_id = s.owner_id
					LIMIT 1
				), ''),
				s.archive_after_days,
				s.updated_at
			FROM task_settings AS s
			WHERE COALESCE((
				SELECT w.id FROM workspaces AS w
				JOIN workspace_members AS m ON m.workspace_id = w.id
				WHERE w.type = 'personal' AND m.user_id = s.owner_id
				LIMIT 1
			), '') != ''
		`); err != nil {
			return err
		}
		if _, err := tx.Exec(`DROP TABLE task_settings`); err != nil {
			return err
		}
		if _, err := tx.Exec(`ALTER TABLE task_settings_workspace RENAME TO task_settings`); err != nil {
			return err
		}
	}
	return nil
}

func seedPersonalWorkspaces(tx *sql.Tx, now string) error {
	userIDs := make(map[string]bool)
	hasUsers, err := tableExists(tx, "users")
	if err != nil {
		return err
	}
	if hasUsers {
		rows, err := tx.Query(`SELECT id FROM users`)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				_ = rows.Close()
				return err
			}
			userIDs[id] = true
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}
	}

	for _, table := range []string{"tasks", "task_groups", "task_settings"} {
		exists, err := tableExists(tx, table)
		if err != nil || !exists {
			if err != nil {
				return err
			}
			continue
		}
		columns, err := tableColumns(tx, table)
		if err != nil {
			return err
		}
		if !columns["owner_id"] {
			continue
		}
		rows, err := tx.Query(`SELECT DISTINCT owner_id FROM ` + table)
		if err != nil {
			return err
		}
		for rows.Next() {
			var ownerID string
			if err := rows.Scan(&ownerID); err != nil {
				_ = rows.Close()
				return err
			}
			if ownerID != "" {
				userIDs[ownerID] = true
			}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}
	}

	for userID := range userIDs {
		if _, err := workspaces.EnsurePersonalWorkspaceTx(tx, userID, now); err != nil {
			return err
		}
	}
	return nil
}

func seedDefaultGroupsForAllWorkspaces(tx *sql.Tx, now string) error {
	rows, err := tx.Query(`SELECT id, created_by_id FROM workspaces`)
	if err != nil {
		return err
	}
	type workspaceOwner struct {
		id      string
		ownerID string
	}
	var workspaces []workspaceOwner
	for rows.Next() {
		var item workspaceOwner
		if err := rows.Scan(&item.id, &item.ownerID); err != nil {
			_ = rows.Close()
			return err
		}
		workspaces = append(workspaces, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, workspace := range workspaces {
		if err := seedDefaultTaskGroups(tx, workspace.id, workspace.ownerID, now); err != nil {
			return err
		}
	}
	return nil
}

func seedDefaultTaskGroups(tx *sql.Tx, workspaceID, ownerID, now string) error {
	defaults := []struct {
		id       string
		name     string
		position int64
		isDone   bool
	}{
		{id: "todo", name: "Todo", position: 0, isDone: false},
		{id: "in_progress", name: "In Progress", position: 1, isDone: false},
		{id: "done", name: "Done", position: 2, isDone: true},
	}
	for _, group := range defaults {
		if _, err := tx.Exec(`
			INSERT INTO task_groups (
				id, workspace_id, owner_id, name, position, is_done, is_default, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, 1, ?, ?)
			ON CONFLICT(workspace_id, id) DO NOTHING
		`,
			group.id,
			workspaceID,
			ownerID,
			group.name,
			group.position,
			group.isDone,
			now,
			now,
		); err != nil {
			return err
		}
	}
	return nil
}

// usersByIDs memuat email pengguna dalam satu query batch bila tabel users ada.
func (r *Repository) usersByIDs(ids []string) (map[string]UserRef, error) {
	refs := make(map[string]UserRef, len(ids))
	unique := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id != "" && !unique[id] {
			unique[id] = true
			refs[id] = UserRef{ID: id}
		}
	}
	if len(unique) == 0 {
		return refs, nil
	}
	exists, err := tableExistsDB(r.db, "users")
	if err != nil || !exists {
		return refs, err
	}
	args := make([]any, 0, len(unique))
	placeholders := make([]string, 0, len(unique))
	for id := range unique {
		args = append(args, id)
		placeholders = append(placeholders, "?")
	}
	rows, err := r.db.Query(
		`SELECT id, email FROM users WHERE id IN (`+strings.Join(placeholders, ",")+`)`,
		args...,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var ref UserRef
		if err := rows.Scan(&ref.ID, &ref.Email); err != nil {
			return nil, err
		}
		refs[ref.ID] = ref
	}
	return refs, rows.Err()
}

func scanTask(scanner rowScanner) (*Task, error) {
	var task Task
	var status string
	var workspaceID, createdByID, assigneeID, assignedByID sql.NullString
	var assignedAt, completedAt, archivedAt sql.NullString
	if err := scanner.Scan(
		&task.ID,
		&task.OwnerID,
		&workspaceID,
		&createdByID,
		&task.Title,
		&task.Details,
		&status,
		&task.Position,
		&assigneeID,
		&assignedByID,
		&assignedAt,
		&completedAt,
		&archivedAt,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}
	task.Status = TaskStatus(status)
	task.WorkspaceID = workspaceID.String
	task.CreatedByID = createdByID.String
	if assigneeID.Valid {
		task.AssigneeID = &assigneeID.String
	}
	if assignedByID.Valid {
		task.AssignedByID = &assignedByID.String
	}
	if assignedAt.Valid {
		task.AssignedAt = &assignedAt.String
	}
	if completedAt.Valid {
		task.CompletedAt = &completedAt.String
	}
	if archivedAt.Valid {
		task.ArchivedAt = &archivedAt.String
	}
	return &task, nil
}

const taskSelectColumns = `t.id, t.owner_id, t.workspace_id, t.created_by_id, t.title, t.details,
	t.status, t.position, t.assignee_id, t.assigned_by_id, t.assigned_at,
	t.completed_at, t.archived_at, t.created_at, t.updated_at`

// EnrichTask mengisi identitas created_by, assignee, dan assigned_by.
func (r *Repository) EnrichTask(task *Task) error {
	refs, err := r.taskUserRefs([]Task{*task})
	if err != nil {
		return err
	}
	applyTaskUserRefs(task, refs)
	return nil
}

func (r *Repository) taskUserRefs(items []Task) (map[string]UserRef, error) {
	var ids []string
	for _, item := range items {
		if item.CreatedByID != "" {
			ids = append(ids, item.CreatedByID)
		}
		if item.AssigneeID != nil {
			ids = append(ids, *item.AssigneeID)
		}
		if item.AssignedByID != nil {
			ids = append(ids, *item.AssignedByID)
		}
	}
	return r.usersByIDs(ids)
}

func applyTaskUserRefs(item *Task, refs map[string]UserRef) {
	if item.CreatedByID != "" {
		ref := refs[item.CreatedByID]
		item.CreatedBy = &UserRef{ID: item.CreatedByID, Email: ref.Email}
	}
	if item.AssigneeID != nil {
		ref := refs[*item.AssigneeID]
		item.Assignee = &UserRef{ID: *item.AssigneeID, Email: ref.Email}
	}
	if item.AssignedByID != nil {
		ref := refs[*item.AssignedByID]
		item.AssignedBy = &UserRef{ID: *item.AssignedByID, Email: ref.Email}
	}
}

func (r *Repository) enrichTasks(items []Task) error {
	refs, err := r.taskUserRefs(items)
	if err != nil {
		return err
	}
	for i := range items {
		applyTaskUserRefs(&items[i], refs)
	}
	return nil
}

// CreateTask menyimpan tugas baru dalam workspace.
func (r *Repository) CreateTask(
	id, workspaceID, actorID, title, details string,
	status TaskStatus, assigneeID *string, now string,
) (*Task, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var position int64
	if err := tx.QueryRow(
		`SELECT COALESCE(MAX(position) + 1, 0) FROM tasks
		 WHERE workspace_id = ? AND status = ? AND archived_at IS NULL`,
		workspaceID,
		status,
	).Scan(&position); err != nil {
		return nil, err
	}
	var completedAt *string
	if status == TaskStatusDone {
		completedAt = &now
	}
	var assignedByID *string
	var assignedAt *string
	if assigneeID != nil {
		assignedByID = &actorID
		assignedAt = &now
	}
	if _, err := tx.Exec(
		`INSERT INTO tasks (
			id, owner_id, workspace_id, created_by_id, title, details, status, position,
			assignee_id, assigned_by_id, assigned_at, completed_at, created_at, updated_at
		 ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, actorID, workspaceID, actorID, title, details, status, position,
		assigneeID, assignedByID, assignedAt, completedAt, now, now,
	); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &Task{
		ID:           id,
		OwnerID:      actorID,
		WorkspaceID:  workspaceID,
		CreatedByID:  actorID,
		Title:        title,
		Details:      details,
		Status:       status,
		Position:     position,
		AssigneeID:   assigneeID,
		AssignedByID: assignedByID,
		AssignedAt:   assignedAt,
		CompletedAt:  completedAt,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

// ListWorkspaceTasks mengembalikan semua tugas aktif dalam workspace.
func (r *Repository) ListWorkspaceTasks(workspaceID string) ([]Task, error) {
	rows, err := r.db.Query(
		`SELECT `+taskSelectColumns+`
		 FROM tasks AS t
		 JOIN task_groups AS g ON g.workspace_id = t.workspace_id AND g.id = t.status
		 WHERE t.workspace_id = ? AND t.archived_at IS NULL
		 ORDER BY g.position, t.position, t.created_at`,
		workspaceID,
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
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := r.enrichTasks(tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

// ListWorkspaceArchivedTasks mengembalikan arsip terbaru dalam workspace.
func (r *Repository) ListWorkspaceArchivedTasks(workspaceID string) ([]Task, error) {
	rows, err := r.db.Query(
		`SELECT `+taskSelectColumns+`
		 FROM tasks AS t WHERE t.workspace_id = ? AND t.archived_at IS NOT NULL
		 ORDER BY t.archived_at DESC, t.created_at DESC, t.id`,
		workspaceID,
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
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := r.enrichTasks(tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

// GetTaskAnyByID mencari tugas berdasarkan id saja.
func (r *Repository) GetTaskAnyByID(id string) (*Task, error) {
	task, err := scanTask(r.db.QueryRow(
		`SELECT `+taskSelectColumns+` FROM tasks AS t WHERE t.id = ?`,
		id,
	))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return task, nil
}

// GetTaskInWorkspace mencari tugas pada workspace tertentu.
func (r *Repository) GetTaskInWorkspace(id, workspaceID string) (*Task, error) {
	task, err := scanTask(r.db.QueryRow(
		`SELECT `+taskSelectColumns+` FROM tasks AS t
		 WHERE t.id = ? AND t.workspace_id = ?`,
		id, workspaceID,
	))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return task, nil
}

// UpdateTaskInWorkspace memperbarui field, posisi, dan assignment secara atomik.
func (r *Repository) UpdateTaskInWorkspace(
	id, workspaceID, actorID string, req UpdateRequest, now string,
) (*Task, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	task, err := scanTask(tx.QueryRow(
		`SELECT `+taskSelectColumns+` FROM tasks AS t
		 WHERE t.id = ? AND t.workspace_id = ? AND t.archived_at IS NULL`,
		id, workspaceID,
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
			`SELECT COUNT(*) FROM tasks
			 WHERE workspace_id = ? AND status = ? AND archived_at IS NULL AND id != ?`,
			workspaceID,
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
					 WHERE workspace_id = ? AND status = ? AND archived_at IS NULL
					   AND id != ? AND position >= ? AND position < ?`,
					workspaceID, oldStatus, id, newPosition, oldPosition,
				)
			} else if newPosition > oldPosition {
				_, err = tx.Exec(
					`UPDATE tasks SET position = position - 1
					 WHERE workspace_id = ? AND status = ? AND archived_at IS NULL
					   AND id != ? AND position > ? AND position <= ?`,
					workspaceID, oldStatus, id, oldPosition, newPosition,
				)
			}
		} else {
			if _, err = tx.Exec(
				`UPDATE tasks SET position = position - 1
				 WHERE workspace_id = ? AND status = ? AND archived_at IS NULL AND position > ?`,
				workspaceID, oldStatus, oldPosition,
			); err == nil {
				_, err = tx.Exec(
					`UPDATE tasks SET position = position + 1
					 WHERE workspace_id = ? AND status = ? AND archived_at IS NULL AND position >= ?`,
					workspaceID, newStatus, newPosition,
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
	if req.AssigneeID.Set {
		if req.AssigneeID.Value == nil {
			task.AssigneeID = nil
			task.AssignedByID = nil
			task.AssignedAt = nil
		} else {
			task.AssigneeID = req.AssigneeID.Value
			task.AssignedByID = &actorID
			task.AssignedAt = &now
		}
	}
	task.UpdatedAt = now

	if _, err := tx.Exec(
		`UPDATE tasks
		 SET title = ?, details = ?, status = ?, position = ?, completed_at = ?,
		     assignee_id = ?, assigned_by_id = ?, assigned_at = ?, updated_at = ?
		 WHERE id = ? AND workspace_id = ?`,
		task.Title, task.Details, task.Status, task.Position, task.CompletedAt,
		task.AssigneeID, task.AssignedByID, task.AssignedAt, now, id, workspaceID,
	); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return task, nil
}

// DeleteTaskInWorkspace menghapus tugas dan merapatkan posisi pada workspace.
func (r *Repository) DeleteTaskInWorkspace(id, workspaceID string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var status TaskStatus
	var position int64
	var archivedAt sql.NullString
	if err := tx.QueryRow(
		`SELECT status, position, archived_at FROM tasks WHERE id = ? AND workspace_id = ?`,
		id,
		workspaceID,
	).Scan(&status, &position, &archivedAt); err != nil {
		if err == sql.ErrNoRows {
			return ErrTaskNotFound
		}
		return err
	}
	if _, err := tx.Exec(`DELETE FROM tasks WHERE id = ? AND workspace_id = ?`, id, workspaceID); err != nil {
		return err
	}
	if !archivedAt.Valid {
		if _, err := tx.Exec(
			`UPDATE tasks SET position = position - 1
			 WHERE workspace_id = ? AND status = ? AND archived_at IS NULL AND position > ?`,
			workspaceID,
			status,
			position,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// GetWorkspaceArchiveSettings mengembalikan retensi arsip workspace.
func (r *Repository) GetWorkspaceArchiveSettings(workspaceID string) (ArchiveSettings, error) {
	settings := ArchiveSettings{ArchiveAfterDays: DefaultArchiveAfterDays}
	err := r.db.QueryRow(
		`SELECT archive_after_days FROM task_settings WHERE workspace_id = ?`,
		workspaceID,
	).Scan(&settings.ArchiveAfterDays)
	if err != nil && err != sql.ErrNoRows {
		return ArchiveSettings{}, err
	}
	return settings, nil
}

// SaveWorkspaceArchiveSettings menyimpan retensi arsip workspace.
func (r *Repository) SaveWorkspaceArchiveSettings(workspaceID string, settings ArchiveSettings, now string) error {
	_, err := r.db.Exec(
		`INSERT INTO task_settings (workspace_id, archive_after_days, updated_at)
		 VALUES (?, ?, ?)
		 ON CONFLICT(workspace_id) DO UPDATE SET
		   archive_after_days = excluded.archive_after_days,
		   updated_at = excluded.updated_at`,
		workspaceID,
		settings.ArchiveAfterDays,
		now,
	)
	return err
}

// ArchiveTaskInWorkspace mengarsipkan task Done dalam workspace.
func (r *Repository) ArchiveTaskInWorkspace(id, workspaceID, now string) (*Task, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	task, err := scanTask(tx.QueryRow(
		`SELECT `+taskSelectColumns+` FROM tasks AS t
		 WHERE t.id = ? AND t.workspace_id = ? AND t.archived_at IS NULL`,
		id,
		workspaceID,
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
		`UPDATE tasks SET archived_at = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
		now,
		now,
		id,
		workspaceID,
	); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(
		`UPDATE tasks SET position = position - 1
		 WHERE workspace_id = ? AND status = ? AND archived_at IS NULL AND position > ?`,
		workspaceID,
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

// RestoreTaskInWorkspace mengembalikan task ke kelompok Done aktif.
func (r *Repository) RestoreTaskInWorkspace(id, workspaceID, now string) (*Task, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	task, err := scanTask(tx.QueryRow(
		`SELECT `+taskSelectColumns+` FROM tasks AS t
		 WHERE t.id = ? AND t.workspace_id = ? AND t.archived_at IS NOT NULL`,
		id,
		workspaceID,
	))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	var position int64
	if err := tx.QueryRow(
		`SELECT COUNT(*) FROM tasks WHERE workspace_id = ? AND status = ? AND archived_at IS NULL`,
		workspaceID,
		TaskStatusDone,
	).Scan(&position); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(
		`UPDATE tasks SET archived_at = NULL, completed_at = ?, position = ?, updated_at = ?
		 WHERE id = ? AND workspace_id = ?`,
		now,
		position,
		now,
		id,
		workspaceID,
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

// ArchiveExpiredTasks mengarsipkan task Done sesuai retensi tiap workspace.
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
		`SELECT t.id FROM tasks AS t
		 LEFT JOIN task_settings AS s ON s.workspace_id = t.workspace_id
		 WHERE t.status = 'done' AND t.archived_at IS NULL AND t.completed_at IS NOT NULL
		   AND julianday(t.completed_at) <= julianday(?) - COALESCE(s.archive_after_days, ?)
		 ORDER BY t.workspace_id, t.position, t.id`,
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
			`SELECT `+taskSelectColumns+` FROM tasks AS t
			 WHERE t.id = ? AND t.status = 'done' AND t.archived_at IS NULL`,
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
			 WHERE workspace_id = ? AND status = ? AND archived_at IS NULL AND position > ?`,
			task.WorkspaceID,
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

// ---- Grup tugas berbasis workspace ----

// EnsureTaskGroups memastikan workspace personal pengguna memiliki grup bawaan.
func (r *Repository) EnsureTaskGroups(ownerID, now string) error {
	_, err := r.ensurePersonalWorkspace(ownerID, now)
	return err
}

// EnsureWorkspaceTaskGroups memastikan workspace memiliki grup bawaan.
func (r *Repository) EnsureWorkspaceTaskGroups(workspaceID, ownerID, now string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := seedDefaultTaskGroups(tx, workspaceID, ownerID, now); err != nil {
		return err
	}
	return tx.Commit()
}

// ListWorkspaceTaskGroups mengembalikan grup workspace dalam urutan tampil.
func (r *Repository) ListWorkspaceTaskGroups(workspaceID string) ([]TaskGroup, error) {
	rows, err := r.db.Query(`
		SELECT id, workspace_id, owner_id, name, position, is_done, is_default, created_at, updated_at
		FROM task_groups
		WHERE workspace_id = ?
		ORDER BY position, id
	`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var groups []TaskGroup
	for rows.Next() {
		var group TaskGroup
		var isDone, isDefault int
		if err := rows.Scan(
			&group.ID,
			&group.WorkspaceID,
			&group.OwnerID,
			&group.Name,
			&group.Position,
			&isDone,
			&isDefault,
			&group.CreatedAt,
			&group.UpdatedAt,
		); err != nil {
			return nil, err
		}
		group.IsDone = isDone != 0
		group.IsDefault = isDefault != 0
		groups = append(groups, group)
	}
	return groups, rows.Err()
}

// GetWorkspaceTaskGroup mencari grup pada workspace.
func (r *Repository) GetWorkspaceTaskGroup(id, workspaceID string) (*TaskGroup, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, owner_id, name, position, is_done, is_default, created_at, updated_at
		FROM task_groups
		WHERE id = ? AND workspace_id = ?
	`, id, workspaceID)
	return scanTaskGroup(row)
}

func scanTaskGroup(scanner rowScanner) (*TaskGroup, error) {
	var group TaskGroup
	var isDone, isDefault int
	if err := scanner.Scan(
		&group.ID,
		&group.WorkspaceID,
		&group.OwnerID,
		&group.Name,
		&group.Position,
		&isDone,
		&isDefault,
		&group.CreatedAt,
		&group.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	group.IsDone = isDone != 0
	group.IsDefault = isDefault != 0
	return &group, nil
}

// CountTasksInWorkspaceGroup menghitung task aktif pada satu grup workspace.
func (r *Repository) CountTasksInWorkspaceGroup(workspaceID, groupID string) (int64, error) {
	var count int64
	err := r.db.QueryRow(`
		SELECT COUNT(*) FROM tasks
		WHERE workspace_id = ? AND status = ? AND archived_at IS NULL
	`, workspaceID, groupID).Scan(&count)
	return count, err
}

// CreateWorkspaceTaskGroup menyimpan grup baru pada akhir urutan workspace.
func (r *Repository) CreateWorkspaceTaskGroup(workspaceID, ownerID, name string, position int64, now string) (*TaskGroup, error) {
	group := &TaskGroup{
		ID:          mustID(),
		WorkspaceID: workspaceID,
		OwnerID:     ownerID,
		Name:        name,
		Position:    position,
		IsDone:      false,
		IsDefault:   false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	_, err := r.db.Exec(`
		INSERT INTO task_groups (
			id, workspace_id, owner_id, name, position, is_done, is_default, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, 0, 0, ?, ?)
	`, group.ID, workspaceID, ownerID, name, position, now, now)
	if err != nil {
		return nil, err
	}
	return group, nil
}

// UpdateWorkspaceTaskGroup memperbarui nama dan/atau posisi grup workspace.
func (r *Repository) UpdateWorkspaceTaskGroup(
	id, workspaceID string, req UpdateTaskGroupRequest, now string,
) (*TaskGroup, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	group, err := getWorkspaceTaskGroupInTx(tx, id, workspaceID)
	if err != nil {
		return nil, err
	}
	if group == nil {
		return nil, nil
	}

	oldPosition := group.Position
	newPosition := oldPosition
	if req.Position != nil {
		newPosition = *req.Position
	}
	var count int64
	if err := tx.QueryRow(
		`SELECT COUNT(*) FROM task_groups WHERE workspace_id = ?`,
		workspaceID,
	).Scan(&count); err != nil {
		return nil, err
	}
	if count > 0 {
		maxPosition := count - 1
		if newPosition > maxPosition {
			newPosition = maxPosition
		}
	}

	if newPosition != oldPosition {
		if newPosition < oldPosition {
			if _, err := tx.Exec(`
				UPDATE task_groups SET position = position + 1
				WHERE workspace_id = ? AND id != ? AND position >= ? AND position < ?
			`, workspaceID, id, newPosition, oldPosition); err != nil {
				return nil, err
			}
		} else {
			if _, err := tx.Exec(`
				UPDATE task_groups SET position = position - 1
				WHERE workspace_id = ? AND id != ? AND position > ? AND position <= ?
			`, workspaceID, id, oldPosition, newPosition); err != nil {
				return nil, err
			}
		}
	}
	if req.Name != nil {
		group.Name = *req.Name
	}
	group.Position = newPosition
	group.UpdatedAt = now
	if _, err := tx.Exec(`
		UPDATE task_groups
		SET name = ?, position = ?, updated_at = ?
		WHERE id = ? AND workspace_id = ?
	`, group.Name, group.Position, now, id, workspaceID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return group, nil
}

func getWorkspaceTaskGroupInTx(tx *sql.Tx, id, workspaceID string) (*TaskGroup, error) {
	return scanTaskGroup(tx.QueryRow(`
		SELECT id, workspace_id, owner_id, name, position, is_done, is_default, created_at, updated_at
		FROM task_groups
		WHERE id = ? AND workspace_id = ?
	`, id, workspaceID))
}

// DeleteWorkspaceTaskGroup menghapus grup dan menutup gap urutan.
func (r *Repository) DeleteWorkspaceTaskGroup(id, workspaceID string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	group, err := getWorkspaceTaskGroupInTx(tx, id, workspaceID)
	if err != nil {
		return err
	}
	if group == nil {
		return ErrTaskGroupNotFound
	}
	if _, err := tx.Exec(
		`DELETE FROM task_groups WHERE id = ? AND workspace_id = ?`,
		id, workspaceID,
	); err != nil {
		return err
	}
	if _, err := tx.Exec(`
		UPDATE task_groups SET position = position - 1
		WHERE workspace_id = ? AND position > ?
	`, workspaceID, group.Position); err != nil {
		return err
	}
	return tx.Commit()
}

// ---- Wrapper personal workspace untuk kompatibilitas API lama dan tes ----

func (r *Repository) personalWorkspace(ownerID string) (*workspaces.Workspace, error) {
	return workspaces.NewRepository(r.db).GetPersonalWorkspace(ownerID)
}

func (r *Repository) ensurePersonalWorkspace(ownerID, now string) (*workspaces.Workspace, error) {
	return workspaces.NewRepository(r.db).EnsurePersonalWorkspace(ownerID, now)
}

// ListTasks mengembalikan tugas pada workspace personal pengguna.
func (r *Repository) ListTasks(ownerID string) ([]Task, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil || workspace == nil {
		return nil, err
	}
	return r.ListWorkspaceTasks(workspace.ID)
}

// ListArchivedTasks mengembalikan arsip pada workspace personal pengguna.
func (r *Repository) ListArchivedTasks(ownerID string) ([]Task, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil || workspace == nil {
		return nil, err
	}
	return r.ListWorkspaceArchivedTasks(workspace.ID)
}

// ListTaskGroups mengembalikan grup pada workspace personal pengguna.
func (r *Repository) ListTaskGroups(ownerID string) ([]TaskGroup, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil || workspace == nil {
		return nil, err
	}
	return r.ListWorkspaceTaskGroups(workspace.ID)
}

// GetTaskGroup mencari grup personal pengguna.
func (r *Repository) GetTaskGroup(id, ownerID string) (*TaskGroup, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil || workspace == nil {
		return nil, err
	}
	return r.GetWorkspaceTaskGroup(id, workspace.ID)
}

// CountTasksInGroup menghitung task aktif pada grup personal pengguna.
func (r *Repository) CountTasksInGroup(ownerID, groupID string) (int64, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil || workspace == nil {
		return 0, err
	}
	return r.CountTasksInWorkspaceGroup(workspace.ID, groupID)
}

// CreateTaskGroup membuat grup pada workspace personal pengguna.
func (r *Repository) CreateTaskGroup(ownerID, name string, position int64, now string) (*TaskGroup, error) {
	workspace, err := r.ensurePersonalWorkspace(ownerID, now)
	if err != nil {
		return nil, err
	}
	return r.CreateWorkspaceTaskGroup(workspace.ID, ownerID, name, position, now)
}

// UpdateTaskGroup memperbarui grup pada workspace personal pengguna.
func (r *Repository) UpdateTaskGroup(id, ownerID string, req UpdateTaskGroupRequest, now string) (*TaskGroup, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil || workspace == nil {
		return nil, err
	}
	return r.UpdateWorkspaceTaskGroup(id, workspace.ID, req, now)
}

// DeleteTaskGroup menghapus grup pada workspace personal pengguna.
func (r *Repository) DeleteTaskGroup(id, ownerID string) error {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil {
		return err
	}
	if workspace == nil {
		return ErrTaskGroupNotFound
	}
	return r.DeleteWorkspaceTaskGroup(id, workspace.ID)
}

// GetTaskByID mencari tugas pada workspace personal pengguna.
func (r *Repository) GetTaskByID(id, ownerID string) (*Task, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil || workspace == nil {
		return nil, err
	}
	task, err := r.GetTaskInWorkspace(id, workspace.ID)
	if err != nil || task == nil {
		return task, err
	}
	if err := r.EnrichTask(task); err != nil {
		return nil, err
	}
	return task, nil
}

// GetArchiveSettings mengembalikan retensi arsip workspace personal pengguna.
func (r *Repository) GetArchiveSettings(ownerID string) (ArchiveSettings, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil {
		return ArchiveSettings{}, err
	}
	if workspace == nil {
		return ArchiveSettings{ArchiveAfterDays: DefaultArchiveAfterDays}, nil
	}
	return r.GetWorkspaceArchiveSettings(workspace.ID)
}

// SaveArchiveSettings menyimpan retensi arsip workspace personal pengguna.
func (r *Repository) SaveArchiveSettings(ownerID string, settings ArchiveSettings, now string) error {
	workspace, err := r.ensurePersonalWorkspace(ownerID, now)
	if err != nil {
		return err
	}
	return r.SaveWorkspaceArchiveSettings(workspace.ID, settings, now)
}

// ArchiveTask mengarsipkan task pada workspace personal pengguna.
func (r *Repository) ArchiveTask(id, ownerID, now string) (*Task, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil || workspace == nil {
		return nil, err
	}
	return r.ArchiveTaskInWorkspace(id, workspace.ID, now)
}

// RestoreTask memulihkan task pada workspace personal pengguna.
func (r *Repository) RestoreTask(id, ownerID, now string) (*Task, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil || workspace == nil {
		return nil, err
	}
	return r.RestoreTaskInWorkspace(id, workspace.ID, now)
}
