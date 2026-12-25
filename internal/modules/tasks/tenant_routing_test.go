package tasks

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"

	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/workspaces"
)

func TestTasksHandlerRoutesSharedWorkspaceToOwnerTenant(t *testing.T) {
	fixture := newTenantTestFixture(t)
	ownerRepository := NewRepository(fixture.owner.DB).WithStore(fixture.owner.Store)
	if err := ownerRepository.EnsureCollections(); err != nil {
		t.Fatalf("migrasi tenant owner: %v", err)
	}

	workspaceService := workspaces.NewService(
		workspaces.NewRepository(fixture.owner.DB).WithStore(fixture.owner.Store).WithUserDB(fixture.control.DB),
	)
	workspace, err := workspaceService.CreateWorkspace("tenant-owner", "Workspace bersama")
	if err != nil {
		t.Fatalf("buat workspace bersama: %v", err)
	}
	invitation, err := workspaceService.InviteWorkspaceMember(
		"tenant-owner",
		workspace.ID,
		"member@example.test",
	)
	if err != nil {
		t.Fatalf("undang member: %v", err)
	}
	if _, err := workspaceService.AcceptWorkspaceInvitation(
		"tenant-member",
		invitation.ID,
		invitation.Token,
	); err != nil {
		t.Fatalf("terima undangan pada tenant owner: %v", err)
	}

	taskService := NewService(ownerRepository)
	task, err := taskService.CreateTaskInWorkspace(
		"tenant-owner",
		workspace.ID,
		"Task kanonis",
		"",
		TaskStatusTodo,
		nil,
	)
	if err != nil {
		t.Fatalf("buat task pada tenant owner: %v", err)
	}

	handler := NewHandler(taskService, fixture.resolver)
	handler.WithControlDB(fixture.control.DB)
	handler.lookupUser = func(email string) (string, bool) {
		if email == "member@example.test" {
			return "tenant-member", true
		}
		return "", false
	}
	handler.lookupEmail = func(userID string) (string, bool) {
		if userID == "tenant-owner" {
			return "owner@example.test", true
		}
		if userID == "tenant-member" {
			return "member@example.test", true
		}
		return "", false
	}
	oldCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "tenant-member", true }
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })

	listForMember := func() *httptest.ResponseRecorder {
		t.Helper()
		query := url.Values{"workspace_id": {workspace.ID}}
		request := httptest.NewRequest(
			http.MethodGet,
			"/@member@example.test/api/tasks?"+query.Encode(),
			nil,
		)
		request.SetPathValue("username", "@member@example.test")
		response := httptest.NewRecorder()
		handler.list(response, request)
		return response
	}

	response := listForMember()
	if response.Code != http.StatusOK {
		t.Fatalf("member list task status = %d, body=%s; want %d",
			response.Code, response.Body, http.StatusOK)
	}
	var result struct {
		Tasks []Task `json:"tasks"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode task list: %v", err)
	}
	if len(result.Tasks) != 1 || result.Tasks[0].ID != task.ID {
		t.Fatalf("member melihat tasks %+v; want task %q", result.Tasks, task.ID)
	}

	if err := workspaceService.RemoveWorkspaceMember(
		"tenant-owner",
		workspace.ID,
		"tenant-member",
	); err != nil {
		t.Fatalf("cabut membership: %v", err)
	}
	response = listForMember()
	if response.Code != http.StatusNotFound && response.Code != http.StatusForbidden {
		t.Fatalf("request setelah membership dicabut = %d, body=%s; want 403/404",
			response.Code, response.Body)
	}
}

func TestTasksRouteContractRequiresMatchingUsernameAndWorkspace(t *testing.T) {
	fixture := newTenantTestFixture(t)
	handler := NewHandler(NewService(NewRepository(fixture.member.DB)), fixture.resolver).
		WithControlDB(fixture.control.DB)
	handler.lookupUser = func(email string) (string, bool) {
		switch email {
		case "member@example.test":
			return "tenant-member", true
		case "owner@example.test":
			return "tenant-owner", true
		default:
			return "", false
		}
	}

	oldCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "tenant-member", true }
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })

	request := httptest.NewRequest(http.MethodGet, "/@member@example.test/api/tasks", nil)
	request.SetPathValue("username", "@member@example.test")
	if userID, ok := handler.resolveUserID(request); !ok || userID != "tenant-member" {
		t.Fatalf("matching username resolved to %q, ok=%v", userID, ok)
	}
	request.SetPathValue("username", "@owner@example.test")
	if userID, ok := handler.resolveUserID(request); ok {
		t.Fatalf("mismatched username resolved to %q", userID)
	}

	request = httptest.NewRequest(http.MethodGet, "/@member@example.test/api/tasks", nil)
	request.SetPathValue("username", "@member@example.test")
	response := httptest.NewRecorder()
	handler.list(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("missing workspace_id status = %d, body=%s; want %d",
			response.Code, response.Body, http.StatusBadRequest)
	}
}

func TestTaskAndWorkspaceRoutesAreMountedOnlyInUserNamespace(t *testing.T) {
	root := t.TempDir()
	config := framework.Default()
	config.DatabaseURL = filepath.Join(root, "control.db")
	config.UserDatabaseDir = filepath.Join(root, "tenants")
	app, err := framework.New(config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := app.TenantDatabases().Close(t.Context()); err != nil {
			t.Errorf("close tenant databases: %v", err)
		}
		if err := app.DB().Close(); err != nil {
			t.Errorf("close control database: %v", err)
		}
	})

	Register(app)
	workspaces.Register(app)

	for _, route := range []struct {
		path       string
		wantStatus int
	}{
		{path: "/@member@example.test/api/tasks", wantStatus: http.StatusUnauthorized},
		{path: "/@member@example.test/api/workspaces", wantStatus: http.StatusUnauthorized},
		{path: "/api/tasks", wantStatus: http.StatusNotFound},
		{path: "/api/workspaces", wantStatus: http.StatusNotFound},
	} {
		request := httptest.NewRequest(http.MethodGet, route.path, nil)
		response := httptest.NewRecorder()
		app.Mux().ServeHTTP(response, request)
		if response.Code != route.wantStatus {
			t.Errorf("%s status = %d, body=%s; want %d",
				route.path, response.Code, response.Body, route.wantStatus)
		}
	}
}
