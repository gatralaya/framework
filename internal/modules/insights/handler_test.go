package insights

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	framework "github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/sprints"
	"github.com/gatralaya/framework/internal/modules/tasks"
	"github.com/gatralaya/framework/internal/modules/workspaces"
	_ "modernc.org/sqlite"
)

func TestParsePeriodCustomMaximum(t *testing.T) {
	request := func(end string) *http.Request {
		return httptest.NewRequest(
			http.MethodGet,
			"/api/insights?preset=custom&start=2024-01-01&end="+end,
			nil,
		)
	}

	if _, _, _, err := parsePeriod(request("2026-01-01")); err != nil {
		t.Fatalf("two-year custom period error = %v, want nil", err)
	}
	if _, _, _, err := parsePeriod(request("2026-01-02")); !errors.Is(err, errInsightsPeriodTooLong) {
		t.Fatalf("period over two years error = %v, want range-too-long error", err)
	}
	if _, _, _, err := parsePeriod(request("2023-12-31")); !errors.Is(err, tasks.ErrInvalidInsightsPeriod) {
		t.Fatalf("reversed custom period error = %v, want invalid-period error", err)
	}
}

func TestResolveSprintChartPeriodDefaultsOverridesAndUTC(t *testing.T) {
	oldNow := Now
	Now = func() time.Time {
		return time.Date(2026, 12, 17, 23, 30, 0, 0, time.FixedZone("UTC+7", 7*60*60))
	}
	t.Cleanup(func() { Now = oldNow })

	start := "2026-12-01"
	end := "2026-12-31"
	sprint := &sprints.Sprint{
		ID:        "sprint-1",
		Name:      "December",
		StartDate: &start,
		EndDate:   &end,
		CreatedAt: "2026-11-20T23:30:00-05:00",
	}
	resolvedStart, resolvedEnd, err := ResolveSprintChartPeriod(sprint, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if got := resolvedStart.Format(time.RFC3339); got != "2026-12-01T00:00:00Z" {
		t.Fatalf("default start = %q, want UTC sprint start", got)
	}
	if got := resolvedEnd.Format(time.RFC3339); got != "2026-12-31T23:59:59Z" {
		t.Fatalf("default end = %q, want UTC sprint end", got)
	}

	resolvedStart, resolvedEnd, err = ResolveSprintChartPeriod(sprint, "2026-12-10", "2026-12-15")
	if err != nil {
		t.Fatal(err)
	}
	if resolvedStart.Format(time.RFC3339) != "2026-12-10T00:00:00Z" ||
		resolvedEnd.Format(time.RFC3339) != "2026-12-15T23:59:59Z" {
		t.Fatalf("override period = %s to %s", resolvedStart.Format(time.RFC3339), resolvedEnd.Format(time.RFC3339))
	}

	noDates := &sprints.Sprint{
		ID:        "sprint-2",
		Name:      "No dates",
		CreatedAt: "2026-11-20T23:30:00-05:00",
	}
	resolvedStart, resolvedEnd, err = ResolveSprintChartPeriod(noDates, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if got := resolvedStart.Format(time.RFC3339); got != "2026-11-21T00:00:00Z" {
		t.Fatalf("created-at default start = %q, want UTC date 2026-11-21", got)
	}
	if got := resolvedEnd.Format(time.RFC3339); got != "2026-12-17T23:59:59Z" {
		t.Fatalf("current-date default end = %q, want UTC date 2026-12-17", got)
	}

	if _, _, err := ResolveSprintChartPeriod(sprint, "2026-12-20", "2026-12-10"); !errors.Is(err, ErrSprintChartPeriodInvalid) {
		t.Fatalf("reversed override error = %v, want invalid-period", err)
	}
	if _, _, err := ResolveSprintChartPeriod(sprint, "2026-01-01", "2027-01-01"); err != nil {
		t.Fatalf("366-day override error = %v, want nil", err)
	}
	if _, _, err := ResolveSprintChartPeriod(sprint, "2026-01-01", "2027-01-02"); !errors.Is(err, ErrSprintChartPeriodTooLong) {
		t.Fatalf("over-366 override error = %v, want too-long", err)
	}
}

type sprintChartFixture struct {
	control   *sql.DB
	tenant    *sql.DB
	workspace *workspaces.Workspace
	sprint    *sprints.Sprint
	noHistory *sprints.Sprint
	ownerID   string
	memberID  string
}

func newSprintChartFixture(t *testing.T) *sprintChartFixture {
	t.Helper()
	root := t.TempDir()
	control, err := sql.Open("sqlite", filepath.Join(root, "control.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = control.Close() })
	tenant, err := sql.Open("sqlite", filepath.Join(root, "tenant.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tenant.Close() })

	controlStore := collectionstore.New(control)
	for _, spec := range collectionstore.GlobalCollectionSpecs() {
		if _, err := controlStore.EnsureCollection(context.Background(), spec); err != nil {
			t.Fatalf("ensure control collection %s: %v", spec.Name, err)
		}
	}
	if _, err := controlStore.Insert(context.Background(), collectionstore.UsersCollection, collectionstore.Document{
		ID:          "tenant-member",
		Payload:     []byte(`{}`),
		ContentType: "application/json",
		Metadata: map[string]any{
			"email":      "member@example.test",
			"email_norm": "member@example.test",
		},
	}); err != nil {
		t.Fatalf("insert member identity: %v", err)
	}

	oldTasksNow := tasks.Now
	oldSprintsNow := sprints.Now
	oldWorkspacesNow := workspaces.Now
	oldInsightsNow := Now
	tasks.Now = func() string { return "2026-03-05T12:00:00Z" }
	sprints.Now = func() string { return "2026-03-01T22:00:00-05:00" }
	workspaces.Now = func() string { return "2026-03-01T22:00:00-05:00" }
	Now = func() time.Time { return time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() {
		tasks.Now = oldTasksNow
		sprints.Now = oldSprintsNow
		workspaces.Now = oldWorkspacesNow
		Now = oldInsightsNow
	})

	workspaceService := workspaces.NewService(
		workspaces.NewRepository(tenant).WithUserDB(control),
	)
	workspace, err := workspaceService.CreateWorkspace("tenant-owner", "Owner workspace")
	if err != nil {
		t.Fatal(err)
	}
	invitation, err := workspaceService.InviteWorkspaceMember(
		"tenant-owner", workspace.ID, "member@example.test",
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := workspaceService.AcceptWorkspaceInvitation(
		"tenant-member", invitation.ID, invitation.Token,
	); err != nil {
		t.Fatal(err)
	}

	sprintService := sprints.NewService(sprints.NewRepository(tenant))
	start := "2026-03-01"
	end := "2026-03-31"
	sprint, err := sprintService.Create("tenant-owner", sprints.CreateSprintRequest{
		WorkspaceID: workspace.ID,
		Name:        "March sprint",
		StartDate:   &start,
		EndDate:     &end,
	})
	if err != nil {
		t.Fatal(err)
	}
	noHistory, err := sprintService.Create("tenant-owner", sprints.CreateSprintRequest{
		WorkspaceID: workspace.ID,
		Name:        "Empty sprint",
		StartDate:   &start,
		EndDate:     &end,
	})
	if err != nil {
		t.Fatal(err)
	}

	taskRepo := tasks.NewRepository(tenant).WithUserDB(control)
	if err := taskRepo.EnsureCollections(); err != nil {
		t.Fatal(err)
	}
	taskService := tasks.NewService(taskRepo)
	task, err := taskService.CreateTaskInWorkspace(
		"tenant-owner", workspace.ID, "Chart task", "", tasks.TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := taskRepo.SetSprintInWorkspace(
		task.ID, workspace.ID, &sprint.ID, "2026-03-01T22:00:00-05:00",
	); err != nil {
		t.Fatal(err)
	}
	processed, err := tasks.ProcessSprintBurndownOutboxBatch(context.Background(), tenant, 50)
	if err != nil {
		t.Fatal(err)
	}
	if processed == 0 {
		t.Fatal("fixture projection processed no sprint chart events")
	}

	return &sprintChartFixture{
		control:   control,
		tenant:    tenant,
		workspace: workspace,
		sprint:    sprint,
		noHistory: noHistory,
		ownerID:   "tenant-owner",
		memberID:  "tenant-member",
	}
}

func TestOverviewReportUsesDedicatedService(t *testing.T) {
	fixture := newSprintChartFixture(t)
	handler := NewHandler(fixture.control, nil).WithTenantDB(fixture.tenant)

	oldCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) {
		return fixture.memberID, true
	}
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })

	request := httptest.NewRequest(
		http.MethodGet,
		"/@member@example.test/api/insights?workspace_id="+fixture.workspace.ID+"&preset=custom&start=2026-03-01&end=2026-03-05",
		nil,
	)
	request.SetPathValue("username", "@member@example.test")
	response := httptest.NewRecorder()
	handler.report(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("overview report status = %d, body=%s; want 200", response.Code, response.Body.String())
	}
	var report tasks.InsightsReport
	if err := json.Unmarshal(response.Body.Bytes(), &report); err != nil {
		t.Fatalf("decode overview report: %v", err)
	}
	if report.Period.Preset != "custom" {
		t.Fatalf("overview report preset = %q, want custom", report.Period.Preset)
	}
}

func TestSprintChartMemberSuccessAndResponseShape(t *testing.T) {
	fixture := newSprintChartFixture(t)
	handler := NewHandler(fixture.control, nil).WithTenantDB(fixture.tenant)

	oldCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) {
		return fixture.memberID, true
	}
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })

	request := httptest.NewRequest(
		http.MethodGet,
		"/@member@example.test/api/insights/sprints/"+fixture.sprint.ID+"/chart?workspace_id="+fixture.workspace.ID+"&start_date=2026-03-01&end_date=2026-03-05",
		nil,
	)
	request.SetPathValue("username", "@member@example.test")
	request.SetPathValue("sprint_id", fixture.sprint.ID)
	response := httptest.NewRecorder()
	handler.sprintChart(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("member chart status = %d, body=%s; want 200", response.Code, response.Body.String())
	}
	var report SprintChartReport
	if err := json.Unmarshal(response.Body.Bytes(), &report); err != nil {
		t.Fatalf("decode chart response: %v", err)
	}
	if report.Sprint.ID != fixture.sprint.ID || report.Unit != "tasks" {
		t.Fatalf("chart metadata = %+v, unit=%q", report.Sprint, report.Unit)
	}
	if len(report.Points) != 5 {
		t.Fatalf("chart points = %d, want 5", len(report.Points))
	}
	if report.Period.Start != "2026-03-01T00:00:00Z" ||
		report.Period.End != "2026-03-05T23:59:59Z" {
		t.Fatalf("chart period = %+v", report.Period)
	}
	foundUnavailable := false
	foundRealZero := false
	for _, point := range report.Points {
		if point.Remaining == nil || point.Completed == nil || point.TotalScope == nil {
			foundUnavailable = true
			continue
		}
		if *point.Completed == 0 {
			foundRealZero = true
		}
		if *point.Completed > *point.TotalScope || *point.Remaining != *point.TotalScope-*point.Completed {
			t.Fatalf("invalid chart invariant at %s: %+v", point.BucketDate, point)
		}
	}
	if !foundUnavailable {
		t.Fatal("partial history did not include unavailable pre-history null points")
	}
	if !foundRealZero {
		t.Fatal("real completed=0 point was not preserved as zero")
	}

	request = httptest.NewRequest(
		http.MethodGet,
		"/@member@example.test/api/insights/sprints/"+fixture.sprint.ID+
			"/chart?workspace_id="+fixture.workspace.ID+"&start_date=2026-03-01&end_date=2026-03-06",
		nil,
	)
	request.SetPathValue("username", "@member@example.test")
	request.SetPathValue("sprint_id", fixture.sprint.ID)
	response = httptest.NewRecorder()
	handler.sprintChart(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("future chart status = %d, body=%s; want 200", response.Code, response.Body.String())
	}
	if err := json.Unmarshal(response.Body.Bytes(), &report); err != nil {
		t.Fatalf("decode future chart response: %v", err)
	}
	if report.HistoryAvailable || report.IncludesSyntheticStarterActivity ||
		report.HistoryAvailableFrom != nil {
		t.Fatalf("future chart exposes history: %+v", report)
	}
	for _, point := range report.Points {
		if point.Remaining != nil || point.Completed != nil || point.TotalScope != nil {
			t.Fatalf("future chart contains point values: %+v", point)
		}
	}
}

func TestSprintChartAuthorizationAndSprintIsolation(t *testing.T) {
	fixture := newSprintChartFixture(t)
	handler := NewHandler(fixture.control, nil).WithTenantDB(fixture.tenant)

	oldCurrentUser := framework.CurrentUser
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })

	workspaceService := workspaces.NewService(
		workspaces.NewRepository(fixture.tenant).WithUserDB(fixture.control),
	)
	outsideWorkspace, err := workspaceService.CreateWorkspace("outside-owner", "Outside workspace")
	if err != nil {
		t.Fatal(err)
	}

	framework.CurrentUser = func(*http.Request) (string, bool) {
		return fixture.memberID, true
	}
	request := httptest.NewRequest(
		http.MethodGet,
		"/@member@example.test/api/insights/sprints/"+fixture.sprint.ID+"/chart?workspace_id="+outsideWorkspace.ID,
		nil,
	)
	request.SetPathValue("username", "@member@example.test")
	request.SetPathValue("sprint_id", fixture.sprint.ID)
	response := httptest.NewRecorder()
	handler.sprintChart(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("non-member workspace status = %d, body=%s; want 404", response.Code, response.Body.String())
	}

	secondSprint, err := sprints.NewService(sprints.NewRepository(fixture.tenant)).Create(
		"outside-owner",
		sprints.CreateSprintRequest{
			WorkspaceID: outsideWorkspace.ID,
			Name:        "Other sprint",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	request = httptest.NewRequest(
		http.MethodGet,
		"/@member@example.test/api/insights/sprints/"+secondSprint.ID+"/chart?workspace_id="+fixture.workspace.ID,
		nil,
	)
	request.SetPathValue("username", "@member@example.test")
	request.SetPathValue("sprint_id", secondSprint.ID)
	response = httptest.NewRecorder()
	handler.sprintChart(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("cross-workspace sprint status = %d, body=%s; want 404", response.Code, response.Body.String())
	}
}

func TestVelocityFutureAndNoHistoryResponseShape(t *testing.T) {
	fixture := newSprintChartFixture(t)
	handler := NewHandler(fixture.control, nil).WithTenantDB(fixture.tenant)

	oldCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) {
		return fixture.memberID, true
	}
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })

	request := httptest.NewRequest(
		http.MethodGet,
		"/@member@example.test/api/insights/velocity?workspace_id="+fixture.workspace.ID,
		nil,
	)
	request.SetPathValue("username", "@member@example.test")
	response := httptest.NewRecorder()
	handler.velocity(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("velocity status = %d, body=%s; want 200", response.Code, response.Body.String())
	}
	var report VelocityReport
	if err := json.Unmarshal(response.Body.Bytes(), &report); err != nil {
		t.Fatalf("decode velocity response: %v", err)
	}
	if report.WorkspaceID != fixture.workspace.ID || report.Unit != "tasks" {
		t.Fatalf("velocity metadata = %+v", report)
	}
	if len(report.Points) != 2 {
		t.Fatalf("velocity points = %d, want 2", len(report.Points))
	}
	for _, point := range report.Points {
		if point.ReferenceDate != "2026-03-31" {
			t.Fatalf("reference date = %q, want 2026-03-31", point.ReferenceDate)
		}
		if point.Velocity != nil || point.HistoryAvailable {
			t.Fatalf("future reference returned velocity/history: %+v", point)
		}
		if point.Sprint.ID == fixture.noHistory.ID && !point.ProjectionDelayed {
			t.Fatalf("missing projection metadata should delay velocity: %+v", point)
		}
		if point.Sprint.ID == fixture.sprint.ID && point.ProjectionDelayed {
			t.Fatalf("processed projection should not be delayed: %+v", point)
		}
	}
}

func TestVelocityReferenceDateHistoryAndAuthorization(t *testing.T) {
	fixture := newSprintChartFixture(t)
	handler := NewHandler(fixture.control, nil).WithTenantDB(fixture.tenant)

	oldCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) {
		return fixture.memberID, true
	}
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })

	oldNow := Now
	Now = func() time.Time { return time.Date(2026, 3, 31, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { Now = oldNow })

	request := httptest.NewRequest(
		http.MethodGet,
		"/@member@example.test/api/insights/velocity?workspace_id="+fixture.workspace.ID,
		nil,
	)
	request.SetPathValue("username", "@member@example.test")
	response := httptest.NewRecorder()
	handler.velocity(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("velocity status = %d, body=%s; want 200", response.Code, response.Body.String())
	}
	var report VelocityReport
	if err := json.Unmarshal(response.Body.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	foundRealZero := false
	for _, point := range report.Points {
		if point.Sprint.ID == fixture.sprint.ID {
			if !point.HistoryAvailable || point.Velocity == nil || *point.Velocity != 0 {
				t.Fatalf("reference-date velocity = %+v, want history=true and zero", point)
			}
			foundRealZero = true
		}
		if point.Sprint.ID == fixture.noHistory.ID {
			if point.HistoryAvailable || point.Velocity != nil {
				t.Fatalf("no-history velocity = %+v, want unavailable null", point)
			}
		}
	}
	if !foundRealZero {
		t.Fatal("sprint with projection not found in velocity report")
	}

	workspaceService := workspaces.NewService(
		workspaces.NewRepository(fixture.tenant).WithUserDB(fixture.control),
	)
	outside, err := workspaceService.CreateWorkspace("outside-owner", "Outside")
	if err != nil {
		t.Fatal(err)
	}
	request = httptest.NewRequest(
		http.MethodGet,
		"/@member@example.test/api/insights/velocity?workspace_id="+outside.ID,
		nil,
	)
	request.SetPathValue("username", "@member@example.test")
	response = httptest.NewRecorder()
	handler.velocity(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("non-member velocity status = %d, body=%s; want 404", response.Code, response.Body.String())
	}
}

func TestVelocityOpenSprintUsesCurrentUTCDate(t *testing.T) {
	fixture := newSprintChartFixture(t)
	sprintService := sprints.NewService(sprints.NewRepository(fixture.tenant))
	openSprint, err := sprintService.Create("tenant-owner", sprints.CreateSprintRequest{
		WorkspaceID: fixture.workspace.ID,
		Name:        "Open sprint",
	})
	if err != nil {
		t.Fatal(err)
	}

	oldNow := Now
	Now = func() time.Time {
		return time.Date(2026, 3, 31, 23, 30, 0, 0, time.FixedZone("UTC+7", 7*60*60)).UTC()
	}
	t.Cleanup(func() { Now = oldNow })

	handler := NewHandler(fixture.control, nil).WithTenantDB(fixture.tenant)
	oldCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) {
		return fixture.memberID, true
	}
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })

	request := httptest.NewRequest(
		http.MethodGet,
		"/@member@example.test/api/insights/velocity?workspace_id="+fixture.workspace.ID,
		nil,
	)
	request.SetPathValue("username", "@member@example.test")
	response := httptest.NewRecorder()
	handler.velocity(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("velocity status = %d, body=%s; want 200", response.Code, response.Body.String())
	}
	var report VelocityReport
	if err := json.Unmarshal(response.Body.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	for _, point := range report.Points {
		if point.Sprint.ID == openSprint.ID {
			if point.ReferenceDate != "2026-03-31" {
				t.Fatalf("open sprint reference date = %q, want 2026-03-31", point.ReferenceDate)
			}
			return
		}
	}
	t.Fatal("open sprint missing from velocity report")
}

func TestSprintCompletionReferenceDateAggregatesAndFreshness(t *testing.T) {
	fixture := newSprintChartFixture(t)
	now := "2026-03-31T12:00:00Z"
	oldTasksNow := tasks.Now
	oldNow := Now
	tasks.Now = func() string { return now }
	Now = func() time.Time { return time.Date(2026, 3, 31, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() {
		tasks.Now = oldTasksNow
		Now = oldNow
	})

	taskRepo := tasks.NewRepository(fixture.tenant).WithUserDB(fixture.control)
	taskService := tasks.NewService(taskRepo)
	for i := 0; i < 3; i++ {
		task, err := taskService.CreateTaskInWorkspace(
			fixture.ownerID, fixture.workspace.ID, "Completed task", "", tasks.TaskStatusTodo, nil,
		)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := taskRepo.SetSprintInWorkspace(
			task.ID, fixture.workspace.ID, &fixture.sprint.ID, now,
		); err != nil {
			t.Fatal(err)
		}
		done := tasks.TaskStatusDone
		if _, err := taskService.UpdateTaskByID(
			fixture.ownerID, task.ID, tasks.UpdateRequest{Status: &done},
		); err != nil {
			t.Fatal(err)
		}
	}

	emptyScopeTask, err := taskService.CreateTaskInWorkspace(
		fixture.ownerID, fixture.workspace.ID, "Removed from empty sprint", "", tasks.TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := taskRepo.SetSprintInWorkspace(
		emptyScopeTask.ID, fixture.workspace.ID, &fixture.noHistory.ID, now,
	); err != nil {
		t.Fatal(err)
	}
	if _, err := taskRepo.SetSprintInWorkspace(
		emptyScopeTask.ID, fixture.workspace.ID, nil, now,
	); err != nil {
		t.Fatal(err)
	}

	zeroCompletionSprint, err := sprints.NewService(sprints.NewRepository(fixture.tenant)).Create(
		fixture.ownerID,
		sprints.CreateSprintRequest{
			WorkspaceID: fixture.workspace.ID,
			Name:        "No completed tasks",
			StartDate:   fixture.sprint.StartDate,
			EndDate:     fixture.sprint.EndDate,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	zeroCompletionTask, err := taskService.CreateTaskInWorkspace(
		fixture.ownerID, fixture.workspace.ID, "Todo task", "", tasks.TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := taskRepo.SetSprintInWorkspace(
		zeroCompletionTask.ID, fixture.workspace.ID, &zeroCompletionSprint.ID, now,
	); err != nil {
		t.Fatal(err)
	}

	staleSprint, err := sprints.NewService(sprints.NewRepository(fixture.tenant)).Create(
		fixture.ownerID,
		sprints.CreateSprintRequest{
			WorkspaceID: fixture.workspace.ID,
			Name:        "Projection not initialized",
			StartDate:   fixture.sprint.StartDate,
			EndDate:     fixture.sprint.EndDate,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	futureStart := "2026-04-01"
	futureSprint, err := sprints.NewService(sprints.NewRepository(fixture.tenant)).Create(
		fixture.ownerID,
		sprints.CreateSprintRequest{
			WorkspaceID: fixture.workspace.ID,
			Name:        "Future sprint",
			StartDate:   &futureStart,
			EndDate:     &futureStart,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	futureTask, err := taskService.CreateTaskInWorkspace(
		fixture.ownerID, fixture.workspace.ID, "Future task", "", tasks.TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := taskRepo.SetSprintInWorkspace(
		futureTask.ID, fixture.workspace.ID, &futureSprint.ID, now,
	); err != nil {
		t.Fatal(err)
	}
	noEndSprint, err := sprints.NewService(sprints.NewRepository(fixture.tenant)).Create(
		fixture.ownerID,
		sprints.CreateSprintRequest{
			WorkspaceID: fixture.workspace.ID,
			Name:        "Sprint without end",
			StartDate:   fixture.sprint.StartDate,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tasks.ProcessSprintBurndownOutboxBatch(context.Background(), fixture.tenant, 50); err != nil {
		t.Fatal(err)
	}

	report, err := NewSprintCompletionService(fixture.control, nil).
		WithTenantDB(fixture.tenant).
		Report(fixture.ownerID, fixture.workspace.ID)
	if err != nil {
		t.Fatal(err)
	}
	if report.WorkspaceID != fixture.workspace.ID || report.Unit != "tasks" ||
		report.GeneratedAt != "2026-03-31T12:00:00Z" {
		t.Fatalf("report metadata = %+v", report)
	}
	if len(report.Points) != 6 {
		t.Fatalf("completion points = %d, want six workspace sprints", len(report.Points))
	}

	points := make(map[string]SprintCompletionPoint, len(report.Points))
	lastStart := ""
	for _, point := range report.Points {
		if point.StartDate != nil && *point.StartDate < lastStart {
			t.Fatalf("sprint points are not chronological: %+v", report.Points)
		}
		if point.StartDate != nil {
			lastStart = *point.StartDate
		}
		points[point.ID] = point
	}
	completed := points[fixture.sprint.ID]
	if completed.ReferenceDate != "2026-03-31" || !completed.HistoryAvailable ||
		completed.Completed == nil || *completed.Completed != 3 ||
		completed.TotalScope == nil || *completed.TotalScope != 4 ||
		completed.CompletionRate == nil || *completed.CompletionRate != 75 {
		t.Fatalf("3-of-4 sprint point = %+v, want 75%% at end date", completed)
	}
	if completed.ProjectionUpdatedAt == nil || completed.ProjectionDelayed {
		t.Fatalf("fresh projection metadata = %+v", completed)
	}
	if completed.InitialScope != nil || completed.CommitmentReliability != nil ||
		completed.ScopeAdditions != nil || completed.ScopeRemovals != nil ||
		completed.Carryover != nil || completed.InitialScopeStatus != sprintMetricStatusHistoryGap ||
		completed.CommitmentReliabilityStatus != sprintMetricStatusHistoryGap ||
		completed.ScopeAdditionsStatus != sprintMetricStatusHistoryGap ||
		completed.ScopeRemovalsStatus != sprintMetricStatusHistoryGap ||
		completed.CarryoverStatus != sprintMetricStatusHistoryGap {
		t.Fatalf("partial-history sprint commitment metrics = %+v, want history gap", completed)
	}

	emptyScope := points[fixture.noHistory.ID]
	if !emptyScope.HistoryAvailable || emptyScope.Completed == nil || *emptyScope.Completed != 0 ||
		emptyScope.TotalScope == nil || *emptyScope.TotalScope != 0 || emptyScope.CompletionRate != nil {
		t.Fatalf("empty-scope point = %+v, want available 0/0 and null rate", emptyScope)
	}

	zeroCompletion := points[zeroCompletionSprint.ID]
	if !zeroCompletion.HistoryAvailable || zeroCompletion.Completed == nil ||
		*zeroCompletion.Completed != 0 || zeroCompletion.TotalScope == nil ||
		*zeroCompletion.TotalScope != 1 || zeroCompletion.CompletionRate == nil ||
		*zeroCompletion.CompletionRate != 0 {
		t.Fatalf("zero-completion point = %+v, want 0/1 and 0%%", zeroCompletion)
	}

	unavailableHistory := points[staleSprint.ID]
	if unavailableHistory.ReferenceDate != "2026-03-31" || unavailableHistory.HistoryAvailable ||
		unavailableHistory.Completed != nil || unavailableHistory.TotalScope != nil ||
		unavailableHistory.CompletionRate != nil || !unavailableHistory.ProjectionDelayed {
		t.Fatalf("unavailable-history point = %+v, want distinct unavailable history and delayed freshness", unavailableHistory)
	}

	unavailable := points[futureSprint.ID]
	if unavailable.ReferenceDate != "2026-04-01" || unavailable.HistoryAvailable ||
		unavailable.Completed != nil || unavailable.TotalScope != nil || unavailable.CompletionRate != nil {
		t.Fatalf("future reference point = %+v, want null metrics", unavailable)
	}
	if unavailable.ReferenceDate <= report.GeneratedAt[:10] {
		t.Fatalf("future point date %s is not distinguishable from generated date %s", unavailable.ReferenceDate, report.GeneratedAt)
	}

	noEnd := points[noEndSprint.ID]
	if noEnd.InitialScope != nil || noEnd.CommitmentReliability != nil ||
		noEnd.ScopeAdditions != nil || noEnd.ScopeRemovals != nil ||
		noEnd.Carryover != nil || noEnd.MetricsStatus != sprintMetricStatusMissingEndDate ||
		noEnd.InitialScopeStatus != sprintMetricStatusMissingEndDate {
		t.Fatalf("no-end sprint point = %+v, want all commitment metrics unavailable", noEnd)
	}
}

func TestSprintCompletionCommitmentMetricsDeletedMovedAndReopened(t *testing.T) {
	fixture := newSprintChartFixture(t)
	oldTasksNow := tasks.Now
	oldNow := Now
	tasks.Now = func() string { return "2026-03-05T12:00:00Z" }
	Now = func() time.Time { return time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() {
		tasks.Now = oldTasksNow
		Now = oldNow
	})

	start := "2026-03-05"
	end := "2026-03-10"
	sprint, err := sprints.NewService(sprints.NewRepository(fixture.tenant)).Create(
		fixture.ownerID,
		sprints.CreateSprintRequest{
			WorkspaceID: fixture.workspace.ID,
			Name:        "Commitment sprint",
			StartDate:   &start,
			EndDate:     &end,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	taskRepo := tasks.NewRepository(fixture.tenant).WithUserDB(fixture.control)
	taskService := tasks.NewService(taskRepo)
	completed, err := taskService.CreateTaskInWorkspace(
		fixture.ownerID, fixture.workspace.ID, "Completed initial", "", tasks.TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	moved, err := taskService.CreateTaskInWorkspace(
		fixture.ownerID, fixture.workspace.ID, "Moved initial", "", tasks.TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	deleted, err := taskService.CreateTaskInWorkspace(
		fixture.ownerID, fixture.workspace.ID, "Deleted initial", "", tasks.TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := taskService.CreateTaskInWorkspace(
		fixture.ownerID, fixture.workspace.ID, "Reopened initial", "", tasks.TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range []*tasks.Task{completed, moved, deleted, reopened} {
		if _, err := taskRepo.SetSprintInWorkspace(
			task.ID, fixture.workspace.ID, &sprint.ID, "2026-03-05T12:00:00Z",
		); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := tasks.ProcessSprintBurndownOutboxBatch(context.Background(), fixture.tenant, 50); err != nil {
		t.Fatal(err)
	}

	tasks.Now = func() string { return "2026-03-08T12:00:00Z" }
	done := tasks.TaskStatusDone
	if _, err := taskService.UpdateTaskByID(
		fixture.ownerID, completed.ID, tasks.UpdateRequest{Status: &done},
	); err != nil {
		t.Fatal(err)
	}
	if _, err := taskService.UpdateTaskByID(
		fixture.ownerID, reopened.ID, tasks.UpdateRequest{Status: &done},
	); err != nil {
		t.Fatal(err)
	}
	todo := tasks.TaskStatusTodo
	if _, err := taskService.UpdateTaskByID(
		fixture.ownerID, reopened.ID, tasks.UpdateRequest{Status: &todo},
	); err != nil {
		t.Fatal(err)
	}
	if _, err := taskRepo.SetSprintInWorkspace(
		moved.ID, fixture.workspace.ID, nil, "2026-03-08T12:00:00Z",
	); err != nil {
		t.Fatal(err)
	}
	if err := taskService.DeleteTaskByID(fixture.ownerID, deleted.ID); err != nil {
		t.Fatal(err)
	}
	added, err := taskService.CreateTaskInWorkspace(
		fixture.ownerID, fixture.workspace.ID, "Added during sprint", "", tasks.TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := taskRepo.SetSprintInWorkspace(
		added.ID, fixture.workspace.ID, &sprint.ID, "2026-03-08T12:00:00Z",
	); err != nil {
		t.Fatal(err)
	}
	if _, err := tasks.ProcessSprintBurndownOutboxBatch(context.Background(), fixture.tenant, 50); err != nil {
		t.Fatal(err)
	}

	report, err := NewSprintCompletionService(fixture.control, nil).
		WithTenantDB(fixture.tenant).
		Report(fixture.ownerID, fixture.workspace.ID)
	if err != nil {
		t.Fatal(err)
	}
	var point *SprintCompletionPoint
	for i := range report.Points {
		if report.Points[i].ID == sprint.ID {
			point = &report.Points[i]
			break
		}
	}
	if point == nil {
		t.Fatal("commitment sprint missing from report")
	}
	if point.InitialScope == nil || *point.InitialScope != 4 {
		t.Fatalf("initial scope = %v, want 4", point.InitialScope)
	}
	if point.CommitmentReliability == nil ||
		point.CommitmentReliabilityStatus != sprintMetricStatusAvailable ||
		*point.CommitmentReliability != 25 {
		t.Fatalf("commitment reliability = %+v, want 25", point)
	}
	if point.Carryover == nil || *point.Carryover != 2 {
		t.Fatalf("carryover = %v, want 2 (moved and reopened initial tasks)", point.Carryover)
	}
	if point.ScopeAdditions == nil || *point.ScopeAdditions != 5 {
		t.Fatalf("scope additions = %v, want 5 (four at start plus one during interval)", point.ScopeAdditions)
	}
	if point.ScopeRemovals == nil || *point.ScopeRemovals != 2 {
		t.Fatalf("scope removals = %v, want 2 (deleted and moved)", point.ScopeRemovals)
	}
}

func TestSprintCompletionPendingOutboxEventMarksProjectionDelayed(t *testing.T) {
	fixture := newSprintChartFixture(t)
	oldTasksNow := tasks.Now
	oldNow := Now
	tasks.Now = func() string { return "2026-03-05T12:00:00Z" }
	Now = func() time.Time { return time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() {
		tasks.Now = oldTasksNow
		Now = oldNow
	})

	start := "2026-03-05"
	end := "2026-03-10"
	sprint, err := sprints.NewService(sprints.NewRepository(fixture.tenant)).Create(
		fixture.ownerID,
		sprints.CreateSprintRequest{
			WorkspaceID: fixture.workspace.ID,
			Name:        "Pending Outbox Sprint",
			StartDate:   &start,
			EndDate:     &end,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	taskRepo := tasks.NewRepository(fixture.tenant).WithUserDB(fixture.control)
	taskService := tasks.NewService(taskRepo)
	initialTask, err := taskService.CreateTaskInWorkspace(
		fixture.ownerID, fixture.workspace.ID, "Initial Task", "", tasks.TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := taskRepo.SetSprintInWorkspace(
		initialTask.ID, fixture.workspace.ID, &sprint.ID, "2026-03-05T12:00:00Z",
	); err != nil {
		t.Fatal(err)
	}
	if _, err := tasks.ProcessSprintBurndownOutboxBatch(context.Background(), fixture.tenant, 50); err != nil {
		t.Fatalf("process outbox: %v", err)
	}

	// Create a new task and assign it to the sprint without processing the outbox batch
	// so an unprocessed outbox event remains while projection timestamps are still equal/old.
	tasks.Now = func() string { return "2026-03-07T12:00:00Z" }
	unprocessedTask, err := taskService.CreateTaskInWorkspace(
		fixture.ownerID, fixture.workspace.ID, "Unprocessed Task", "", tasks.TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := taskRepo.SetSprintInWorkspace(
		unprocessedTask.ID, fixture.workspace.ID, &sprint.ID, "2026-03-07T12:00:00Z",
	); err != nil {
		t.Fatal(err)
	}

	report, err := NewSprintCompletionService(fixture.control, nil).
		WithTenantDB(fixture.tenant).
		Report(fixture.ownerID, fixture.workspace.ID)
	if err != nil {
		t.Fatal(err)
	}
	var point *SprintCompletionPoint
	for i := range report.Points {
		if report.Points[i].ID == sprint.ID {
			point = &report.Points[i]
			break
		}
	}
	if point == nil {
		t.Fatal("pending outbox sprint missing from report")
	}
	if !point.ProjectionDelayed {
		t.Fatalf("expected projection_delayed=true when outbox has unprocessed events")
	}
	if point.MetricsStatus != sprintMetricStatusProjectionDelayed {
		t.Fatalf("metrics_status = %q, want %q", point.MetricsStatus, sprintMetricStatusProjectionDelayed)
	}
	if point.InitialScope != nil || point.CommitmentReliability != nil || point.ScopeAdditions != nil || point.ScopeRemovals != nil || point.Carryover != nil {
		t.Fatalf("expected new metrics to be nil when projection is delayed, got %+v", point)
	}
}

func TestSprintCompletionEndpointAuthorizationAndRoute(t *testing.T) {
	fixture := newSprintChartFixture(t)
	handler := NewHandler(fixture.control, nil).WithTenantDB(fixture.tenant)

	oldCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return fixture.memberID, true }
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })

	framework.CurrentUser = func(*http.Request) (string, bool) { return "", false }
	request := httptest.NewRequest(
		http.MethodGet,
		"/@member@example.test/api/insights/sprint-completion?workspace_id="+fixture.workspace.ID,
		nil,
	)
	request.SetPathValue("username", "@member@example.test")
	response := httptest.NewRecorder()
	handler.sprintCompletion(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated sprint completion status = %d, body=%s; want 401", response.Code, response.Body.String())
	}

	framework.CurrentUser = func(*http.Request) (string, bool) { return fixture.memberID, true }
	request = httptest.NewRequest(
		http.MethodGet,
		"/@member@example.test/api/insights/sprint-completion?workspace_id="+fixture.workspace.ID,
		nil,
	)
	request.SetPathValue("username", "@member@example.test")
	response = httptest.NewRecorder()
	handler.sprintCompletion(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("authorized sprint completion status = %d, body=%s; want 200", response.Code, response.Body.String())
	}

	outside, err := workspaces.NewService(
		workspaces.NewRepository(fixture.tenant).WithUserDB(fixture.control),
	).CreateWorkspace("outside-owner", "Outside")
	if err != nil {
		t.Fatal(err)
	}
	request = httptest.NewRequest(
		http.MethodGet,
		"/@member@example.test/api/insights/sprint-completion?workspace_id="+outside.ID,
		nil,
	)
	request.SetPathValue("username", "@member@example.test")
	response = httptest.NewRecorder()
	handler.sprintCompletion(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("non-member sprint completion status = %d, body=%s; want 404", response.Code, response.Body.String())
	}
}

func TestVelocityReportUsesSeededSprintProjectionAndDisclosure(t *testing.T) {
	fixture := newSprintChartFixture(t)
	now := "2026-03-05T12:00:00Z"
	oldTasksNow := tasks.Now
	oldNow := Now
	tasks.Now = func() string { return now }
	Now = func() time.Time { return time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { tasks.Now = oldTasksNow })
	t.Cleanup(func() { Now = oldNow })

	seededSprints, err := sprints.SeedStarterSprints(fixture.tenant, fixture.ownerID, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(seededSprints) != 5 {
		t.Fatalf("seeded sprints = %d, want five", len(seededSprints))
	}
	endDate := now[:10]
	seededSprints[2].EndDate = &endDate
	if err := sprints.NewRepository(fixture.tenant).Update(context.Background(), seededSprints[2]); err != nil {
		t.Fatal(err)
	}
	sprintIDs := make([]string, len(seededSprints))
	for i := range seededSprints {
		sprintIDs[i] = seededSprints[i].ID
	}
	if err := tasks.SeedStarterTasksWithStatusHistory(
		fixture.tenant, fixture.ownerID, "en", now, sprintIDs...,
	); err != nil {
		t.Fatal(err)
	}
	if _, err := tasks.ProcessStatusOutboxBatch(context.Background(), fixture.tenant, 50); err != nil {
		t.Fatal(err)
	}
	if processed, err := tasks.ProcessSprintBurndownOutboxBatch(context.Background(), fixture.tenant, 50); err != nil {
		t.Fatal(err)
	} else if processed == 0 {
		t.Fatal("seed produced no sprint projection events")
	}

	report, err := NewVelocityService(fixture.control, nil).
		WithTenantDB(fixture.tenant).
		Report(fixture.ownerID, seededSprints[0].WorkspaceID)
	if err != nil {
		t.Fatal(err)
	}
	if !report.IncludesSyntheticStarterActivity {
		t.Fatalf("velocity report omitted synthetic disclosure: %+v", report)
	}
	pastSprintsWithVelocity := 0
	for _, point := range report.Points {
		if point.Sprint.ID == seededSprints[0].ID || point.Sprint.ID == seededSprints[1].ID {
			if !point.HistoryAvailable || point.Velocity == nil || *point.Velocity != 1 {
				t.Fatalf("seeded past sprint velocity = %+v, want projected velocity 1", point)
			}
			pastSprintsWithVelocity++
		}
	}
	if pastSprintsWithVelocity != 2 {
		t.Fatalf("seeded past sprints with velocity = %d, want 2", pastSprintsWithVelocity)
	}
}

func TestSprintChartUnavailableHistoryAndPeriodValidation(t *testing.T) {
	fixture := newSprintChartFixture(t)
	handler := NewHandler(fixture.control, nil).WithTenantDB(fixture.tenant)

	oldCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) {
		return fixture.memberID, true
	}
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })

	requestNoHistory := httptest.NewRequest(
		http.MethodGet,
		"/@member@example.test/api/insights/sprints/"+fixture.noHistory.ID+"/chart?workspace_id="+fixture.workspace.ID+"&start_date=2026-03-01&end_date=2026-03-03",
		nil,
	)
	requestNoHistory.SetPathValue("username", "@member@example.test")
	requestNoHistory.SetPathValue("sprint_id", fixture.noHistory.ID)
	response := httptest.NewRecorder()
	handler.sprintChart(response, requestNoHistory)
	if response.Code != http.StatusOK {
		t.Fatalf("no-history status = %d, body=%s; want 200", response.Code, response.Body.String())
	}
	var report SprintChartReport
	if err := json.Unmarshal(response.Body.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.HistoryAvailable {
		t.Fatalf("no-history report history_available = true")
	}
	if report.HistoryAvailableFrom != nil {
		t.Fatalf("no-history history_available_from = %v, want nil", *report.HistoryAvailableFrom)
	}
	for _, point := range report.Points {
		if point.Remaining != nil || point.Completed != nil || point.TotalScope != nil {
			t.Fatalf("no-history point contains real metrics: %+v", point)
		}
	}

	invalidRequest := httptest.NewRequest(
		http.MethodGet,
		"/@member@example.test/api/insights/sprints/"+fixture.sprint.ID+"/chart?workspace_id="+fixture.workspace.ID+"&start_date=2026-03-05&end_date=2026-03-01",
		nil,
	)
	invalidRequest.SetPathValue("username", "@member@example.test")
	invalidRequest.SetPathValue("sprint_id", fixture.sprint.ID)
	invalidResponse := httptest.NewRecorder()
	handler.sprintChart(invalidResponse, invalidRequest)
	if invalidResponse.Code != http.StatusBadRequest {
		t.Fatalf("invalid period status = %d, body=%s; want 400", invalidResponse.Code, invalidResponse.Body.String())
	}

	tooLongRequest := httptest.NewRequest(
		http.MethodGet,
		"/@member@example.test/api/insights/sprints/"+fixture.sprint.ID+"/chart?workspace_id="+fixture.workspace.ID+"&start_date=2026-01-01&end_date=2027-01-02",
		nil,
	)
	tooLongRequest.SetPathValue("username", "@member@example.test")
	tooLongRequest.SetPathValue("sprint_id", fixture.sprint.ID)
	tooLongResponse := httptest.NewRecorder()
	handler.sprintChart(tooLongResponse, tooLongRequest)
	if tooLongResponse.Code != http.StatusBadRequest {
		t.Fatalf("over-366 period status = %d, body=%s; want 400", tooLongResponse.Code, tooLongResponse.Body.String())
	}
}
