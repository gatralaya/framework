// Package tasks menyediakan CRUD tugas milik pengguna.
package tasks

// Task merekat satu tugas.
type Task struct {
	ID        string `json:"id"`
	OwnerID   string `json:"-"`
	Title     string `json:"title"`
	Details   string `json:"details"`
	Done      bool   `json:"done"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// CreateRequest adalah body pembuatan tugas.
type CreateRequest struct {
	Title string `json:"title"`
}

// UpdateRequest adalah body pembaruan tugas.
type UpdateRequest struct {
	Title   *string `json:"title"`
	Details *string `json:"details"`
	Done    *bool   `json:"done"`
}

// TaskResponse adalah respons tugas.
type TaskResponse struct {
	Task Task `json:"task"`
}
