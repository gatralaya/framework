package tasks

import (
	"errors"
	"testing"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
)

func TestTaskCommentRepositoryCreatesRootRepliesAndProtectsThreadDepth(t *testing.T) {
	repo := NewRepository(testDB(t))
	root := taskComment("comment-root", "workspace-a", "task-a", "author-a", nil, nil, "2026-12-11T09:00:00Z")
	if err := repo.CreateTaskComment(&root); err != nil {
		t.Fatalf("buat root: %v", err)
	}
	reply := taskComment("comment-reply", "workspace-a", "task-a", "author-b", &root.ID, &root.ID, "2026-12-11T09:01:00Z")
	if err := repo.CreateTaskComment(&reply); err != nil {
		t.Fatalf("buat balasan root: %v", err)
	}
	nestedReply := taskComment("comment-nested-reply", "workspace-a", "task-a", "author-c", &root.ID, &reply.ID, "2026-12-11T09:02:00Z")
	if err := repo.CreateTaskComment(&nestedReply); err != nil {
		t.Fatalf("membalas balasan pada thread root: %v", err)
	}

	invalidDepth := taskComment("comment-depth-three", "workspace-a", "task-a", "author-d", &reply.ID, &reply.ID, "2026-12-11T09:03:00Z")
	if err := repo.CreateTaskComment(&invalidDepth); !errors.Is(err, ErrTaskCommentInvalidParent) {
		t.Fatalf("parent balasan harus ditolak: %v", err)
	}
	invalidThread := taskComment("comment-wrong-thread", "workspace-a", "task-a", "author-d", &root.ID, nil, "2026-12-11T09:04:00Z")
	otherRoot := taskComment("comment-other-root", "workspace-a", "task-a", "author-e", nil, nil, "2026-12-11T09:05:00Z")
	if err := repo.CreateTaskComment(&otherRoot); err != nil {
		t.Fatalf("buat root lain: %v", err)
	}
	invalidThread.ReplyToCommentID = &otherRoot.ID
	if err := repo.CreateTaskComment(&invalidThread); !errors.Is(err, ErrTaskCommentInvalidReply) {
		t.Fatalf("target balasan beda thread harus ditolak: %v", err)
	}

	threads, err := repo.ListTaskCommentThreads("workspace-a", "task-a")
	if err != nil {
		t.Fatalf("daftar thread: %v", err)
	}
	if len(threads) != 2 || threads[0].ID != root.ID ||
		threads[0].ReplyCount != 2 || len(threads[0].Replies) != 2 ||
		threads[0].Replies[0].ID != reply.ID || threads[0].Replies[1].ID != nestedReply.ID {
		t.Fatalf("struktur thread salah: %+v", threads)
	}

	updated, err := repo.UpdateTaskComment(reply.ID, "workspace-a", "task-a", "isi diperbarui", "2026-12-11T10:00:00Z")
	if err != nil {
		t.Fatalf("ubah komentar: %v", err)
	}
	if updated.Body != "isi diperbarui" || updated.CommentedAt != reply.CommentedAt ||
		updated.EditedAt == nil || *updated.EditedAt != "2026-12-11T10:00:00Z" ||
		updated.ParentCommentID == nil || *updated.ParentCommentID != root.ID {
		t.Fatalf("perubahan mengubah data immutable atau tidak tercatat: %+v", updated)
	}
	if err := repo.DeleteTaskComment(root.ID, "workspace-a", "task-a"); !errors.Is(err, ErrTaskCommentHasReplies) {
		t.Fatalf("root dengan balasan harus ditolak untuk dihapus: %v", err)
	}
	for _, id := range []string{nestedReply.ID, reply.ID, root.ID} {
		if err := repo.DeleteTaskComment(id, "workspace-a", "task-a"); err != nil {
			t.Fatalf("hapus %s: %v", id, err)
		}
	}
}

func TestTaskCommentRepositoryIsolatesWorkspaceAndTaskRelationships(t *testing.T) {
	repo := NewRepository(testDB(t))
	root := taskComment("root-workspace-a", "workspace-a", "task-a", "author-a", nil, nil, "2026-12-11T09:00:00Z")
	otherWorkspace := taskComment("root-workspace-b", "workspace-b", "task-a", "author-b", nil, nil, "2026-12-11T09:01:00Z")
	otherTask := taskComment("root-task-b", "workspace-a", "task-b", "author-c", nil, nil, "2026-12-11T09:02:00Z")
	for _, comment := range []*TaskComment{&root, &otherWorkspace, &otherTask} {
		if err := repo.CreateTaskComment(comment); err != nil {
			t.Fatalf("buat komentar %s: %v", comment.ID, err)
		}
	}

	for _, invalid := range []struct {
		name        string
		id          string
		workspaceID string
		taskID      string
		parentID    string
		replyToID   *string
	}{
		{name: "parent workspace lain", id: "reply-wrong-workspace", workspaceID: "workspace-a", taskID: "task-a", parentID: otherWorkspace.ID},
		{name: "parent task lain", id: "reply-wrong-task", workspaceID: "workspace-a", taskID: "task-a", parentID: otherTask.ID},
		{name: "target task lain", id: "reply-target-wrong-task", workspaceID: "workspace-a", taskID: "task-a", parentID: root.ID, replyToID: &otherTask.ID},
	} {
		reply := taskComment(invalid.id, invalid.workspaceID, invalid.taskID, "author-d", &invalid.parentID, invalid.replyToID, "2026-12-11T09:03:00Z")
		if err := repo.CreateTaskComment(&reply); err == nil {
			t.Errorf("%s seharusnya ditolak", invalid.name)
		}
	}
	if _, err := repo.GetTaskComment(root.ID, "workspace-b", "task-a"); !errors.Is(err, ErrTaskCommentNotFound) {
		t.Fatalf("komentar di luar workspace bocor: %v", err)
	}
	if _, err := repo.GetTaskComment(root.ID, "workspace-a", "task-b"); !errors.Is(err, ErrTaskCommentNotFound) {
		t.Fatalf("komentar di luar task bocor: %v", err)
	}
	for _, scope := range []struct {
		workspaceID string
		taskID      string
		wantID      string
	}{
		{workspaceID: "workspace-a", taskID: "task-a", wantID: root.ID},
		{workspaceID: "workspace-b", taskID: "task-a", wantID: otherWorkspace.ID},
		{workspaceID: "workspace-a", taskID: "task-b", wantID: otherTask.ID},
	} {
		comments, err := repo.ListTaskComments(scope.workspaceID, scope.taskID)
		if err != nil {
			t.Fatalf("daftar komentar %s/%s: %v", scope.workspaceID, scope.taskID, err)
		}
		if len(comments) != 1 || comments[0].ID != scope.wantID {
			t.Errorf("komentar %s/%s = %+v; ingin hanya %s", scope.workspaceID, scope.taskID, comments, scope.wantID)
		}
	}
	if err := repo.DeleteTaskComment(root.ID, "workspace-b", "task-a"); !errors.Is(err, ErrTaskCommentNotFound) {
		t.Fatalf("penghapusan lintas workspace seharusnya not found: %v", err)
	}
	if _, err := repo.UpdateTaskComment(root.ID, "workspace-a", "task-b", "bocor", "2026-12-11T10:00:00Z"); !errors.Is(err, ErrTaskCommentNotFound) {
		t.Fatalf("perubahan lintas task seharusnya not found: %v", err)
	}
}

func TestTaskCommentsCollectionSchemaAndIndexes(t *testing.T) {
	db := testDB(t)
	schema, err := collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())).CollectionSchema(t.Context(), taskCommentsCollection)
	if err != nil {
		t.Fatalf("baca skema komentar: %v", err)
	}
	fieldIndexes := map[string]bool{}
	for _, field := range schema.Fields {
		fieldIndexes[field.Key] = field.Indexed
	}
	for _, key := range []string{"workspace_id", "task_id", "author_id", "parent_comment_id", "commented_at"} {
		if !fieldIndexes[key] {
			t.Errorf("field %s harus terindeks", key)
		}
	}
	wantIndexes := [][]string{
		{"workspace_id", "task_id", "commented_at"},
		{"workspace_id", "task_id", "parent_comment_id", "commented_at"},
		{"workspace_id", "author_id", "commented_at"},
	}
	for _, want := range wantIndexes {
		found := false
		for _, got := range schema.Indexes {
			if equalStrings(got.Fields, want) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("indeks %v tidak ditemukan: %v", want, schema.Indexes)
		}
	}
}

func taskComment(
	id, workspaceID, taskID, authorID string,
	parentID, replyToID *string,
	commentedAt string,
) TaskComment {
	return TaskComment{
		ID:               id,
		WorkspaceID:      workspaceID,
		TaskID:           taskID,
		AuthorID:         authorID,
		ParentCommentID:  parentID,
		ReplyToCommentID: replyToID,
		Body:             "Isi komentar",
		CommentedAt:      commentedAt,
	}
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}
