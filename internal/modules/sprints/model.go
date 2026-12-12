// Package sprints — model sprint dan asosiasi task.
package sprints

import (
	"bytes"
	"encoding/json"
	"github.com/gatralaya/framework/internal/modules/tasks"
	"github.com/gatralaya/framework/internal/modules/workspaces"
)

// Sprint adalah kumpulan task dalam satu workspace.
type Sprint struct {
	ID          string  `json:"id"`
	WorkspaceID string  `json:"workspace_id"`
	Name        string  `json:"name"`
	SeedKey     string  `json:"-"`
	StartDate   *string `json:"start_date,omitempty"`
	EndDate     *string `json:"end_date,omitempty"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

// CreateSprintRequest adalah body pembuatan sprint.
type CreateSprintRequest struct {
	WorkspaceID string  `json:"workspace_id"`
	Name        string  `json:"name"`
	StartDate   *string `json:"start_date"`
	EndDate     *string `json:"end_date"`
}

// UpdateSprintRequest adalah body pembaruan sprint.
type UpdateSprintRequest struct {
	Name      *string              `json:"name"`
	StartDate SprintNullableString `json:"start_date"`
	EndDate   SprintNullableString `json:"end_date"`
}

// SprintNullableString membedakan field tidak dikirim dari nilai null.
type SprintNullableString struct {
	Set   bool
	Value *string
}

// UnmarshalJSON mencatat keberadaan field dan nilainya.
func (n *SprintNullableString) UnmarshalJSON(data []byte) error {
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

// AssignTaskRequest mengubah sprint dari satu task.
type AssignTaskRequest struct {
	WorkspaceID string  `json:"workspace_id"`
	SprintID    *string `json:"sprint_id"`
}

// OverviewResponse membungkus sprint dan task aktif.
type OverviewResponse struct {
	Sprints   []Sprint              `json:"sprints"`
	Tasks     []tasks.Task          `json:"tasks"`
	Workspace *workspaces.Workspace `json:"workspace"`
}
