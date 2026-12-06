// Package tasks — logika bisnis CRUD tugas.
package tasks

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log"
	"strings"
	"time"
)

// Service mengkoordinasikan repository tasks.
type Service struct {
	repo *Repository
}

// NewService membuat service tasks.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Now mengembalikan waktu UTC RFC3339 (dapat di-override untuk tes).
var Now = func() string { return time.Now().UTC().Format(time.RFC3339) }

// CreateTask membuat tugas baru untuk owner.
func (s *Service) CreateTask(ownerID, title string) (*Task, error) {
	if title == "" {
		return nil, ErrEmptyTitle
	}
	id := mustID()
	now := Now()
	if err := s.repo.CreateTask(id, ownerID, title, now); err != nil {
		return nil, err
	}
	return &Task{ID: id, OwnerID: ownerID, Title: title, Done: false, CreatedAt: now, UpdatedAt: now}, nil
}

// ListTasks mengembalikan tugas milik owner.
func (s *Service) ListTasks(ownerID string) ([]Task, error) {
	return s.repo.ListTasks(ownerID)
}

// UpdateTask memperbarui tugas jika milik owner.
func (s *Service) UpdateTask(id, ownerID string, req UpdateRequest) (*Task, error) {
	t, err := s.repo.GetTaskByID(id, ownerID)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, ErrTaskNotFound
	}
	if req.Title != nil && strings.TrimSpace(*req.Title) == "" {
		return nil, ErrEmptyTitle
	}

	title := t.Title
	if req.Title != nil {
		title = *req.Title
	}
	done := t.Done
	if req.Done != nil {
		done = *req.Done
	}
	details := t.Details
	if req.Details != nil {
		details = *req.Details
	}

	now := Now()
	if err := s.repo.UpdateTask(id, ownerID, req, now); err != nil {
		return nil, err
	}
	return &Task{ID: id, OwnerID: ownerID, Title: title, Details: details, Done: done, CreatedAt: t.CreatedAt, UpdatedAt: now}, nil
}

// DeleteTask menghapus tugas jika milik owner.
func (s *Service) DeleteTask(id, ownerID string) error {
	t, err := s.repo.GetTaskByID(id, ownerID)
	if err != nil {
		return err
	}
	if t == nil {
		return ErrTaskNotFound
	}
	return s.repo.DeleteTask(id, ownerID)
}

var (
	// ErrEmptyTitle dikembalikan saat judul kosong.
	ErrEmptyTitle = errors.New("judul wajib diisi")
	// ErrTaskNotFound dikembalikan saat tugas tidak ditemukan atau bukan milik peminta.
	ErrTaskNotFound = errors.New("tugas tidak ditemukan")
)

func mustID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		log.Printf("peringatan generate ID: %v", err)
	}
	return base64.URLEncoding.EncodeToString(b)
}
