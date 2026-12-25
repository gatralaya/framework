// Package sprints — logika bisnis Sprint dan asosiasi task.
package sprints

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/modules/tasks"
	"github.com/gatralaya/framework/internal/modules/workspaces"
)

var (
	ErrSprintNotFound     = errors.New("sprint not found")
	ErrSprintNameEmpty    = errors.New("sprint name is empty")
	ErrSprintNameTooLong  = errors.New("sprint name is too long")
	ErrSprintInvalidDate  = errors.New("sprint date is invalid")
	ErrSprintDateRange    = errors.New("sprint end date precedes start date")
	ErrSprintTaskArchived = errors.New("archived task cannot be assigned")
	ErrSprintTaskMismatch = errors.New("task and sprint must belong to the same workspace")
)

// Service mengoordinasikan sprint, workspace, dan task.
type Service struct {
	repo       *Repository
	workspaces *workspaces.Service
	tasks      *tasks.Service
	release    func()
}

// Release mengembalikan pinjaman tenant setelah request selesai.
func (s *Service) Release() {
	if s != nil && s.release != nil {
		s.release()
		s.release = nil
	}
}

// NewService membuat service Sprint.
func NewService(repo *Repository) *Service {
	workspaceRepo := workspaces.NewRepository(repo.db).WithStore(repo.store).WithUserDB(repo.db)
	taskRepo := tasks.NewRepository(repo.db).WithStore(repo.store).WithUserDB(repo.db)
	return &Service{
		repo:       repo,
		workspaces: workspaces.NewService(workspaceRepo),
		tasks:      tasks.NewService(taskRepo),
	}
}

// Now mengembalikan waktu UTC RFC3339.
var Now = func() string { return time.Now().UTC().Format(time.RFC3339) }

// SeedStarterSprint creates or returns the signup sprint in the user's personal workspace.
func SeedStarterSprint(db *sql.DB, store *collectionstore.Store, ownerID, now string) (*Sprint, error) {
	sprints, err := SeedStarterSprints(db, store, ownerID, now)
	if err != nil {
		return nil, err
	}
	if len(sprints) == 0 {
		return nil, fmt.Errorf("starter sprints kosong")
	}
	return sprints[0], nil
}

// SeedStarterSprints membuat lima sprint awal pada workspace personal secara idempoten.
func SeedStarterSprints(db *sql.DB, store *collectionstore.Store, ownerID, now string) ([]*Sprint, error) {
	ctx := context.Background()
	if store == nil {
		store = collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
	}
	workspace, err := workspaces.NewRepository(db).WithStore(store).EnsurePersonalWorkspace(ownerID, now)
	if err != nil {
		return nil, err
	}
	repo := NewRepository(db).WithStore(store)
	if err := repo.EnsureCollections(ctx); err != nil {
		return nil, err
	}
	return repo.EnsureStarterSprints(ctx, workspace.ID, now)
}

func (s *Service) requireMembership(userID, workspaceID string) (*workspaces.Workspace, error) {
	return s.workspaces.GetWorkspace(userID, workspaceID)
}

// List mengembalikan sprint dalam workspace yang dapat diakses.
func (s *Service) List(userID, workspaceID string) ([]Sprint, error) {
	if _, err := s.requireMembership(userID, workspaceID); err != nil {
		return nil, err
	}
	ctx := context.Background()
	if err := s.repo.EnsureCollections(ctx); err != nil {
		return nil, err
	}
	return s.repo.List(ctx, workspaceID)
}

// Overview mengembalikan sprint, task aktif, dan workspace.
func (s *Service) Overview(userID, workspaceID string) (*OverviewResponse, error) {
	workspace, err := s.requireMembership(userID, workspaceID)
	if err != nil {
		return nil, err
	}
	if err := s.repo.EnsureCollections(context.Background()); err != nil {
		return nil, err
	}
	if err := s.tasks.RepoEnsureCollections(); err != nil {
		return nil, err
	}
	sprints, err := s.repo.List(context.Background(), workspaceID)
	if err != nil {
		return nil, err
	}
	taskItems, _, err := s.tasks.ListTasksInWorkspace(userID, workspaceID)
	if err != nil {
		return nil, err
	}
	if sprints == nil {
		sprints = []Sprint{}
	}
	if taskItems == nil {
		taskItems = []tasks.Task{}
	}
	uniqueSprints := make([]Sprint, 0, len(sprints))
	sprintIDs := make(map[string]bool, len(sprints))
	for i := range sprints {
		if sprintIDs[sprints[i].ID] {
			continue
		}
		sprintIDs[sprints[i].ID] = true
		uniqueSprints = append(uniqueSprints, sprints[i])
	}
	uniqueTasks := make([]tasks.Task, 0, len(taskItems))
	taskIDs := make(map[string]bool, len(taskItems))
	for i := range taskItems {
		if taskIDs[taskItems[i].ID] {
			continue
		}
		taskIDs[taskItems[i].ID] = true
		uniqueTasks = append(uniqueTasks, taskItems[i])
	}
	return &OverviewResponse{Sprints: uniqueSprints, Tasks: uniqueTasks, Workspace: workspace}, nil
}

// Create membuat sprint baru pada workspace.
func (s *Service) Create(userID string, req CreateSprintRequest) (*Sprint, error) {
	workspace, err := s.requireMembership(userID, req.WorkspaceID)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, ErrSprintNameEmpty
	}
	if utf8.RuneCountInString(name) > 80 {
		return nil, ErrSprintNameTooLong
	}
	start, end, err := normalizeSprintDates(req.StartDate, req.EndDate)
	if err != nil {
		return nil, err
	}
	now := Now()
	sprint := &Sprint{
		ID:          mustSprintID(),
		WorkspaceID: workspace.ID,
		Name:        name,
		StartDate:   start,
		EndDate:     end,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.EnsureCollections(context.Background()); err != nil {
		return nil, err
	}
	if err := s.repo.Insert(context.Background(), sprint); err != nil {
		return nil, err
	}
	return sprint, nil
}

// Update mengubah nama dan tanggal sprint.
func (s *Service) Update(userID, workspaceID, sprintID string, req UpdateSprintRequest) (*Sprint, error) {
	if _, err := s.requireMembership(userID, workspaceID); err != nil {
		return nil, err
	}
	ctx := context.Background()
	if err := s.repo.EnsureCollections(ctx); err != nil {
		return nil, err
	}
	sprint, err := s.repo.Get(ctx, workspaceID, sprintID)
	if err != nil {
		return nil, err
	}
	if sprint == nil {
		return nil, ErrSprintNotFound
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, ErrSprintNameEmpty
		}
		if utf8.RuneCountInString(name) > 80 {
			return nil, ErrSprintNameTooLong
		}
		sprint.Name = name
	}
	start, end := sprint.StartDate, sprint.EndDate
	if req.StartDate.Set {
		start = req.StartDate.Value
	}
	if req.EndDate.Set {
		end = req.EndDate.Value
	}
	start, end, err = normalizeSprintDates(start, end)
	if err != nil {
		return nil, err
	}
	sprint.StartDate = start
	sprint.EndDate = end
	sprint.UpdatedAt = Now()
	if err := s.repo.Update(ctx, sprint); err != nil {
		return nil, err
	}
	return sprint, nil
}

// Delete menghapus sprint dan mengembalikan task ke backlog.
func (s *Service) Delete(userID, workspaceID, sprintID string) error {
	if _, err := s.requireMembership(userID, workspaceID); err != nil {
		return err
	}
	ctx := context.Background()
	if err := s.repo.EnsureCollections(ctx); err != nil {
		return err
	}
	taskRepo := tasks.NewRepository(s.repo.db).WithStore(s.repo.store).WithUserDB(s.repo.db)
	if err := taskRepo.EnsureCollections(); err != nil {
		return err
	}
	sprint, err := s.repo.Get(ctx, workspaceID, sprintID)
	if err != nil {
		return err
	}
	if sprint == nil {
		return ErrSprintNotFound
	}
	return s.repo.Delete(ctx, workspaceID, sprintID)
}

// AssignTask menetapkan atau mengosongkan sprint satu task aktif.
func (s *Service) AssignTask(userID, workspaceID, taskID string, sprintID *string) (*tasks.Task, error) {
	if _, err := s.requireMembership(userID, workspaceID); err != nil {
		return nil, err
	}
	ctx := context.Background()
	if sprintID != nil {
		sprint, err := s.repo.Get(ctx, workspaceID, *sprintID)
		if err != nil {
			return nil, err
		}
		if sprint == nil {
			return nil, ErrSprintNotFound
		}
	}
	taskRepo := tasks.NewRepository(s.repo.db).WithStore(s.repo.store).WithUserDB(s.repo.db)
	if err := taskRepo.EnsureCollections(); err != nil {
		return nil, err
	}
	task, err := taskRepo.GetTaskInWorkspace(taskID, workspaceID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, tasks.ErrTaskNotFound
	}
	if task.ArchivedAt != nil {
		return nil, ErrSprintTaskArchived
	}
	if task.WorkspaceID != workspaceID {
		return nil, ErrSprintTaskMismatch
	}
	return taskRepo.SetSprintInWorkspace(taskID, workspaceID, sprintID, Now())
}

func normalizeSprintDates(start, end *string) (*string, *string, error) {
	var normalizedStart, normalizedEnd *string
	if start != nil {
		value := strings.TrimSpace(*start)
		if value == "" {
			normalizedStart = nil
		} else {
			if _, err := time.Parse("2006-01-02", value); err != nil {
				return nil, nil, ErrSprintInvalidDate
			}
			normalizedStart = &value
		}
	}
	if end != nil {
		value := strings.TrimSpace(*end)
		if value == "" {
			normalizedEnd = nil
		} else {
			if _, err := time.Parse("2006-01-02", value); err != nil {
				return nil, nil, ErrSprintInvalidDate
			}
			normalizedEnd = &value
		}
	}
	if normalizedStart != nil && normalizedEnd != nil && *normalizedEnd < *normalizedStart {
		return nil, nil, ErrSprintDateRange
	}
	return normalizedStart, normalizedEnd, nil
}
