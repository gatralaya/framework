package tasks

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework/core"
)

func TestArchiveHandlersEnforceOwnershipAndDoneStatus(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	handler := NewHandler(service)

	oldCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "user-1", true }
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })
	oldNow := Now
	Now = func() string { return "2026-01-20T12:00:00Z" }
	t.Cleanup(func() { Now = oldNow })

	otherUserTask := createPersonalTaskInStatusForTest(t, service, "user-2", "Task milik lain", TaskStatusDone)
	workspace, err := service.PersonalWorkspace("user-1")
	if err != nil {
		t.Fatal(err)
	}

	notOwned := runTaskHandler(t, handler.archive, http.MethodPost, otherUserTask.ID, "", workspace.ID)
	if notOwned.Code != http.StatusNotFound {
		t.Fatalf("archive task milik pengguna lain = %d, want 404", notOwned.Code)
	}

	todo, err := service.CreateTask("user-1", "Belum selesai")
	if err != nil {
		t.Fatal(err)
	}
	notDone := runTaskHandler(t, handler.archive, http.MethodPost, todo.ID, "", workspace.ID)
	if notDone.Code != http.StatusBadRequest {
		t.Fatalf("archive task todo = %d, want 400", notDone.Code)
	}

	done := createPersonalTaskInStatusForTest(t, service, "user-1", "Selesai", TaskStatusDone)
	archived := runTaskHandler(t, handler.archive, http.MethodPost, done.ID, "", workspace.ID)
	if archived.Code != http.StatusOK {
		t.Fatalf("archive task done = %d, body=%s", archived.Code, archived.Body)
	}
	var archivedResponse struct {
		Task Task `json:"task"`
	}
	if err := json.Unmarshal(archived.Body.Bytes(), &archivedResponse); err != nil {
		t.Fatal(err)
	}
	if archivedResponse.Task.ArchivedAt == nil {
		t.Fatalf("archive response has no archived_at: %+v", archivedResponse.Task)
	}

	restored := runTaskHandler(t, handler.restore, http.MethodPost, done.ID, "", workspace.ID)
	if restored.Code != http.StatusOK {
		t.Fatalf("restore task = %d, body=%s", restored.Code, restored.Body)
	}
	var restoredResponse struct {
		Task Task `json:"task"`
	}
	if err := json.Unmarshal(restored.Body.Bytes(), &restoredResponse); err != nil {
		t.Fatal(err)
	}
	if restoredResponse.Task.ArchivedAt != nil || restoredResponse.Task.CompletedAt == nil {
		t.Fatalf("restore response timestamps = archived:%v completed:%v", restoredResponse.Task.ArchivedAt, restoredResponse.Task.CompletedAt)
	}
}

func TestArchiveSettingsHandlerValidatesAndRequiresSession(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	handler := NewHandler(service)

	oldCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "", false }
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })
	unauthorized := runTaskHandler(t, handler.archiveSettings, http.MethodGet, "", "", "")
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized settings status = %d, want 401", unauthorized.Code)
	}

	framework.CurrentUser = func(*http.Request) (string, bool) { return "user-1", true }
	workspace, err := service.PersonalWorkspace("user-1")
	if err != nil {
		t.Fatal(err)
	}
	invalid := runTaskHandler(t, handler.updateArchiveSettings, http.MethodPatch, "", `{"archive_after_days":0}`, workspace.ID)
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("invalid retention status = %d, want 400", invalid.Code)
	}
	valid := runTaskHandler(t, handler.updateArchiveSettings, http.MethodPatch, "", `{"archive_after_days":30}`, workspace.ID)
	if valid.Code != http.StatusOK {
		t.Fatalf("valid retention status = %d, body=%s", valid.Code, valid.Body)
	}
}

func TestCreateHandlerPersistsMarkdownDetails(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))
	handler := NewHandler(service)

	oldCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "user-1", true }
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })

	workspace, err := service.PersonalWorkspace("user-1")
	if err != nil {
		t.Fatal(err)
	}
	response := runTaskHandler(
		t,
		handler.create,
		http.MethodPost,
		"",
		`{"title":"Task baru","status":"todo","details":"**Catatan**"}`,
		workspace.ID,
	)
	if response.Code != http.StatusCreated {
		t.Fatalf("create task status = %d, body=%s", response.Code, response.Body)
	}
	var result struct {
		Task Task `json:"task"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Task.Details != "**Catatan**" || result.Task.Status != TaskStatusTodo {
		t.Fatalf("created task = %+v", result.Task)
	}
}

func TestTaskHandlersRejectNonTodoStatusWithoutSprint(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	oldCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "user-1", true }
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })

	workspace, err := service.PersonalWorkspace("user-1")
	if err != nil {
		t.Fatal(err)
	}
	createResponse := runTaskHandler(
		t, handler.create, http.MethodPost, "",
		`{"title":"Not backlog","status":"in_progress","workspace_id":"`+workspace.ID+`"}`,
		workspace.ID,
	)
	if createResponse.Code != http.StatusBadRequest {
		t.Fatalf("create non-Todo backlog status = %d, body=%s; want 400", createResponse.Code, createResponse.Body)
	}

	task, err := service.CreateTask("user-1", "Backlog task")
	if err != nil {
		t.Fatal(err)
	}
	updateBody := `{"status":"done","workspace_id":"` + workspace.ID + `"}`
	updateResponse := runTaskHandler(t, handler.update, http.MethodPatch, task.ID, updateBody, workspace.ID)
	if updateResponse.Code != http.StatusBadRequest {
		t.Fatalf("update no-sprint status = %d, body=%s; want 400", updateResponse.Code, updateResponse.Body)
	}
}

func runTaskHandler(t *testing.T, handler http.HandlerFunc, method, id, body, workspaceID string) *httptest.ResponseRecorder {
	t.Helper()
	target := "/api/tasks/" + id
	if workspaceID != "" {
		target += "?workspace_id=" + workspaceID
	}
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	if id != "" {
		request.SetPathValue("id", id)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestTasksPageIncludesFavicon(t *testing.T) {
	previousCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "user-1", true }
	t.Cleanup(func() { framework.CurrentUser = previousCurrentUser })

	handler := NewHandler(nil).WithBaseURL("https://example.test")
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodGet,
		"/@alice@example.test/tasks?view=board",
		nil,
	)
	handler.tasksPage(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if !strings.Contains(recorder.Body.String(), `<link rel="icon" type="image/svg+xml" href="/static/favicon.svg" />`) {
		t.Fatal("tasks page is missing favicon")
	}
	if !strings.Contains(recorder.Body.String(), `<meta property="og:image" content="https://example.test/static/og-image.png" />`) {
		t.Fatal("tasks page is missing the Open Graph image")
	}
	body := recorder.Body.String()
	if !strings.Contains(body, "/static/js/entry.js") ||
		!strings.Contains(body, `"path":"/@alice@example.test/tasks?view=board"`) {
		t.Fatal("tasks page bootstrap must use the shared entry and preserve the legacy deep link")
	}
	if strings.Contains(body, "window.__INITIAL_DATA__ =") {
		t.Fatal("tasks page must leave initial-data parsing to the shared App entry")
	}
	if strings.Contains(body, "animate-pulse") {
		t.Fatal("tasks page should leave loading UI to React")
	}
}
