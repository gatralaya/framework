// Package tasks menyediakan tugas dan grup status.
package tasks

import (
	"bytes"
	"encoding/json"
)

// TaskStatus adalah status workflow tugas (ID grup).
type TaskStatus string

const (
	TaskStatusTodo          TaskStatus = "todo"
	TaskStatusInProgress    TaskStatus = "in_progress"
	TaskStatusDone          TaskStatus = "done"
	DefaultArchiveAfterDays            = 7
)

// Valid melaporkan apakah status termasuk workflow yang didukung.
func (s TaskStatus) Valid() bool {
	return s != "" && len(s) <= 128
}

// UserRef adalah identitas minimum pengguna pada response.
type UserRef struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

// TaskComment merekam komentar root atau balasan pada satu task.
type TaskComment struct {
	ID               string   `json:"id"`
	WorkspaceID      string   `json:"workspace_id"`
	TaskID           string   `json:"task_id"`
	AuthorID         string   `json:"-"`
	ParentCommentID  *string  `json:"parent_comment_id"`
	ReplyToCommentID *string  `json:"reply_to_comment_id"`
	Body             string   `json:"body"`
	CommentedAt      string   `json:"commented_at"`
	EditedAt         *string  `json:"edited_at"`
	Author           *UserRef `json:"author,omitempty"`
}

// TaskCommentThread berisi komentar root beserta seluruh balasannya.
type TaskCommentThread struct {
	TaskComment
	ReplyCount     int           `json:"reply_count"`
	Replies        []TaskComment `json:"replies"`
	HasMoreReplies bool          `json:"has_more_replies"`
}

// TaskCommentThreadsResponse membungkus halaman thread komentar.
type TaskCommentThreadsResponse struct {
	Comments   []TaskCommentThread `json:"comments"`
	NextCursor *string             `json:"next_cursor"`
}

// CreateTaskCommentRequest adalah body pembuatan komentar atau balasan.
type CreateTaskCommentRequest struct {
	WorkspaceID      string  `json:"workspace_id"`
	Body             string  `json:"body"`
	ParentCommentID  *string `json:"parent_comment_id"`
	ReplyToCommentID *string `json:"reply_to_comment_id"`
}

// UpdateTaskCommentRequest adalah body perubahan isi komentar.
type UpdateTaskCommentRequest struct {
	WorkspaceID string `json:"workspace_id"`
	Body        string `json:"body"`
}

// NullableString membedakan field JSON yang tidak dikirim dari nilai null.
type NullableString struct {
	Set   bool
	Value *string
}

// NullableStringSlice membedakan field array yang tidak dikirim dari null atau array.
type NullableStringSlice struct {
	Set   bool
	Value []string
}

// UnmarshalJSON mencatat keberadaan field array dan nilainya.
func (n *NullableStringSlice) UnmarshalJSON(data []byte) error {
	n.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		n.Value = nil
		return nil
	}
	var value []string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	n.Value = value
	return nil
}

// UnmarshalJSON mencatat keberadaan field dan nilainya.
func (n *NullableString) UnmarshalJSON(data []byte) error {
	n.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		n.Value = nil
		return nil
	}
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	n.Value = &value
	return nil
}

// TaskParent adalah ringkasan induk yang dipakai hanya sebagai metadata tampilan.
type TaskParent struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// Task merekam satu tugas dalam workspace.
type Task struct {
	ID           string     `json:"id"`
	OwnerID      string     `json:"-"`
	WorkspaceID  string     `json:"workspace_id"`
	SprintID     *string    `json:"sprint_id,omitempty"`
	CreatedByID  string     `json:"-"`
	Title        string     `json:"title"`
	Details      string     `json:"details"`
	Status       TaskStatus `json:"status"`
	Position     int64      `json:"position"`
	AssigneeID   *string    `json:"-"`
	AssignedByID *string    `json:"-"`
	AssignedAt   *string    `json:"assigned_at"`
	StartedAt    *string    `json:"started_at"`
	DueDate      *string    `json:"due_date"`
	CompletedAt  *string    `json:"completed_at,omitempty"`
	ArchivedAt   *string    `json:"archived_at,omitempty"`
	CreatedAt    string     `json:"created_at"`
	UpdatedAt    string     `json:"updated_at"`

	// ParentTaskID kosong untuk task biasa; relasi ditetapkan saat pembuatan.
	ParentTaskID string `json:"parent_task_id"`
	// DependencyTaskIDs berisi ID task pendahulu eksplisit dalam workspace yang sama.
	DependencyTaskIDs []string `json:"dependency_task_ids,omitempty"`
	// Parent hanya metadata tampilan dan tidak disimpan ke collection.
	Parent *TaskParent `json:"parent,omitempty"`

	CreatedBy  *UserRef `json:"created_by,omitempty"`
	Assignee   *UserRef `json:"assignee"`
	AssignedBy *UserRef `json:"assigned_by"`
}

// ArchiveSettings menyimpan retensi arsip milik workspace.
type ArchiveSettings struct {
	ArchiveAfterDays int `json:"archive_after_days"`
}

// TaskGroup adalah grup workflow milik satu workspace.
type TaskGroup struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	OwnerID     string `json:"-"`
	Name        string `json:"name"`
	Position    int64  `json:"position"`
	IsDone      bool   `json:"is_done"`
	IsDefault   bool   `json:"is_default"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// CreateTaskGroupRequest adalah body pembuatan grup tugas.
type CreateTaskGroupRequest struct {
	Name        string `json:"name"`
	WorkspaceID string `json:"workspace_id"`
}

// UpdateTaskGroupRequest adalah body pembaruan grup tugas.
type UpdateTaskGroupRequest struct {
	Name     *string `json:"name"`
	Position *int64  `json:"position"`
}

// CreateRequest adalah body pembuatan tugas.
type CreateRequest struct {
	Title        string      `json:"title"`
	Details      string      `json:"details,omitempty"`
	Status       *TaskStatus `json:"status,omitempty"`
	WorkspaceID  string      `json:"workspace_id"`
	AssigneeID   *string     `json:"assignee_id"`
	StartedAt    *string     `json:"started_at"`
	DueDate      *string     `json:"due_date"`
	ParentTaskID *string     `json:"parent_task_id,omitempty"`
}

// UpdateRequest adalah body pembaruan tugas.
type UpdateRequest struct {
	Title             *string             `json:"title"`
	Details           *string             `json:"details"`
	Status            *TaskStatus         `json:"status"`
	Position          *int64              `json:"position"`
	WorkspaceID       *string             `json:"workspace_id"`
	AssigneeID        NullableString      `json:"assignee_id"`
	StartedAt         NullableString      `json:"started_at"`
	DueDate           NullableString      `json:"due_date"`
	DependencyTaskIDs NullableStringSlice `json:"dependency_task_ids"`
}

// TaskResponse adalah respons tugas.
type TaskResponse struct {
	Task Task `json:"task"`
}
