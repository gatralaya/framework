// Package tasks — logika bisnis CRUD tugas.
package tasks

import (
	"context"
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
	return s.CreateTaskInStatus(ownerID, title, TaskStatusTodo)
}

// CreateTaskInStatus membuat tugas baru pada status yang dipilih.
func (s *Service) CreateTaskInStatus(ownerID, title string, status TaskStatus) (*Task, error) {
	return s.CreateTaskWithDetailsInStatus(ownerID, title, "", status)
}

// CreateTaskWithDetailsInStatus membuat tugas dengan detail Markdown pada status yang dipilih.
func (s *Service) CreateTaskWithDetailsInStatus(ownerID, title, details string, status TaskStatus) (*Task, error) {
	if title == "" {
		return nil, ErrEmptyTitle
	}
	if !status.Valid() {
		return nil, ErrInvalidStatus
	}
	id := mustID()
	now := Now()
	task, err := s.repo.CreateTask(id, ownerID, title, details, status, now)
	if err != nil {
		return nil, err
	}
	return task, nil
}

// ListTasks mengembalikan tugas milik owner.
func (s *Service) ListTasks(ownerID string) ([]Task, error) {
	return s.repo.ListTasks(ownerID)
}

// ListArchivedTasks mengembalikan arsip terbaru milik owner.
func (s *Service) ListArchivedTasks(ownerID string) ([]Task, error) {
	return s.repo.ListArchivedTasks(ownerID)
}

// GetArchiveSettings mengembalikan retensi arsip milik owner.
func (s *Service) GetArchiveSettings(ownerID string) (ArchiveSettings, error) {
	return s.repo.GetArchiveSettings(ownerID)
}

// UpdateArchiveSettings mengubah retensi arsip milik owner.
func (s *Service) UpdateArchiveSettings(ownerID string, settings ArchiveSettings) (ArchiveSettings, error) {
	if settings.ArchiveAfterDays < 1 {
		return ArchiveSettings{}, ErrInvalidArchiveAfterDays
	}
	if err := s.repo.SaveArchiveSettings(ownerID, settings, Now()); err != nil {
		return ArchiveSettings{}, err
	}
	return settings, nil
}

// ArchiveTask mengarsipkan task Done milik owner.
func (s *Service) ArchiveTask(id, ownerID string) (*Task, error) {
	task, err := s.repo.ArchiveTask(id, ownerID, Now())
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ErrTaskNotFound
	}
	return task, nil
}

// RestoreTask mengembalikan task ke kelompok Done aktif.
func (s *Service) RestoreTask(id, ownerID string) (*Task, error) {
	task, err := s.repo.RestoreTask(id, ownerID, Now())
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ErrTaskNotFound
	}
	return task, nil
}

// ArchiveExpiredTasks mengarsipkan task Done sesuai retensi per owner.
func (s *Service) ArchiveExpiredTasks(ctx context.Context, now time.Time) (int64, error) {
	return s.repo.ArchiveExpiredTasks(ctx, now)
}

// UpdateTask memperbarui tugas jika milik owner.
func (s *Service) UpdateTask(id, ownerID string, req UpdateRequest) (*Task, error) {
	if req.Title != nil && strings.TrimSpace(*req.Title) == "" {
		return nil, ErrEmptyTitle
	}
	if req.Status != nil && !req.Status.Valid() {
		return nil, ErrInvalidStatus
	}
	if req.Position != nil && *req.Position < 0 {
		return nil, ErrInvalidPosition
	}
	task, err := s.repo.UpdateTask(id, ownerID, req, Now())
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ErrTaskNotFound
	}
	return task, nil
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
	// ErrInvalidStatus dikembalikan saat status tugas tidak didukung.
	ErrInvalidStatus = errors.New("status tugas tidak valid")
	// ErrInvalidPosition dikembalikan saat posisi tugas negatif.
	ErrInvalidPosition = errors.New("posisi tugas tidak valid")
	// ErrTaskNotDone dikembalikan saat arsip manual diminta untuk task yang belum selesai.
	ErrTaskNotDone = errors.New("task belum selesai")
	// ErrInvalidArchiveAfterDays dikembalikan saat retensi arsip bukan bilangan positif.
	ErrInvalidArchiveAfterDays = errors.New("retensi arsip harus minimal satu hari")
)

func mustID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		log.Printf("peringatan generate ID: %v", err)
	}
	return base64.URLEncoding.EncodeToString(b)
}
