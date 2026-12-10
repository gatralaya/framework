// Package tasks — logika bisnis tugas dan assignment.
package tasks

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	appid "github.com/gatralaya/framework/internal/framework/id"
	"github.com/gatralaya/framework/internal/modules/workspaces"
)

// Service mengkoordinasikan repository tasks dan layanan workspace.
type Service struct {
	repo       *Repository
	workspaces *workspaces.Service
	release    func()
}

// Release mengembalikan pinjaman handle tenant setelah request selesai.
func (s *Service) Release() {
	if s != nil && s.release != nil {
		release := s.release
		s.release = nil
		release()
	}
}

// NewService membuat service tasks.
func NewService(repo *Repository) *Service {
	return &Service{
		repo:       repo,
		workspaces: workspaces.NewService(workspaces.NewRepository(repo.db).WithUserDB(repo.userDB)),
	}
}

// Now mengembalikan waktu UTC RFC3339 (dapat di-override untuk tes).
var Now = func() string { return time.Now().UTC().Format(time.RFC3339) }

// PersonalWorkspace memastikan dan mengembalikan workspace personal pengguna.
func (s *Service) PersonalWorkspace(userID string) (*workspaces.Workspace, error) {
	return s.workspaces.PersonalWorkspace(userID)
}

// GetWorkspace mengembalikan detail workspace yang dapat diakses pengguna.
func (s *Service) GetWorkspace(userID, workspaceID string) (*workspaces.Workspace, error) {
	return s.workspaces.GetWorkspace(userID, workspaceID)
}

// ListWorkspaces mengembalikan workspace yang diikuti pengguna.
func (s *Service) ListWorkspaces(userID string) ([]workspaces.Workspace, error) {
	return s.workspaces.ListWorkspaces(userID)
}

// ListWorkspaceMembers mengembalikan anggota workspace untuk anggota aktif.
func (s *Service) ListWorkspaceMembers(userID, workspaceID string) ([]workspaces.WorkspaceMember, error) {
	return s.workspaces.ListWorkspaceMembers(userID, workspaceID)
}

func (s *Service) requireOwner(workspaceID, userID string) (*workspaces.Workspace, error) {
	workspace, err := s.workspaces.GetWorkspace(userID, workspaceID)
	if err != nil {
		return nil, err
	}
	if workspace.Role != workspaces.RoleOwner {
		return nil, ErrForbidden
	}
	return workspace, nil
}

func (s *Service) requireMembership(workspaceID, userID string) (*workspaces.Workspace, error) {
	return s.workspaces.GetWorkspace(userID, workspaceID)
}

// CreateTask membuat tugas baru pada workspace personal pengguna.
func (s *Service) CreateTask(ownerID, title string) (*Task, error) {
	return s.CreateTaskInStatus(ownerID, title, TaskStatusTodo)
}

// CreateTaskInStatus membuat tugas baru pada status yang dipilih.
func (s *Service) CreateTaskInStatus(ownerID, title string, status TaskStatus) (*Task, error) {
	return s.CreateTaskWithDetailsInStatus(ownerID, title, "", status)
}

// CreateTaskWithDetailsInStatus membuat tugas dengan detail pada workspace personal.
func (s *Service) CreateTaskWithDetailsInStatus(ownerID, title, details string, status TaskStatus) (*Task, error) {
	workspace, err := s.PersonalWorkspace(ownerID)
	if err != nil {
		return nil, err
	}
	return s.CreateTaskInWorkspace(ownerID, workspace.ID, title, details, status, nil)
}

// CreateTaskInWorkspace membuat tugas pada workspace yang dapat diakses pemanggil.
func (s *Service) CreateTaskInWorkspace(
	actorID, workspaceID, title, details string, status TaskStatus, assigneeID *string,
) (*Task, error) {
	return s.CreateTaskInWorkspaceWithSchedule(actorID, workspaceID, title, details, status, assigneeID, nil, nil, nil)
}

// CreateTaskInWorkspaceWithParent membuat tugas atau subtask pada workspace yang dapat diakses pemanggil.
func (s *Service) CreateTaskInWorkspaceWithParent(
	actorID, workspaceID, title, details string, status TaskStatus, assigneeID, parentTaskID *string,
) (*Task, error) {
	return s.CreateTaskInWorkspaceWithSchedule(
		actorID, workspaceID, title, details, status, assigneeID, nil, nil, parentTaskID,
	)
}

// CreateTaskInWorkspaceWithSchedule membuat tugas dengan waktu mulai, tenggat, dan parent opsional.
func (s *Service) CreateTaskInWorkspaceWithSchedule(
	actorID, workspaceID, title, details string, status TaskStatus, assigneeID *string,
	startedAt, dueDate *string, parentTaskID *string,
) (*Task, error) {
	workspace, err := s.requireMembership(workspaceID, actorID)
	if err != nil {
		return nil, err
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, ErrEmptyTitle
	}
	parentID := ""
	if parentTaskID != nil {
		parentID = strings.TrimSpace(*parentTaskID)
	}
	if parentID != "" {
		if err := s.validateParentTask(workspace.ID, parentID); err != nil {
			return nil, err
		}
		// Subtask selalu dimulai di todo; assignee tetap mengikuti request
		// yang sudah divalidasi terhadap keanggotaan workspace.
		status = TaskStatusTodo
	}
	if !status.Valid() {
		return nil, ErrInvalidStatus
	}
	now := Now()
	if startedAt != nil {
		normalized, err := normalizeTaskDateTime(*startedAt)
		if err != nil {
			return nil, err
		}
		startedAt = &normalized
	}
	if dueDate != nil {
		normalized, err := normalizeTaskDateTime(*dueDate)
		if err != nil {
			return nil, err
		}
		dueDate = &normalized
	}
	if err := s.repo.EnsureWorkspaceTaskGroups(workspace.ID, workspace.CreatedByID, Now()); err != nil {
		return nil, err
	}
	group, err := s.repo.GetWorkspaceTaskGroup(string(status), workspace.ID)
	if err != nil {
		return nil, err
	}
	if group == nil {
		return nil, ErrInvalidStatus
	}
	if err := s.validateAssignee(workspace.ID, assigneeID); err != nil {
		return nil, err
	}
	task, err := s.repo.CreateTask(
		mustID(), workspace.ID, actorID, title, details, status, assigneeID,
		startedAt, dueDate, parentID, now,
	)
	if err != nil {
		return nil, err
	}
	if err := s.repo.EnrichTask(task); err != nil {
		return nil, err
	}
	return task, nil
}

// ListTasks mengembalikan tugas pada workspace personal pengguna.
func (s *Service) ListTasks(ownerID string) ([]Task, error) {
	workspace, err := s.PersonalWorkspace(ownerID)
	if err != nil {
		return nil, err
	}
	items, _, err := s.ListTasksInWorkspace(ownerID, workspace.ID)
	return items, err
}

// ListTasksInWorkspace mengembalikan tugas aktif pada workspace.
// Workspace dikembalikan juga agar pemanggil tidak perlu memuatnya lagi.
func (s *Service) ListTasksInWorkspace(userID, workspaceID string) ([]Task, *workspaces.Workspace, error) {
	workspace, err := s.requireMembership(workspaceID, userID)
	if err != nil {
		return nil, nil, err
	}
	if err := s.repo.EnsureWorkspaceTaskGroups(workspace.ID, workspace.CreatedByID, Now()); err != nil {
		return nil, nil, err
	}
	items, err := s.repo.ListWorkspaceTasks(workspace.ID)
	if err != nil {
		return nil, nil, err
	}
	return items, workspace, nil
}

// ListTaskGroups mengembalikan grup pada workspace personal pengguna.
func (s *Service) ListTaskGroups(ownerID string) ([]TaskGroup, error) {
	workspace, err := s.PersonalWorkspace(ownerID)
	if err != nil {
		return nil, err
	}
	return s.ListTaskGroupsInWorkspace(ownerID, workspace.ID)
}

// ListTaskGroupsInWorkspace mengembalikan grup workspace.
func (s *Service) ListTaskGroupsInWorkspace(userID, workspaceID string) ([]TaskGroup, error) {
	workspace, err := s.requireMembership(workspaceID, userID)
	if err != nil {
		return nil, err
	}
	if err := s.repo.EnsureWorkspaceTaskGroups(workspace.ID, workspace.CreatedByID, Now()); err != nil {
		return nil, err
	}
	return s.repo.ListWorkspaceTaskGroups(workspace.ID)
}

// CreateTaskGroup membuat grup tugas pada workspace personal pengguna.
func (s *Service) CreateTaskGroup(ownerID, name string) (*TaskGroup, error) {
	workspace, err := s.PersonalWorkspace(ownerID)
	if err != nil {
		return nil, err
	}
	return s.CreateTaskGroupInWorkspace(ownerID, workspace.ID, name)
}

// CreateTaskGroupInWorkspace membuat grup tugas baru (khusus owner).
func (s *Service) CreateTaskGroupInWorkspace(actorID, workspaceID, name string) (*TaskGroup, error) {
	workspace, err := s.requireOwner(workspaceID, actorID)
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrEmptyTaskGroupName
	}
	if len([]rune(name)) > 40 {
		return nil, ErrTaskGroupNameTooLong
	}
	if err := s.repo.EnsureWorkspaceTaskGroups(workspace.ID, workspace.CreatedByID, Now()); err != nil {
		return nil, err
	}
	groups, err := s.repo.ListWorkspaceTaskGroups(workspace.ID)
	if err != nil {
		return nil, err
	}
	if len(groups) >= 12 {
		return nil, ErrTaskGroupLimit
	}
	for _, group := range groups {
		if strings.EqualFold(group.Name, name) {
			return nil, ErrDuplicateTaskGroupName
		}
	}
	return s.repo.CreateWorkspaceTaskGroup(workspace.ID, workspace.CreatedByID, name, int64(len(groups)), Now())
}

// UpdateTaskGroup mengubah nama atau urutan grup personal pengguna.
func (s *Service) UpdateTaskGroup(id, ownerID string, req UpdateTaskGroupRequest) (*TaskGroup, error) {
	workspace, err := s.PersonalWorkspace(ownerID)
	if err != nil {
		return nil, err
	}
	return s.UpdateTaskGroupInWorkspace(ownerID, workspace.ID, id, req)
}

// UpdateTaskGroupInWorkspace mengubah nama atau urutan grup (khusus owner).
func (s *Service) UpdateTaskGroupInWorkspace(
	actorID, workspaceID, id string, req UpdateTaskGroupRequest,
) (*TaskGroup, error) {
	workspace, err := s.requireOwner(workspaceID, actorID)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, ErrEmptyTaskGroupName
		}
		if len([]rune(name)) > 40 {
			return nil, ErrTaskGroupNameTooLong
		}
		groups, err := s.repo.ListWorkspaceTaskGroups(workspace.ID)
		if err != nil {
			return nil, err
		}
		for _, group := range groups {
			if group.ID != id && strings.EqualFold(group.Name, name) {
				return nil, ErrDuplicateTaskGroupName
			}
		}
		req.Name = &name
	}
	if req.Position != nil && *req.Position < 0 {
		return nil, ErrInvalidTaskGroupPosition
	}
	group, err := s.repo.UpdateWorkspaceTaskGroup(id, workspace.ID, req, Now())
	if err != nil {
		return nil, err
	}
	if group == nil {
		return nil, ErrTaskGroupNotFound
	}
	return group, nil
}

// DeleteTaskGroup menghapus grup kosong pada workspace personal pengguna.
func (s *Service) DeleteTaskGroup(id, ownerID string) error {
	workspace, err := s.PersonalWorkspace(ownerID)
	if err != nil {
		return err
	}
	return s.DeleteTaskGroupInWorkspace(ownerID, workspace.ID, id)
}

// DeleteTaskGroupInWorkspace menghapus grup kosong (khusus owner).
func (s *Service) DeleteTaskGroupInWorkspace(actorID, workspaceID, id string) error {
	workspace, err := s.requireOwner(workspaceID, actorID)
	if err != nil {
		return err
	}
	group, err := s.repo.GetWorkspaceTaskGroup(id, workspace.ID)
	if err != nil {
		return err
	}
	if group == nil {
		return ErrTaskGroupNotFound
	}
	if group.IsDefault {
		return ErrTaskGroupDefault
	}
	taskCount, err := s.repo.CountTasksInWorkspaceGroup(workspace.ID, id)
	if err != nil {
		return err
	}
	if taskCount > 0 {
		return ErrTaskGroupNotEmpty
	}
	return s.repo.DeleteWorkspaceTaskGroup(id, workspace.ID)
}

// ListArchivedTasks mengembalikan arsip workspace personal pengguna.
func (s *Service) ListArchivedTasks(ownerID string) ([]Task, error) {
	workspace, err := s.PersonalWorkspace(ownerID)
	if err != nil {
		return nil, err
	}
	items, _, err := s.ListArchivedTasksInWorkspace(ownerID, workspace.ID)
	return items, err
}

// ListArchivedTasksInWorkspace mengembalikan arsip pada workspace.
// Workspace dikembalikan juga agar pemanggil tidak perlu memuatnya lagi.
func (s *Service) ListArchivedTasksInWorkspace(userID, workspaceID string) ([]Task, *workspaces.Workspace, error) {
	workspace, err := s.requireMembership(workspaceID, userID)
	if err != nil {
		return nil, nil, err
	}
	items, err := s.repo.ListWorkspaceArchivedTasks(workspace.ID)
	if err != nil {
		return nil, nil, err
	}
	return items, workspace, nil
}

// GetArchiveSettings mengembalikan retensi arsip workspace personal pengguna.
func (s *Service) GetArchiveSettings(ownerID string) (ArchiveSettings, error) {
	workspace, err := s.PersonalWorkspace(ownerID)
	if err != nil {
		return ArchiveSettings{}, err
	}
	return s.GetArchiveSettingsInWorkspace(ownerID, workspace.ID)
}

// GetArchiveSettingsInWorkspace mengembalikan retensi arsip workspace.
func (s *Service) GetArchiveSettingsInWorkspace(userID, workspaceID string) (ArchiveSettings, error) {
	workspace, err := s.requireMembership(workspaceID, userID)
	if err != nil {
		return ArchiveSettings{}, err
	}
	return s.repo.GetWorkspaceArchiveSettings(workspace.ID)
}

// UpdateArchiveSettings mengubah retensi arsip workspace personal pengguna.
func (s *Service) UpdateArchiveSettings(ownerID string, settings ArchiveSettings) (ArchiveSettings, error) {
	workspace, err := s.PersonalWorkspace(ownerID)
	if err != nil {
		return ArchiveSettings{}, err
	}
	return s.UpdateArchiveSettingsInWorkspace(ownerID, workspace.ID, settings)
}

// UpdateArchiveSettingsInWorkspace mengubah retensi arsip (khusus owner).
func (s *Service) UpdateArchiveSettingsInWorkspace(
	userID, workspaceID string, settings ArchiveSettings,
) (ArchiveSettings, error) {
	workspace, err := s.requireOwner(workspaceID, userID)
	if err != nil {
		return ArchiveSettings{}, err
	}
	if settings.ArchiveAfterDays < 1 {
		return ArchiveSettings{}, ErrInvalidArchiveAfterDays
	}
	if err := s.repo.SaveWorkspaceArchiveSettings(workspace.ID, settings, Now()); err != nil {
		return ArchiveSettings{}, err
	}
	return settings, nil
}

// ArchiveTask mengarsipkan task Done pada workspace personal pengguna.
func (s *Service) ArchiveTask(id, ownerID string) (*Task, error) {
	return s.ArchiveTaskByID(ownerID, id)
}

// ArchiveTaskByID mengarsipkan task Done yang dapat diakses pengguna.
func (s *Service) ArchiveTaskByID(userID, taskID string) (*Task, error) {
	task, err := s.loadAccessibleTask(userID, taskID)
	if err != nil {
		return nil, err
	}
	archived, err := s.repo.ArchiveTaskInWorkspace(task.ID, task.WorkspaceID, Now())
	if err != nil {
		return nil, err
	}
	if archived == nil {
		return nil, ErrTaskNotFound
	}
	if err := s.repo.EnrichTask(archived); err != nil {
		return nil, err
	}
	return archived, nil
}

// RestoreTask memulihkan task pada workspace personal pengguna.
func (s *Service) RestoreTask(id, ownerID string) (*Task, error) {
	return s.RestoreTaskByID(ownerID, id)
}

// RestoreTaskByID memulihkan task yang dapat diakses pengguna.
func (s *Service) RestoreTaskByID(userID, taskID string) (*Task, error) {
	task, err := s.loadAccessibleTask(userID, taskID)
	if err != nil {
		return nil, err
	}
	restored, err := s.repo.RestoreTaskInWorkspace(task.ID, task.WorkspaceID, Now())
	if err != nil {
		return nil, err
	}
	if restored == nil {
		return nil, ErrTaskNotFound
	}
	if err := s.repo.EnrichTask(restored); err != nil {
		return nil, err
	}
	return restored, nil
}

// ArchiveExpiredTasks mengarsipkan task Done sesuai retensi per workspace.
func (s *Service) ArchiveExpiredTasks(ctx context.Context, now time.Time) (int64, error) {
	return s.repo.ArchiveExpiredTasks(ctx, now)
}

// UpdateTask memperbarui tugas pada workspace personal pengguna.
func (s *Service) UpdateTask(id, ownerID string, req UpdateRequest) (*Task, error) {
	return s.UpdateTaskByID(ownerID, id, req)
}

// UpdateTaskByID memperbarui task setelah memeriksa workspace dan role.
func (s *Service) UpdateTaskByID(userID, taskID string, req UpdateRequest) (*Task, error) {
	task, err := s.loadAccessibleTask(userID, taskID)
	if err != nil {
		return nil, err
	}
	if req.WorkspaceID != nil && *req.WorkspaceID != "" && *req.WorkspaceID != task.WorkspaceID {
		return nil, ErrWorkspaceMismatch
	}
	if req.Title != nil && strings.TrimSpace(*req.Title) == "" {
		return nil, ErrEmptyTitle
	}
	if req.Status != nil {
		if !req.Status.Valid() {
			return nil, ErrInvalidStatus
		}
		group, err := s.repo.GetWorkspaceTaskGroup(string(*req.Status), task.WorkspaceID)
		if err != nil {
			return nil, err
		}
		if group == nil {
			return nil, ErrInvalidStatus
		}
	}
	if req.Position != nil && *req.Position < 0 {
		return nil, ErrInvalidPosition
	}
	if req.StartedAt.Set && req.StartedAt.Value != nil {
		normalized, err := normalizeTaskDateTime(*req.StartedAt.Value)
		if err != nil {
			return nil, err
		}
		req.StartedAt.Value = &normalized
	}
	if req.DueDate.Set && req.DueDate.Value != nil {
		normalized, err := normalizeTaskDateTime(*req.DueDate.Value)
		if err != nil {
			return nil, err
		}
		req.DueDate.Value = &normalized
	}
	if req.AssigneeID.Set {
		if err := s.validateAssignee(task.WorkspaceID, req.AssigneeID.Value); err != nil {
			return nil, err
		}
	}
	updated, err := s.repo.UpdateTaskInWorkspace(task.ID, task.WorkspaceID, userID, req, Now())
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, ErrTaskNotFound
	}
	if err := s.repo.EnrichTask(updated); err != nil {
		return nil, err
	}
	return updated, nil
}

// DeleteTask menghapus tugas pada workspace personal pengguna.
func (s *Service) DeleteTask(id, ownerID string) error {
	return s.DeleteTaskByID(ownerID, id)
}

// DeleteTaskByID menghapus task sesuai izin owner/member workspace.
func (s *Service) DeleteTaskByID(userID, taskID string) error {
	task, err := s.loadAccessibleTask(userID, taskID)
	if err != nil {
		return err
	}
	workspace, err := s.requireMembership(task.WorkspaceID, userID)
	if err != nil {
		return err
	}
	if workspace.Role != workspaces.RoleOwner && task.CreatedByID != userID {
		return ErrForbidden
	}
	return s.repo.DeleteTaskInWorkspace(task.ID, task.WorkspaceID)
}

func (s *Service) loadAccessibleTask(userID, taskID string) (*Task, error) {
	task, err := s.repo.GetTaskAnyByID(taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ErrTaskNotFound
	}
	if _, err := s.requireMembership(task.WorkspaceID, userID); err != nil {
		if errors.Is(err, ErrWorkspaceNotFound) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}
	return task, nil
}

func (s *Service) validateAssignee(workspaceID string, assigneeID *string) error {
	if assigneeID == nil || *assigneeID == "" {
		return nil
	}
	_, ok, err := s.workspaces.Membership(workspaceID, *assigneeID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrAssigneeNotMember
	}
	return nil
}

// validateParentTask memeriksa parent dari record tersimpan.
// Parent tidak ada atau berada di workspace lain sengaja diberi error yang sama
// agar keberadaan task lintas workspace tidak bocor.
func (s *Service) validateParentTask(workspaceID, parentTaskID string) error {
	parent, err := s.repo.GetTaskAnyByID(parentTaskID)
	if err != nil {
		return err
	}
	if parent == nil || parent.ArchivedAt != nil ||
		parent.WorkspaceID != workspaceID || parent.ParentTaskID != "" {
		return ErrInvalidParentTask
	}
	return nil
}

func normalizeTaskDateTime(value string) (string, error) {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return "", ErrInvalidTaskDateTime
	}
	return parsed.UTC().Format(time.RFC3339), nil
}

var (
	// ErrEmptyTitle dikembalikan saat judul kosong.
	ErrEmptyTitle = errors.New("judul wajib diisi")
	// ErrTaskNotFound dikembalikan saat tugas tidak ditemukan atau tidak dapat diakses.
	ErrTaskNotFound = errors.New("tugas tidak ditemukan")
	// ErrInvalidStatus dikembalikan saat status tugas tidak didukung.
	ErrInvalidStatus = errors.New("status tugas tidak valid")
	// ErrInvalidPosition dikembalikan saat posisi tugas negatif.
	ErrInvalidPosition = errors.New("posisi tugas tidak valid")
	// ErrTaskNotDone dikembalikan saat arsip manual diminta untuk task yang belum selesai.
	ErrTaskNotDone = errors.New("task belum selesai")
	// ErrInvalidArchiveAfterDays dikembalikan saat retensi arsip bukan bilangan positif.
	ErrInvalidArchiveAfterDays = errors.New("retensi arsip harus minimal satu hari")
	// ErrEmptyTaskGroupName dikembalikan saat nama grup kosong.
	ErrEmptyTaskGroupName = errors.New("nama grup wajib diisi")
	// ErrTaskGroupNameTooLong dikembalikan saat nama grup melebihi batas.
	ErrTaskGroupNameTooLong = errors.New("nama grup terlalu panjang")
	// ErrTaskGroupLimit dikembalikan saat grup melebihi batas workspace.
	ErrTaskGroupLimit = errors.New("jumlah grup maksimal tercapai")
	// ErrDuplicateTaskGroupName dikembalikan saat nama grup duplikat.
	ErrDuplicateTaskGroupName = errors.New("nama grup sudah digunakan")
	// ErrInvalidTaskGroupPosition dikembalikan saat urutan grup negatif.
	ErrInvalidTaskGroupPosition = errors.New("posisi grup tidak valid")
	// ErrTaskGroupNotFound dikembalikan saat grup tidak ditemukan pada workspace.
	ErrTaskGroupNotFound = errors.New("grup tugas tidak ditemukan")
	// ErrTaskGroupDefault dikembalikan saat pengguna mencoba menghapus grup bawaan.
	ErrTaskGroupDefault = errors.New("grup bawaan tidak dapat dihapus")
	// ErrTaskGroupNotEmpty dikembalikan saat grup masih memiliki task aktif.
	ErrTaskGroupNotEmpty = errors.New("grup masih memiliki tugas")
	// ErrAssigneeNotMember dikembalikan saat assignee bukan anggota workspace.
	ErrAssigneeNotMember = errors.New("assignee harus anggota workspace")
	// ErrWorkspaceMismatch dikembalikan saat body workspace_id tidak cocok dengan task.
	ErrWorkspaceMismatch = errors.New("workspace task tidak cocok")
	// ErrInvalidTaskDateTime dikembalikan saat waktu mulai atau tenggat tidak valid.
	ErrInvalidTaskDateTime = errors.New("tanggal dan waktu tugas tidak valid")
	// ErrInvalidParentTask dikembalikan saat parent tidak ada, diarsipkan, lintas workspace, atau berupa subtask.
	ErrInvalidParentTask = errors.New("parent task tidak valid")
	// ErrParentHasSubtasks dikembalikan saat parent masih memiliki subtask aktif maupun terarsip.
	ErrParentHasSubtasks = errors.New("parent masih memiliki subtask")
	// ErrWorkspaceNotFound adalah alias error modul workspaces.
	ErrWorkspaceNotFound = workspaces.ErrWorkspaceNotFound
	// ErrForbidden adalah alias error modul workspaces.
	ErrForbidden = workspaces.ErrForbidden
)

func mustID() string {
	id, err := appid.NewULID()
	if err != nil {
		log.Printf("peringatan generate ULID: %v", err)
		return ""
	}
	return id
}
