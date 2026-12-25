// Package tasks — logika bisnis tugas dan assignment.
package tasks

import (
	"context"
	"errors"
	"log"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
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
		workspaces: workspaces.NewService(workspaces.NewRepository(repo.db).WithStore(repo.store).WithUserDB(repo.userDB)),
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

// InsightsReport builds an authorized workspace snapshot and projected metrics.
func (s *Service) InsightsReport(userID, workspaceID, start, end string) (*InsightsReport, error) {
	if _, err := s.requireMembership(workspaceID, userID); err != nil {
		return nil, err
	}
	startTime, err := time.Parse(time.RFC3339, start)
	if err != nil {
		return nil, ErrInvalidInsightsPeriod
	}
	endTime, err := time.Parse(time.RFC3339, end)
	if err != nil {
		return nil, ErrInvalidInsightsPeriod
	}
	if endTime.Before(startTime) {
		return nil, ErrInvalidInsightsPeriod
	}
	firstDay := time.Date(startTime.UTC().Year(), startTime.UTC().Month(), startTime.UTC().Day(), 0, 0, 0, 0, time.UTC)
	lastDay := time.Date(endTime.UTC().Year(), endTime.UTC().Month(), endTime.UTC().Day(), 0, 0, 0, 0, time.UTC)
	if lastDay.After(firstDay.AddDate(2, 0, 0)) {
		return nil, ErrInvalidInsightsPeriod
	}

	tasks, groups, err := s.repo.ListWorkspaceTasksWithGroups(workspaceID)
	if err != nil {
		return nil, err
	}
	snapshot := InsightsSnapshot{
		StatusCounts: make(map[string]int64, len(groups)),
	}
	now := time.Now().UTC()
	for i := range tasks {
		if tasks[i].ArchivedAt != nil {
			continue
		}
		snapshot.ActiveTotal++
		statusID := string(tasks[i].Status)
		snapshot.StatusCounts[statusID]++
		if tasks[i].AssigneeID == nil || strings.TrimSpace(*tasks[i].AssigneeID) == "" {
			snapshot.UnassignedTotal++
		}
		if tasks[i].DueDate != nil {
			if due, parseErr := time.Parse(time.RFC3339Nano, *tasks[i].DueDate); parseErr == nil &&
				due.Before(now) {
				done := false
				for j := range groups {
					if groups[j].ID == statusID && groups[j].IsDone {
						done = true
						break
					}
				}
				if !done {
					snapshot.OverdueTotal++
				}
			}
		}
	}
	dailyStart := firstDay.Format(time.DateOnly)
	dailyEnd := lastDay.Format(time.DateOnly)
	daily, err := s.repo.StatusDailyInPeriod(workspaceID, dailyStart, dailyEnd)
	if err != nil {
		return nil, err
	}
	dailyCounts := make(map[string]int64, len(daily))
	for i := range daily {
		dailyCounts[daily[i].BucketDate] += daily[i].ThroughputCount
	}

	states, err := s.repo.StatusStatesInPeriod(workspaceID, start, end)
	if err != nil {
		return nil, err
	}
	durations := make([]int64, 0, len(states))
	includesSyntheticStarterActivity := false
	for i := range states {
		if states[i].SyntheticStarterActivity {
			for _, timestamp := range []*string{states[i].FirstStartedAt, states[i].FirstCompletedAt} {
				if timestamp == nil {
					continue
				}
				eventTime, parseErr := time.Parse(time.RFC3339Nano, *timestamp)
				if parseErr != nil {
					eventTime, parseErr = time.Parse(time.RFC3339, *timestamp)
				}
				if parseErr == nil && !eventTime.Before(startTime) && !eventTime.After(endTime) {
					includesSyntheticStarterActivity = true
					break
				}
			}
		}
		if states[i].FirstStartedAt == nil || states[i].FirstCompletedAt == nil {
			continue
		}
		started, err := time.Parse(time.RFC3339Nano, *states[i].FirstStartedAt)
		if err != nil {
			started, err = time.Parse(time.RFC3339, *states[i].FirstStartedAt)
		}
		completed, err2 := time.Parse(time.RFC3339Nano, *states[i].FirstCompletedAt)
		if err2 != nil {
			completed, err2 = time.Parse(time.RFC3339, *states[i].FirstCompletedAt)
		}
		if err != nil || err2 != nil {
			continue
		}
		if completed.Before(startTime) || completed.After(endTime) {
			continue
		}
		duration := int64(completed.Sub(started).Seconds())
		if duration >= 0 {
			durations = append(durations, duration)
		}
	}
	sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })
	var median int64
	if len(durations) > 0 {
		middle := len(durations) / 2
		if len(durations)%2 == 1 {
			median = durations[middle]
		} else {
			median = (durations[middle-1] + durations[middle]) / 2
		}
	}

	projection, err := s.repo.StatusProjectionForWorkspace(workspaceID)
	if err != nil {
		return nil, err
	}
	dailyThroughput := []DailyThroughput{}
	var throughput int64
	if projection != nil {
		for day := firstDay; !day.After(lastDay); day = day.AddDate(0, 0, 1) {
			bucketDate := day.Format(time.DateOnly)
			count := dailyCounts[bucketDate]
			dailyThroughput = append(dailyThroughput, DailyThroughput{
				BucketDate:      bucketDate,
				ThroughputCount: count,
			})
			throughput += count
		}
	}
	report := &InsightsReport{
		Snapshot:                         snapshot,
		Groups:                           make([]InsightsTaskGroup, 0, len(groups)),
		Period:                           InsightsPeriod{Start: startTime.UTC().Format(time.RFC3339), End: endTime.UTC().Format(time.RFC3339)},
		Throughput:                       throughput,
		ThroughputByDay:                  dailyThroughput,
		CycleMedianSeconds:               median,
		CycleTaskCount:                   int64(len(durations)),
		HistoryAvailable:                 projection != nil,
		IncludesSyntheticStarterActivity: includesSyntheticStarterActivity,
	}
	for i := range groups {
		report.Groups = append(report.Groups, InsightsTaskGroup{
			ID:   groups[i].ID,
			Name: groups[i].Name,
		})
	}
	if projection != nil {
		updatedAt := projection.LastUpdatedAt
		report.ProjectionUpdatedAt = &updatedAt
	}
	return report, nil
}

// SprintBurndownReport builds an authorized sprint chart from indexed daily projections.
func (s *Service) SprintBurndownReport(
	userID, workspaceID, sprintID, startDate, endDate string,
) (*SprintBurndownReport, error) {
	if _, err := s.requireMembership(workspaceID, userID); err != nil {
		return nil, err
	}
	if strings.TrimSpace(sprintID) == "" {
		return nil, ErrTaskNotFound
	}
	start, err := time.Parse(time.DateOnly, startDate)
	if err != nil {
		return nil, ErrInvalidSprintBurndownPeriod
	}
	end, err := time.Parse(time.DateOnly, endDate)
	if err != nil || end.Before(start) {
		return nil, ErrInvalidSprintBurndownPeriod
	}
	if end.Sub(start)/(24*time.Hour)+1 > MaxSprintBurndownPeriodDays {
		return nil, ErrInvalidSprintBurndownPeriod
	}
	now, nowErr := time.Parse(time.RFC3339Nano, Now())
	if nowErr != nil {
		now = time.Now().UTC()
	}
	now = now.UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if end.After(today) {
		points, err := BuildSprintBurndownPoints(startDate, endDate, "", nil)
		if err != nil {
			return nil, err
		}
		return &SprintBurndownReport{
			Unit:   "tasks",
			Points: points,
		}, nil
	}
	if err := s.repo.EnsureCollections(); err != nil {
		return nil, err
	}

	projection, snapshots, err := s.repo.SprintBurndownDailyInPeriod(
		workspaceID, sprintID, startDate, endDate,
	)
	if err != nil {
		return nil, err
	}

	historyAvailable := false
	var historyAvailableFrom *string
	historyDate := ""
	if projection != nil && strings.TrimSpace(projection.HistoryAvailableFrom) != "" && len(snapshots) > 0 {
		historyDate = projection.HistoryAvailableFrom
		historyStart, parseErr := time.Parse(time.DateOnly, historyDate)
		if parseErr != nil {
			return nil, ErrInvalidSprintBurndownPeriod
		}
		historyAvailable = !end.Before(historyStart)
		updated := historyStart.Format(time.RFC3339)
		historyAvailableFrom = &updated
	}

	points, err := BuildSprintBurndownPoints(startDate, endDate, historyDate, snapshots)
	if err != nil {
		return nil, err
	}
	if !historyAvailable {
		points, err = BuildSprintBurndownPoints(startDate, endDate, "", nil)
		if err != nil {
			return nil, err
		}
	}

	report := &SprintBurndownReport{
		Unit:             "tasks",
		Points:           points,
		HistoryAvailable: historyAvailable,
		IncludesSyntheticStarterActivity: historyAvailable &&
			sprintBurndownIncludesSyntheticStarterActivity(startDate, endDate, snapshots),
		HistoryAvailableFrom: historyAvailableFrom,
	}
	if projection != nil && strings.TrimSpace(projection.LastUpdatedAt) != "" {
		updatedAt := projection.LastUpdatedAt
		report.ProjectionUpdatedAt = &updatedAt
	}
	return report, nil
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
	if strings.TrimSpace(details) == "" {
		details = title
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
	if status != TaskStatusTodo {
		return nil, ErrTaskRequiresSprint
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

// RepoEnsureCollections memastikan collection task dan migrasi sprint_id tersedia.
func (s *Service) RepoEnsureCollections() error {
	return s.repo.EnsureCollections()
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
		if task.SprintID == nil && *req.Status != TaskStatusTodo {
			return nil, ErrTaskRequiresSprint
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
	if req.DependencyTaskIDs.Set {
		dependencies, err := s.validateDependencies(
			task.WorkspaceID,
			task.ID,
			req.DependencyTaskIDs.Value,
		)
		if err != nil {
			return nil, err
		}
		req.DependencyTaskIDs.Value = dependencies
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

// ListTaskComments returns a chronological page after verifying active workspace access.
func (s *Service) ListTaskComments(
	userID, workspaceID, taskID, cursor string, limit int,
) (*TaskCommentThreadsResponse, error) {
	workspaceID = strings.TrimSpace(workspaceID)
	taskID = strings.TrimSpace(taskID)
	if limit == 0 {
		limit = defaultTaskCommentLimit
	}
	if limit < 1 || limit > maxTaskCommentLimit {
		return nil, ErrInvalidTaskCommentLimit
	}
	if cursor != "" {
		offset, err := strconv.Atoi(cursor)
		if err != nil || offset < 0 {
			return nil, ErrInvalidTaskCommentCursor
		}
	}
	if _, err := s.loadTaskForComments(userID, workspaceID, taskID); err != nil {
		return nil, err
	}
	threads, nextCursor, err := s.repo.ListTaskCommentThreadsPage(workspaceID, taskID, cursor, limit)
	if err != nil {
		if errors.Is(err, collectionstore.ErrInvalidCursor) {
			return nil, ErrInvalidTaskCommentCursor
		}
		return nil, err
	}
	if err := s.repo.EnrichTaskCommentThreads(threads); err != nil {
		return nil, err
	}
	var next *string
	if nextCursor != "" {
		next = &nextCursor
	}
	return &TaskCommentThreadsResponse{Comments: threads, NextCursor: next}, nil
}

// CreateTaskComment creates a root comment or a reply in an authorized task.
func (s *Service) CreateTaskComment(
	userID, taskID string, req CreateTaskCommentRequest,
) (*TaskComment, error) {
	workspaceID := strings.TrimSpace(req.WorkspaceID)
	taskID = strings.TrimSpace(taskID)
	task, err := s.loadTaskForComments(userID, workspaceID, taskID)
	if err != nil {
		return nil, err
	}
	if task.ArchivedAt != nil {
		return nil, ErrTaskCommentsArchived
	}
	body, err := normalizeTaskCommentBody(req.Body)
	if err != nil {
		return nil, err
	}
	comment := &TaskComment{
		ID:               mustID(),
		WorkspaceID:      workspaceID,
		TaskID:           task.ID,
		AuthorID:         userID,
		ParentCommentID:  nonEmptyStringPointer(req.ParentCommentID),
		ReplyToCommentID: nonEmptyStringPointer(req.ReplyToCommentID),
		Body:             body,
		CommentedAt:      Now(),
	}
	if err := s.repo.CreateTaskComment(comment); err != nil {
		return nil, err
	}
	if err := s.repo.EnrichTaskComment(comment); err != nil {
		return nil, err
	}
	return comment, nil
}

// UpdateTaskComment edits a comment only when the authenticated user authored it.
func (s *Service) UpdateTaskComment(
	userID, workspaceID, taskID, commentID string, req UpdateTaskCommentRequest,
) (*TaskComment, error) {
	workspaceID = strings.TrimSpace(workspaceID)
	taskID = strings.TrimSpace(taskID)
	commentID = strings.TrimSpace(commentID)
	if strings.TrimSpace(req.WorkspaceID) != workspaceID {
		return nil, ErrWorkspaceMismatch
	}
	if _, err := s.loadTaskForComments(userID, workspaceID, taskID); err != nil {
		return nil, err
	}
	comment, err := s.repo.GetTaskComment(commentID, workspaceID, taskID)
	if err != nil {
		return nil, err
	}
	if comment.AuthorID != userID {
		return nil, ErrForbidden
	}
	body, err := normalizeTaskCommentBody(req.Body)
	if err != nil {
		return nil, err
	}
	updated, err := s.repo.UpdateTaskComment(commentID, workspaceID, taskID, body, Now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.EnrichTaskComment(updated); err != nil {
		return nil, err
	}
	return updated, nil
}

// DeleteTaskComment deletes an authored comment or one moderated by the workspace owner.
func (s *Service) DeleteTaskComment(userID, workspaceID, taskID, commentID string) error {
	workspaceID = strings.TrimSpace(workspaceID)
	taskID = strings.TrimSpace(taskID)
	commentID = strings.TrimSpace(commentID)
	workspace, _, err := s.loadTaskForCommentsWithWorkspace(userID, workspaceID, taskID)
	if err != nil {
		return err
	}
	comment, err := s.repo.GetTaskComment(commentID, workspaceID, taskID)
	if err != nil {
		return err
	}
	if comment.AuthorID != userID && workspace.Role != workspaces.RoleOwner {
		return ErrForbidden
	}
	return s.repo.DeleteTaskComment(commentID, workspaceID, taskID)
}

func (s *Service) loadTaskForComments(userID, workspaceID, taskID string) (*Task, error) {
	_, task, err := s.loadTaskForCommentsWithWorkspace(userID, workspaceID, taskID)
	return task, err
}

func (s *Service) loadTaskForCommentsWithWorkspace(
	userID, workspaceID, taskID string,
) (*workspaces.Workspace, *Task, error) {
	if workspaceID == "" || taskID == "" {
		return nil, nil, ErrTaskNotFound
	}
	workspace, err := s.requireMembership(workspaceID, userID)
	if err != nil {
		return nil, nil, err
	}
	task, err := s.repo.GetTaskInWorkspace(taskID, workspace.ID)
	if err != nil {
		return nil, nil, err
	}
	if task == nil {
		return nil, nil, ErrTaskNotFound
	}
	return workspace, task, nil
}

func normalizeTaskCommentBody(body string) (string, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return "", ErrEmptyTaskComment
	}
	if utf8.RuneCountInString(body) > maxTaskCommentBodyLength {
		return "", ErrTaskCommentTooLong
	}
	return body, nil
}

const (
	defaultTaskCommentLimit  = 20
	maxTaskCommentLimit      = 50
	maxTaskCommentBodyLength = 2000
)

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

func (s *Service) validateDependencies(
	workspaceID, taskID string,
	dependencyIDs []string,
) ([]string, error) {
	normalized := make([]string, 0, len(dependencyIDs))
	seen := make(map[string]struct{}, len(dependencyIDs))
	for _, dependencyID := range dependencyIDs {
		dependencyID = strings.TrimSpace(dependencyID)
		if dependencyID == "" || dependencyID == taskID {
			return nil, ErrInvalidDependency
		}
		if _, exists := seen[dependencyID]; exists {
			continue
		}
		seen[dependencyID] = struct{}{}
		dependency, err := s.repo.GetTaskInWorkspace(dependencyID, workspaceID)
		if err != nil || dependency == nil || dependency.ArchivedAt != nil {
			return nil, ErrInvalidDependency
		}
		cyclic, err := s.dependencyPathExists(
			workspaceID,
			dependencyID,
			taskID,
			make(map[string]bool),
		)
		if err != nil || cyclic {
			return nil, ErrInvalidDependency
		}
		normalized = append(normalized, dependencyID)
	}
	return normalized, nil
}

func (s *Service) dependencyPathExists(
	workspaceID, currentID, targetID string,
	visited map[string]bool,
) (bool, error) {
	if currentID == targetID {
		return true, nil
	}
	if visited[currentID] {
		return false, nil
	}
	visited[currentID] = true
	task, err := s.repo.GetTaskInWorkspace(currentID, workspaceID)
	if err != nil || task == nil || task.ArchivedAt != nil {
		return false, err
	}
	for _, dependencyID := range task.DependencyTaskIDs {
		cyclic, err := s.dependencyPathExists(
			workspaceID,
			dependencyID,
			targetID,
			visited,
		)
		if err != nil || cyclic {
			return cyclic, err
		}
	}
	return false, nil
}

func normalizeTaskDateTime(value string) (string, error) {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return "", ErrInvalidTaskDateTime
	}
	return parsed.UTC().Format(time.RFC3339), nil
}

var (
	// ErrInvalidInsightsPeriod dikembalikan saat rentang laporan tidak valid.
	ErrInvalidInsightsPeriod = errors.New("rentang laporan tidak valid")
	// ErrInvalidSprintBurndownPeriod is returned for invalid or oversized sprint chart dates.
	ErrInvalidSprintBurndownPeriod = errors.New("invalid sprint burndown period")
	// ErrEmptyTitle dikembalikan saat judul kosong.
	ErrEmptyTitle = errors.New("judul wajib diisi")
	// ErrTaskNotFound dikembalikan saat tugas tidak ditemukan atau tidak dapat diakses.
	ErrTaskNotFound = errors.New("tugas tidak ditemukan")
	// ErrInvalidStatus dikembalikan saat status tugas tidak didukung.
	ErrInvalidStatus = errors.New("status tugas tidak valid")
	// ErrTaskRequiresSprint dikembalikan saat task tanpa sprint meminta status selain Todo.
	ErrTaskRequiresSprint = errors.New("task harus masuk sprint sebelum statusnya dapat diubah")
	// ErrSprintRequiredForStarterSeed menandai seed awal yang tidak memiliki sprint tujuan.
	ErrSprintRequiredForStarterSeed = errors.New("sprint awal wajib tersedia sebelum seed task")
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
	// ErrEmptyTaskComment menandai body komentar kosong setelah di-trim.
	ErrEmptyTaskComment = errors.New("komentar wajib diisi")
	// ErrTaskCommentTooLong menandai body komentar yang melampaui batas karakter.
	ErrTaskCommentTooLong = errors.New("komentar terlalu panjang")
	// ErrTaskCommentsArchived menandai penambahan komentar pada task terarsip.
	ErrTaskCommentsArchived = errors.New("komentar pada task terarsip tidak dapat ditambah")
	// ErrInvalidTaskCommentLimit menandai batas pagination komentar yang tidak valid.
	ErrInvalidTaskCommentLimit = errors.New("batas komentar tidak valid")
	// ErrInvalidTaskCommentCursor menandai cursor pagination komentar yang tidak valid.
	ErrInvalidTaskCommentCursor = errors.New("cursor komentar tidak valid")
	// ErrInvalidTaskDateTime dikembalikan saat waktu mulai atau tenggat tidak valid.
	ErrInvalidTaskDateTime = errors.New("tanggal dan waktu tugas tidak valid")
	// ErrInvalidParentTask dikembalikan saat parent tidak ada, diarsipkan, lintas workspace, atau berupa subtask.
	ErrInvalidParentTask = errors.New("parent task tidak valid")
	// ErrInvalidDependency dikembalikan saat dependency tidak aktif, lintas workspace, atau membentuk siklus.
	ErrInvalidDependency = errors.New("dependency task tidak valid")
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
