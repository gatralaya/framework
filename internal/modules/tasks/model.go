// Package tasks menyediakan CRUD tugas milik pengguna.
package tasks

// TaskStatus adalah status workflow tugas.
type TaskStatus string

const (
	TaskStatusTodo          TaskStatus = "todo"
	TaskStatusInProgress    TaskStatus = "in_progress"
	TaskStatusDone          TaskStatus = "done"
	DefaultArchiveAfterDays            = 7
)

// Valid melaporkan apakah status termasuk workflow yang didukung.
func (s TaskStatus) Valid() bool {
	switch s {
	case TaskStatusTodo, TaskStatusInProgress, TaskStatusDone:
		return true
	default:
		return false
	}
}

// Task merekat satu tugas.
type Task struct {
	ID          string     `json:"id"`
	OwnerID     string     `json:"-"`
	Title       string     `json:"title"`
	Details     string     `json:"details"`
	Status      TaskStatus `json:"status"`
	Position    int64      `json:"position"`
	CompletedAt *string    `json:"completed_at,omitempty"`
	ArchivedAt  *string    `json:"archived_at,omitempty"`
	CreatedAt   string     `json:"created_at"`
	UpdatedAt   string     `json:"updated_at"`
}

// ArchiveSettings menyimpan retensi arsip milik pengguna.
type ArchiveSettings struct {
	ArchiveAfterDays int `json:"archive_after_days"`
}

// CreateRequest adalah body pembuatan tugas.
type CreateRequest struct {
	Title   string      `json:"title"`
	Details string      `json:"details,omitempty"`
	Status  *TaskStatus `json:"status,omitempty"`
}

// UpdateRequest adalah body pembaruan tugas.
type UpdateRequest struct {
	Title    *string     `json:"title"`
	Details  *string     `json:"details"`
	Status   *TaskStatus `json:"status"`
	Position *int64      `json:"position"`
}

// TaskResponse adalah respons tugas.
type TaskResponse struct {
	Task Task `json:"task"`
}
