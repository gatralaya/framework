package tasks

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/workspaces"
)

func TestTaskCommentHandlersRequireSessionAndWorkspaceAccess(t *testing.T) {
	service, handler, workspace, task := taskCommentHandlerFixture(t)
	oldCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "", false }
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })

	unauthorized := callTaskCommentHandler(t, handler.listTaskComments, http.MethodGet,
		"/@member@example.com/api/tasks/"+task.ID+"/comments?workspace_id="+url.QueryEscape(workspace.ID), task.ID, "", "")
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized list status = %d, want 401", unauthorized.Code)
	}

	framework.CurrentUser = func(*http.Request) (string, bool) { return "member", true }
	mismatchedUsername := httptest.NewRequest(http.MethodGet,
		"/@owner@example.com/api/tasks/"+task.ID+"/comments?workspace_id="+url.QueryEscape(workspace.ID), nil)
	mismatchedUsername.SetPathValue("username", "@owner@example.com")
	mismatchedUsername.SetPathValue("task_id", task.ID)
	response := httptest.NewRecorder()
	handler.listTaskComments(response, mismatchedUsername)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("username mismatch status = %d, want 401", response.Code)
	}

	outsider := callTaskCommentHandler(t, handler.listTaskComments, http.MethodGet,
		"/@outsider@example.com/api/tasks/"+task.ID+"/comments?workspace_id="+url.QueryEscape(workspace.ID), task.ID, "", "")
	if outsider.Code != http.StatusUnauthorized {
		t.Fatalf("outsider with mismatched path status = %d, want 401", outsider.Code)
	}
	framework.CurrentUser = func(*http.Request) (string, bool) { return "outsider", true }
	nonmember := callTaskCommentHandler(t, handler.listTaskComments, http.MethodGet,
		"/@outsider@example.com/api/tasks/"+task.ID+"/comments?workspace_id="+url.QueryEscape(workspace.ID), task.ID, "", "")
	if nonmember.Code != http.StatusNotFound {
		t.Fatalf("nonmember list status = %d, want safe 404", nonmember.Code)
	}

	otherTask, err := service.CreateTask("owner", "Personal task")
	if err != nil {
		t.Fatal(err)
	}
	framework.CurrentUser = func(*http.Request) (string, bool) { return "member", true }
	mismatchedTask := callTaskCommentHandler(t, handler.listTaskComments, http.MethodGet,
		"/@member@example.com/api/tasks/"+otherTask.ID+"/comments?workspace_id="+url.QueryEscape(workspace.ID), otherTask.ID, "", "")
	if mismatchedTask.Code != http.StatusNotFound {
		t.Fatalf("task in another workspace status = %d, want safe 404", mismatchedTask.Code)
	}
}

func TestTaskCommentHandlersCreateListEditDeleteThreadsAndPagination(t *testing.T) {
	_, handler, workspace, task := taskCommentHandlerFixture(t)
	oldCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "member", true }
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })
	oldNow := Now
	Now = func() string { return "2026-12-11T09:00:00Z" }
	t.Cleanup(func() { Now = oldNow })

	createRoot := callTaskCommentHandler(t, handler.createTaskComment, http.MethodPost,
		"/@member@example.com/api/tasks/"+task.ID+"/comments",
		task.ID, "", `{"workspace_id":"`+workspace.ID+`","body":"  root comment  "}`)
	if createRoot.Code != http.StatusCreated {
		t.Fatalf("create root status = %d, body=%s", createRoot.Code, createRoot.Body)
	}
	root := decodeTaskCommentResponse(t, createRoot)
	if root.Body != "root comment" || root.Author == nil || root.Author.ID != "member" ||
		root.Author.Email != "member@example.com" || root.ParentCommentID != nil {
		t.Fatalf("root response not normalized/enriched: %+v", root)
	}

	Now = func() string { return "2026-12-11T09:01:00Z" }
	createReply := callTaskCommentHandler(t, handler.createTaskComment, http.MethodPost,
		"/@member@example.com/api/tasks/"+task.ID+"/comments",
		task.ID, "", `{"workspace_id":"`+workspace.ID+`","body":" reply ","parent_comment_id":"`+root.ID+`","reply_to_comment_id":"`+root.ID+`"}`)
	if createReply.Code != http.StatusCreated {
		t.Fatalf("create reply status = %d, body=%s", createReply.Code, createReply.Body)
	}
	reply := decodeTaskCommentResponse(t, createReply)
	if reply.Body != "reply" || reply.ParentCommentID == nil || *reply.ParentCommentID != root.ID {
		t.Fatalf("reply response wrong: %+v", reply)
	}

	Now = func() string { return "2026-12-11T09:02:00Z" }
	secondRootResponse := callTaskCommentHandler(t, handler.createTaskComment, http.MethodPost,
		"/@member@example.com/api/tasks/"+task.ID+"/comments",
		task.ID, "", `{"workspace_id":"`+workspace.ID+`","body":"second root"}`)
	if secondRootResponse.Code != http.StatusCreated {
		t.Fatalf("create second root status = %d, body=%s", secondRootResponse.Code, secondRootResponse.Body)
	}
	secondRoot := decodeTaskCommentResponse(t, secondRootResponse)

	firstPage := callTaskCommentHandler(t, handler.listTaskComments, http.MethodGet,
		"/@member@example.com/api/tasks/"+task.ID+"/comments?workspace_id="+url.QueryEscape(workspace.ID)+"&limit=1",
		task.ID, "", "")
	if firstPage.Code != http.StatusOK {
		t.Fatalf("list page status = %d, body=%s", firstPage.Code, firstPage.Body)
	}
	var page TaskCommentThreadsResponse
	if err := json.Unmarshal(firstPage.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Comments) != 1 || page.Comments[0].ID != root.ID ||
		page.Comments[0].ReplyCount != 1 || len(page.Comments[0].Replies) != 1 ||
		page.Comments[0].Replies[0].ID != reply.ID || page.Comments[0].Author == nil ||
		page.Comments[0].Replies[0].Author == nil || page.NextCursor == nil {
		t.Fatalf("first page not chronological/enriched/threaded: %+v", page)
	}

	nextPage := callTaskCommentHandler(t, handler.listTaskComments, http.MethodGet,
		"/@member@example.com/api/tasks/"+task.ID+"/comments?workspace_id="+url.QueryEscape(workspace.ID)+"&limit=1&cursor="+url.QueryEscape(*page.NextCursor),
		task.ID, "", "")
	if nextPage.Code != http.StatusOK {
		t.Fatalf("next page status = %d, body=%s", nextPage.Code, nextPage.Body)
	}
	var next TaskCommentThreadsResponse
	if err := json.Unmarshal(nextPage.Body.Bytes(), &next); err != nil {
		t.Fatal(err)
	}
	if len(next.Comments) != 1 || next.Comments[0].ID != secondRoot.ID || next.NextCursor != nil {
		t.Fatalf("next page = %+v, want root %s", next, secondRoot.ID)
	}

	framework.CurrentUser = func(*http.Request) (string, bool) { return "owner", true }
	editDenied := callTaskCommentHandler(t, handler.updateTaskComment, http.MethodPatch,
		"/@owner@example.com/api/tasks/"+task.ID+"/comments/"+root.ID,
		task.ID, root.ID, `{"workspace_id":"`+workspace.ID+`","body":"owner edit"}`)
	if editDenied.Code != http.StatusForbidden {
		t.Fatalf("edit by non-author status = %d, want 403", editDenied.Code)
	}

	framework.CurrentUser = func(*http.Request) (string, bool) { return "member", true }
	updatedResponse := callTaskCommentHandler(t, handler.updateTaskComment, http.MethodPatch,
		"/@member@example.com/api/tasks/"+task.ID+"/comments/"+root.ID,
		task.ID, root.ID, `{"workspace_id":"`+workspace.ID+`","body":"  updated  "}`)
	if updatedResponse.Code != http.StatusOK {
		t.Fatalf("edit status = %d, body=%s", updatedResponse.Code, updatedResponse.Body)
	}
	updated := decodeTaskCommentResponse(t, updatedResponse)
	if updated.Body != "updated" || updated.EditedAt == nil ||
		updated.CommentedAt != root.CommentedAt {
		t.Fatalf("updated comment = %+v", updated)
	}

	deleteRootBeforeReplies := callTaskCommentHandler(t, handler.deleteTaskComment, http.MethodDelete,
		"/@member@example.com/api/tasks/"+task.ID+"/comments/"+root.ID+"?workspace_id="+url.QueryEscape(workspace.ID),
		task.ID, root.ID, "")
	if deleteRootBeforeReplies.Code != http.StatusConflict {
		t.Fatalf("delete root with replies status = %d, want 409", deleteRootBeforeReplies.Code)
	}
	deleteReply := callTaskCommentHandler(t, handler.deleteTaskComment, http.MethodDelete,
		"/@member@example.com/api/tasks/"+task.ID+"/comments/"+reply.ID+"?workspace_id="+url.QueryEscape(workspace.ID),
		task.ID, reply.ID, "")
	if deleteReply.Code != http.StatusNoContent {
		t.Fatalf("delete reply status = %d, body=%s", deleteReply.Code, deleteReply.Body)
	}
	framework.CurrentUser = func(*http.Request) (string, bool) { return "owner", true }
	deleteRootAsOwner := callTaskCommentHandler(t, handler.deleteTaskComment, http.MethodDelete,
		"/@owner@example.com/api/tasks/"+task.ID+"/comments/"+root.ID+"?workspace_id="+url.QueryEscape(workspace.ID),
		task.ID, root.ID, "")
	if deleteRootAsOwner.Code != http.StatusNoContent {
		t.Fatalf("owner delete root status = %d, body=%s", deleteRootAsOwner.Code, deleteRootAsOwner.Body)
	}

	ownerCommentResponse := callTaskCommentHandler(t, handler.createTaskComment, http.MethodPost,
		"/@owner@example.com/api/tasks/"+task.ID+"/comments",
		task.ID, "", `{"workspace_id":"`+workspace.ID+`","body":"owner comment"}`)
	if ownerCommentResponse.Code != http.StatusCreated {
		t.Fatalf("create owner comment status = %d, body=%s", ownerCommentResponse.Code, ownerCommentResponse.Body)
	}
	ownerComment := decodeTaskCommentResponse(t, ownerCommentResponse)
	framework.CurrentUser = func(*http.Request) (string, bool) { return "member", true }
	deleteOtherAuthor := callTaskCommentHandler(t, handler.deleteTaskComment, http.MethodDelete,
		"/@member@example.com/api/tasks/"+task.ID+"/comments/"+ownerComment.ID+"?workspace_id="+url.QueryEscape(workspace.ID),
		task.ID, ownerComment.ID, "")
	if deleteOtherAuthor.Code != http.StatusForbidden {
		t.Fatalf("member delete another author's comment status = %d, want 403", deleteOtherAuthor.Code)
	}
}

func TestTaskCommentHandlersValidateThreadBodyAndArchivedTask(t *testing.T) {
	service, handler, workspace, task := taskCommentHandlerFixture(t)
	oldCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "member", true }
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })

	for _, body := range []string{
		`{"workspace_id":"` + workspace.ID + `","body":"   "}`,
		`{"workspace_id":"` + workspace.ID + `","body":"` + strings.Repeat("x", 2001) + `"}`,
	} {
		response := callTaskCommentHandler(t, handler.createTaskComment, http.MethodPost,
			"/@member@example.com/api/tasks/"+task.ID+"/comments", task.ID, "", body)
		if response.Code != http.StatusBadRequest {
			t.Errorf("invalid body status = %d, want 400; body=%s", response.Code, response.Body)
		}
	}
	for _, query := range []string{"limit=51", "cursor=not-a-cursor"} {
		response := callTaskCommentHandler(t, handler.listTaskComments, http.MethodGet,
			"/@member@example.com/api/tasks/"+task.ID+"/comments?workspace_id="+url.QueryEscape(workspace.ID)+"&"+query,
			task.ID, "", "")
		if response.Code != http.StatusBadRequest {
			t.Errorf("invalid pagination %q status = %d, want 400; body=%s", query, response.Code, response.Body)
		}
	}

	rootResponse := callTaskCommentHandler(t, handler.createTaskComment, http.MethodPost,
		"/@member@example.com/api/tasks/"+task.ID+"/comments",
		task.ID, "", `{"workspace_id":"`+workspace.ID+`","body":"root"}`)
	root := decodeTaskCommentResponse(t, rootResponse)
	replyResponse := callTaskCommentHandler(t, handler.createTaskComment, http.MethodPost,
		"/@member@example.com/api/tasks/"+task.ID+"/comments",
		task.ID, "", `{"workspace_id":"`+workspace.ID+`","body":"reply","parent_comment_id":"`+root.ID+`"}`)
	reply := decodeTaskCommentResponse(t, replyResponse)
	tooDeep := callTaskCommentHandler(t, handler.createTaskComment, http.MethodPost,
		"/@member@example.com/api/tasks/"+task.ID+"/comments",
		task.ID, "", `{"workspace_id":"`+workspace.ID+`","body":"bad depth","parent_comment_id":"`+reply.ID+`"}`)
	if tooDeep.Code != http.StatusBadRequest {
		t.Fatalf("reply-to-reply parent status = %d, want 400", tooDeep.Code)
	}

	doneTask, err := service.CreateTaskInWorkspace("owner", workspace.ID, "Done task", "", TaskStatusDone, nil)
	if err != nil {
		t.Fatal(err)
	}
	archivedCommentResponse := callTaskCommentHandler(t, handler.createTaskComment, http.MethodPost,
		"/@member@example.com/api/tasks/"+doneTask.ID+"/comments",
		doneTask.ID, "", `{"workspace_id":"`+workspace.ID+`","body":"visible after archive"}`)
	if archivedCommentResponse.Code != http.StatusCreated {
		t.Fatalf("create comment before archive status = %d, body=%s", archivedCommentResponse.Code, archivedCommentResponse.Body)
	}
	if _, err := service.ArchiveTaskByID("owner", doneTask.ID); err != nil {
		t.Fatal(err)
	}
	archivedRead := callTaskCommentHandler(t, handler.listTaskComments, http.MethodGet,
		"/@member@example.com/api/tasks/"+doneTask.ID+"/comments?workspace_id="+url.QueryEscape(workspace.ID),
		doneTask.ID, "", "")
	if archivedRead.Code != http.StatusOK {
		t.Fatalf("read comments on archived task status = %d, body=%s", archivedRead.Code, archivedRead.Body)
	}
	var archivedThreads TaskCommentThreadsResponse
	if err := json.Unmarshal(archivedRead.Body.Bytes(), &archivedThreads); err != nil {
		t.Fatal(err)
	}
	if len(archivedThreads.Comments) != 1 || archivedThreads.Comments[0].Body != "visible after archive" {
		t.Fatalf("archived task comments = %+v, want readable existing comment", archivedThreads.Comments)
	}
	archivedCreate := callTaskCommentHandler(t, handler.createTaskComment, http.MethodPost,
		"/@member@example.com/api/tasks/"+doneTask.ID+"/comments",
		doneTask.ID, "", `{"workspace_id":"`+workspace.ID+`","body":"too late"}`)
	if archivedCreate.Code != http.StatusConflict {
		t.Fatalf("create on archived task status = %d, want 409", archivedCreate.Code)
	}
}

func taskCommentHandlerFixture(
	t *testing.T,
) (*Service, *Handler, *workspaces.Workspace, *Task) {
	t.Helper()
	db, service := testServiceWithUsers(t,
		UserRef{ID: "owner", Email: "owner@example.com"},
		UserRef{ID: "member", Email: "member@example.com"},
		UserRef{ID: "outsider", Email: "outsider@example.com"},
	)
	workspaceService := workspaces.NewService(workspaces.NewRepository(db))
	workspace, err := workspaceService.CreateWorkspace("owner", "Comment workspace")
	if err != nil {
		t.Fatal(err)
	}
	joinWorkspace(t, workspaceService, "owner", workspace.ID, "member@example.com", "member")
	task, err := service.CreateTaskInWorkspace("owner", workspace.ID, "Task", "", TaskStatusTodo, nil)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(service)
	handler.lookupUser = func(email string) (string, bool) {
		switch email {
		case "owner@example.com":
			return "owner", true
		case "member@example.com":
			return "member", true
		case "outsider@example.com":
			return "outsider", true
		default:
			return "", false
		}
	}
	return service, handler, workspace, task
}

func callTaskCommentHandler(
	t *testing.T,
	handler http.HandlerFunc,
	method, target, taskID, commentID, body string,
) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	request.SetPathValue("username", "@member@example.com")
	if strings.Contains(target, "@owner@example.com") {
		request.SetPathValue("username", "@owner@example.com")
	}
	if strings.Contains(target, "@outsider@example.com") {
		request.SetPathValue("username", "@outsider@example.com")
	}
	request.SetPathValue("task_id", taskID)
	request.SetPathValue("comment_id", commentID)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func decodeTaskCommentResponse(t *testing.T, response *httptest.ResponseRecorder) TaskComment {
	t.Helper()
	var result struct {
		Comment TaskComment `json:"comment"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode comment response: %v; body=%s", err, response.Body)
	}
	return result.Comment
}
