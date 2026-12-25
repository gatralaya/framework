// Package tasks — lapisan penyimpanan collection store untuk Tasks.
package tasks

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	appid "github.com/gatralaya/framework/internal/framework/id"
	"github.com/gatralaya/framework/internal/modules/workspaces"
)

const (
	taskItemsCollection                    = "task_items"
	taskGroupsCollection                   = "task_groups_v2"
	taskSettingsCollection                 = "task_settings_v2"
	taskCommentsCollection                 = "task_comments"
	taskMigrationsCollection               = "task_migrations"
	taskStatusOutboxCollection             = "task_status_outbox"
	taskStatusProcessedCollection          = "task_status_processed"
	taskStatusTaskStateCollection          = "task_status_task_state"
	taskStatusDailyCollection              = "task_status_daily"
	taskStatusProjectionCollection         = "task_status_projection"
	taskSprintBurndownOutboxCollection     = "task_sprint_burndown_outbox"
	taskSprintBurndownProcessedCollection  = "task_sprint_burndown_processed"
	taskSprintBurndownTaskStateCollection  = "task_sprint_burndown_state"
	taskSprintBurndownDailyCollection      = "task_sprint_burndown_daily"
	taskSprintBurndownProjectionCollection = "task_sprint_burndown_projection"
	taskSprintBurndownInitCollection       = "task_sprint_burndown_init"
	starterTaskTombstonesCollection        = "starter_task_tombstones"
	taskJSONContentType                    = "application/json"
)

var (
	ErrTaskCommentNotFound      = errors.New("task comment not found")
	ErrTaskCommentInvalidParent = errors.New("task comment parent must be a root in the same task and workspace")
	ErrTaskCommentInvalidReply  = errors.New("task comment reply target must be in the same thread")
	ErrTaskCommentHasReplies    = errors.New("task comment cannot be deleted while replies exist")
)

var taskCollectionSpecs = []collectionstore.CollectionSpec{
	{
		Name:      starterTaskTombstonesCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "task_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "deleted_at", Type: collectionstore.FieldText, Required: true},
		},
		Indexes: []collectionstore.IndexSpec{
			{Fields: []string{"workspace_id", "task_id"}},
		},
	},
	{
		Name:      taskItemsCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "owner_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "created_by_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "title", Type: collectionstore.FieldText, Required: true},
			{Key: "details", Type: collectionstore.FieldText, Required: true},
			{Key: "status", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "position", Type: collectionstore.FieldInteger, Required: true, Indexed: true},
			{Key: "assignee_id", Type: collectionstore.FieldText, Indexed: true},
			{Key: "assigned_by_id", Type: collectionstore.FieldText, Indexed: true},
			{Key: "assigned_at", Type: collectionstore.FieldText},
			{Key: "started_at", Type: collectionstore.FieldText},
			{Key: "due_date", Type: collectionstore.FieldText},
			{Key: "completed_at", Type: collectionstore.FieldText, Indexed: true},
			{Key: "archived_at", Type: collectionstore.FieldText},
			{Key: "is_archived", Type: collectionstore.FieldBoolean, Required: true, Indexed: true},
			{Key: "created_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "updated_at", Type: collectionstore.FieldText, Required: true},
			{Key: "parent_task_id", Type: collectionstore.FieldText, Indexed: true},
			{Key: "sprint_id", Type: collectionstore.FieldText, Indexed: true},
			{Key: "synthetic_starter_activity", Type: collectionstore.FieldBoolean},
		},
		Indexes: []collectionstore.IndexSpec{
			{Fields: []string{"workspace_id", "status", "is_archived"}},
			{Fields: []string{"workspace_id", "assignee_id"}},
			{Fields: []string{"workspace_id", "parent_task_id"}},
		},
	},
	{
		Name:      taskGroupsCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "owner_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "name", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "position", Type: collectionstore.FieldInteger, Required: true, Indexed: true},
			{Key: "is_done", Type: collectionstore.FieldBoolean, Required: true},
			{Key: "is_default", Type: collectionstore.FieldBoolean, Required: true},
			{Key: "created_at", Type: collectionstore.FieldText, Required: true},
			{Key: "updated_at", Type: collectionstore.FieldText, Required: true},
		},
		Indexes: []collectionstore.IndexSpec{
			{Fields: []string{"workspace_id", "name"}},
		},
	},
	{
		Name:      taskSettingsCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "archive_after_days", Type: collectionstore.FieldInteger, Required: true},
			{Key: "updated_at", Type: collectionstore.FieldText, Required: true},
		},
	},
	{
		Name:      taskCommentsCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "task_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "author_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "parent_comment_id", Type: collectionstore.FieldText, Indexed: true},
			{Key: "reply_to_comment_id", Type: collectionstore.FieldText},
			{Key: "commented_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "edited_at", Type: collectionstore.FieldText},
			{Key: "body", Type: collectionstore.FieldText, Required: true},
		},
		Indexes: []collectionstore.IndexSpec{
			{Fields: []string{"workspace_id", "task_id", "commented_at"}},
			{Fields: []string{"workspace_id", "task_id", "parent_comment_id", "commented_at"}},
			{Fields: []string{"workspace_id", "author_id", "commented_at"}},
		},
	},
	{
		Name:      taskMigrationsCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "applied_at", Type: collectionstore.FieldText, Required: true},
		},
	},
	{
		Name:      taskStatusOutboxCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "task_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "before_status", Type: collectionstore.FieldText, Required: true},
			{Key: "after_status", Type: collectionstore.FieldText, Required: true},
			{Key: "before_is_done", Type: collectionstore.FieldBoolean, Required: true},
			{Key: "after_is_done", Type: collectionstore.FieldBoolean, Required: true},
			{Key: "changed_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "processed_at", Type: collectionstore.FieldText},
			{Key: "synthetic_starter_activity", Type: collectionstore.FieldBoolean},
		},
		Indexes: []collectionstore.IndexSpec{
			{Fields: []string{"workspace_id", "changed_at"}},
			{Fields: []string{"workspace_id", "task_id", "changed_at"}},
		},
	},
	{
		Name:      taskStatusProcessedCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "task_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "changed_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "processed_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "synthetic_starter_activity", Type: collectionstore.FieldBoolean},
		},
		Indexes: []collectionstore.IndexSpec{
			{Fields: []string{"workspace_id", "changed_at"}},
		},
	},
	{
		Name:      taskStatusTaskStateCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "task_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "first_started_at", Type: collectionstore.FieldText, Indexed: true},
			{Key: "first_completed_at", Type: collectionstore.FieldText, Indexed: true},
			{Key: "updated_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "synthetic_starter_activity", Type: collectionstore.FieldBoolean},
		},
		Indexes: []collectionstore.IndexSpec{
			{Fields: []string{"workspace_id", "first_completed_at"}},
			{Fields: []string{"workspace_id", "task_id"}},
		},
	},
	{
		Name:      taskStatusDailyCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "bucket_date", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "throughput_count", Type: collectionstore.FieldInteger, Required: true},
			{Key: "updated_at", Type: collectionstore.FieldText, Required: true},
		},
		Indexes: []collectionstore.IndexSpec{
			{Fields: []string{"workspace_id", "bucket_date"}, Unique: true},
		},
	},
	{
		Name:      taskStatusProjectionCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "last_event_changed_at", Type: collectionstore.FieldText, Required: true},
			{Key: "last_processed_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "last_updated_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
		},
	},
	{
		Name:      taskSprintBurndownOutboxCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "task_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "changed_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "sort_key", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "processed", Type: collectionstore.FieldBoolean, Required: true, Indexed: true},
			{Key: "processed_at", Type: collectionstore.FieldText, Indexed: true},
			{Key: "synthetic_starter_activity", Type: collectionstore.FieldBoolean},
		},
		Indexes: []collectionstore.IndexSpec{
			{Fields: []string{"processed", "sort_key"}},
			{Fields: []string{"workspace_id", "task_id", "changed_at"}},
		},
	},
	{
		Name:      taskSprintBurndownProcessedCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "task_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "changed_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "processed_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "synthetic_starter_activity", Type: collectionstore.FieldBoolean},
		},
		Indexes: []collectionstore.IndexSpec{
			{Fields: []string{"workspace_id", "task_id", "changed_at"}},
		},
	},
	{
		Name:      taskSprintBurndownTaskStateCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "task_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "sprint_id", Type: collectionstore.FieldText, Indexed: true},
			{Key: "is_done", Type: collectionstore.FieldBoolean, Required: true},
			{Key: "synthetic_starter_activity", Type: collectionstore.FieldBoolean},
			{Key: "last_changed_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
		},
		Indexes: []collectionstore.IndexSpec{
			{Fields: []string{"workspace_id", "task_id"}, Unique: true},
		},
	},
	{
		Name:      taskSprintBurndownDailyCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "sprint_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "bucket_date", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "total_scope", Type: collectionstore.FieldInteger, Required: true},
			{Key: "completed", Type: collectionstore.FieldInteger, Required: true},
			{Key: "synthetic_total_scope", Type: collectionstore.FieldInteger},
			{Key: "synthetic_completed", Type: collectionstore.FieldInteger},
			{Key: "synthetic_event_count", Type: collectionstore.FieldInteger},
			{Key: "task_state_available", Type: collectionstore.FieldBoolean},
			{Key: "scope_additions", Type: collectionstore.FieldInteger},
			{Key: "scope_removals", Type: collectionstore.FieldInteger},
			{Key: "updated_at", Type: collectionstore.FieldText, Required: true},
		},
		Indexes: []collectionstore.IndexSpec{
			{Fields: []string{"workspace_id", "sprint_id", "bucket_date"}, Unique: true},
		},
	},
	{
		Name:      taskSprintBurndownProjectionCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "sprint_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "history_available_from", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "last_event_changed_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "last_processed_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "last_updated_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
		},
		Indexes: []collectionstore.IndexSpec{
			{Fields: []string{"workspace_id", "sprint_id"}, Unique: true},
		},
	},
	{
		Name:      taskSprintBurndownInitCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "initialized_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
		},
	},
}

// Repository mengakses task, komentar, group, dan settings melalui collection store.
type Repository struct {
	db        *sql.DB
	store     *collectionstore.Store
	userDB    *sql.DB
	userStore *collectionstore.Store
}

// NewRepository membuat repository Tasks untuk satu tenant.
func NewRepository(db *sql.DB) *Repository {
	key := defaultTenantEncryptionKey()
	return &Repository{
		db:        db,
		store:     collectionstore.New(db, collectionstore.WithEncryptionKey(key)),
		userDB:    db,
		userStore: collectionstore.New(db, collectionstore.WithEncryptionKey(key)),
	}
}

func defaultTenantEncryptionKey() []byte {
	if value := os.Getenv("GATRA_USER_DB_MASTER_KEY"); value != "" {
		if key, err := base64.StdEncoding.DecodeString(value); err == nil && len(key) > 0 {
			return key
		}
	}
	return []byte("gatra-dev-tenant-key")
}

// WithUserDB mengatur collection users untuk memperkaya response Tasks.
func (r *Repository) WithUserDB(db *sql.DB) *Repository {
	if db != nil {
		r.userDB = db
		r.userStore = collectionstore.New(db)
	}
	return r
}

// WithStore menetapkan collection store yang dipakai repository, termasuk kunci
// enkripsi pengguna dari TenantHandle.Store.
func (r *Repository) WithStore(store *collectionstore.Store) *Repository {
	if store != nil {
		r.store = store
	}
	return r
}

// taskCollectionsMu menyerialisasi seluruh migrasi skema Tasks pada satu proses.
// Operasi DDL collection store (CREATE TABLE/ALTER TABLE) tidak punya retry busy.
var taskCollectionsMu sync.Mutex

// EnsureCollections memastikan collections workspace dan Tasks tersedia.
func (r *Repository) EnsureCollections() error {
	taskCollectionsMu.Lock()
	defer taskCollectionsMu.Unlock()

	ctx := context.Background()
	if err := retryTaskSchemaChange(ctx, func() error {
		return workspaces.NewRepository(r.db).EnsureCollections()
	}); err != nil {
		return err
	}
	for _, spec := range taskCollectionSpecs {
		if spec.Name == taskItemsCollection {
			if err := r.ensureTaskScheduleFields(ctx); err != nil {
				return err
			}
			if err := r.ensureTaskParentField(ctx); err != nil {
				return err
			}
			if err := r.ensureTaskSprintField(ctx); err != nil {
				return err
			}
		}
		current := spec
		if err := retryTaskSchemaChange(ctx, func() error {
			_, err := r.store.EnsureCollection(ctx, current)
			return err
		}); err != nil {
			return fmt.Errorf("ensure collection %s: %w", current.Name, err)
		}
	}
	if err := r.migrateUnassignedTasksToTodo(ctx); err != nil {
		return err
	}
	return r.initializeSprintBurndownHistory(ctx)
}

func (r *Repository) migrateUnassignedTasksToTodo(ctx context.Context) error {
	const migrationID = "unassigned_tasks_to_todo_v1"
	return r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		if _, err := tx.Get(ctx, taskMigrationsCollection, migrationID); err == nil {
			return nil
		} else if !errors.Is(err, collectionstore.ErrDocumentFound) {
			return err
		}

		records, err := searchAllTx(ctx, tx, taskItemsCollection, nil)
		if err != nil && !errors.Is(err, collectionstore.ErrCollectionFound) {
			return err
		}
		now := Now()
		for i := range records {
			task, err := decodeTask(&records[i])
			if err != nil {
				return err
			}
			if task.ArchivedAt != nil || task.SprintID != nil || task.Status == TaskStatusTodo {
				continue
			}
			if err := moveTaskTx(ctx, tx, task, TaskStatusTodo, nil, Now(), false, false); err != nil {
				return err
			}
			task.CompletedAt = nil
			task.UpdatedAt = now
			if err := updateTaskTx(ctx, tx, task); err != nil {
				return err
			}
		}

		payload, err := json.Marshal(map[string]string{"migration": migrationID})
		if err != nil {
			return err
		}
		_, err = tx.Insert(ctx, taskMigrationsCollection, collectionstore.Document{
			ID:          migrationID,
			Payload:     payload,
			ContentType: taskJSONContentType,
			Metadata:    map[string]any{"applied_at": now},
		})
		return err
	})
}

// CreateTaskComment inserts a root comment or a reply after validating its thread.
func (r *Repository) CreateTaskComment(comment *TaskComment) error {
	if comment == nil {
		return ErrTaskCommentInvalidParent
	}
	comment.ParentCommentID = nonEmptyStringPointer(comment.ParentCommentID)
	comment.ReplyToCommentID = nonEmptyStringPointer(comment.ReplyToCommentID)
	if comment.ParentCommentID == nil && comment.ReplyToCommentID != nil {
		return ErrTaskCommentInvalidReply
	}
	ctx := context.Background()
	return r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		task, err := getTaskTx(ctx, tx, comment.TaskID)
		if err != nil {
			return err
		}
		if task != nil && task.ArchivedAt != nil {
			return ErrTaskCommentsArchived
		}
		var parent *TaskComment
		if comment.ParentCommentID != nil {
			parentComment, err := getTaskCommentTx(ctx, tx, *comment.ParentCommentID)
			if err != nil {
				return err
			}
			if parentComment == nil ||
				parentComment.WorkspaceID != comment.WorkspaceID ||
				parentComment.TaskID != comment.TaskID ||
				parentComment.ParentCommentID != nil {
				return ErrTaskCommentInvalidParent
			}
			parent = parentComment
		}
		if comment.ReplyToCommentID != nil {
			target, err := getTaskCommentTx(ctx, tx, *comment.ReplyToCommentID)
			if err != nil {
				return err
			}
			if target == nil ||
				target.ID == comment.ID ||
				target.WorkspaceID != comment.WorkspaceID ||
				target.TaskID != comment.TaskID {
				return ErrTaskCommentInvalidReply
			}
			targetRootID := target.ID
			if target.ParentCommentID != nil {
				targetRootID = *target.ParentCommentID
			}
			if parent == nil || targetRootID != parent.ID {
				return ErrTaskCommentInvalidReply
			}
		}
		return insertTaskComment(ctx, tx, comment)
	})
}

// GetTaskComment returns a comment only when it belongs to the requested task scope.
func (r *Repository) GetTaskComment(id, workspaceID, taskID string) (*TaskComment, error) {
	record, err := r.store.Get(context.Background(), taskCommentsCollection, id)
	if errors.Is(err, collectionstore.ErrDocumentFound) {
		return nil, ErrTaskCommentNotFound
	}
	if err != nil {
		return nil, err
	}
	comment, err := decodeTaskComment(record)
	if err != nil {
		return nil, err
	}
	if comment.WorkspaceID != workspaceID || comment.TaskID != taskID {
		return nil, ErrTaskCommentNotFound
	}
	return comment, nil
}

// ListTaskComments lists comments for one task in chronological order.
func (r *Repository) ListTaskComments(workspaceID, taskID string) ([]TaskComment, error) {
	ctx := context.Background()
	records, err := searchTaskComments(ctx, r.store, []collectionstore.Filter{
		{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
		{Field: "task_id", Op: collectionstore.OpEqual, Value: taskID},
	})
	if err != nil {
		return nil, err
	}
	comments := make([]TaskComment, 0, len(records))
	for i := range records {
		comment, err := decodeTaskComment(&records[i])
		if err != nil {
			return nil, err
		}
		comments = append(comments, *comment)
	}
	return comments, nil
}

// ListTaskCommentThreads returns ordered roots with their replies and counts.
func (r *Repository) ListTaskCommentThreads(workspaceID, taskID string) ([]TaskCommentThread, error) {
	comments, err := r.ListTaskComments(workspaceID, taskID)
	if err != nil {
		return nil, err
	}
	return taskCommentThreads(comments)
}

// ListTaskCommentThreadsPage returns a bounded page of chronological root threads.
func (r *Repository) ListTaskCommentThreadsPage(
	workspaceID, taskID, cursor string, limit int,
) ([]TaskCommentThread, string, error) {
	ctx := context.Background()
	var roots collectionstore.SearchResult
	err := r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		var err error
		roots, err = tx.Search(ctx, taskCommentsCollection, collectionstore.SearchOptions{
			Filters: []collectionstore.Filter{
				{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
				{Field: "task_id", Op: collectionstore.OpEqual, Value: taskID},
				{Field: "parent_comment_id", Op: collectionstore.OpEqual, Value: ""},
			},
			SortBy: "commented_at",
			Limit:  limit + 1,
			Cursor: cursor,
		})
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, "", err
	}
	nextCursor := ""
	if len(roots.Documents) > limit {
		offset, _ := strconv.Atoi(cursor)
		nextCursor = strconv.Itoa(offset + limit)
		roots.Documents = roots.Documents[:limit]
	}

	threads := make([]TaskCommentThread, 0, len(roots.Documents))
	for i := range roots.Documents {
		root, err := decodeTaskComment(&roots.Documents[i])
		if err != nil {
			return nil, "", err
		}
		replies, err := searchTaskComments(ctx, r.store, []collectionstore.Filter{
			{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
			{Field: "task_id", Op: collectionstore.OpEqual, Value: taskID},
			{Field: "parent_comment_id", Op: collectionstore.OpEqual, Value: root.ID},
		})
		if err != nil {
			return nil, "", err
		}
		thread := TaskCommentThread{TaskComment: *root, ReplyCount: len(replies), Replies: []TaskComment{}}
		for i := 0; i < len(replies) && i < maxTaskCommentRepliesPerThread; i++ {
			reply, err := decodeTaskComment(&replies[i])
			if err != nil {
				return nil, "", err
			}
			thread.Replies = append(thread.Replies, *reply)
		}
		thread.HasMoreReplies = len(replies) > len(thread.Replies)
		threads = append(threads, thread)
	}
	return threads, nextCursor, nil
}

const maxTaskCommentRepliesPerThread = 50

func taskCommentThreads(comments []TaskComment) ([]TaskCommentThread, error) {
	threads := make([]TaskCommentThread, 0, len(comments))
	threadIndexes := make(map[string]int, len(comments))
	for _, comment := range comments {
		if comment.ParentCommentID != nil {
			continue
		}
		threadIndexes[comment.ID] = len(threads)
		threads = append(threads, TaskCommentThread{
			TaskComment: comment,
			Replies:     []TaskComment{},
		})
	}
	for _, comment := range comments {
		if comment.ParentCommentID == nil {
			continue
		}
		index, ok := threadIndexes[*comment.ParentCommentID]
		if !ok {
			return nil, ErrTaskCommentInvalidParent
		}
		threads[index].Replies = append(threads[index].Replies, comment)
		threads[index].ReplyCount++
	}
	return threads, nil
}

// UpdateTaskComment changes only a comment's body and edit timestamp.
func (r *Repository) UpdateTaskComment(id, workspaceID, taskID, body, editedAt string) (*TaskComment, error) {
	ctx := context.Background()
	var updated *TaskComment
	err := r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		comment, err := getTaskCommentTx(ctx, tx, id)
		if err != nil {
			return err
		}
		if comment == nil || comment.WorkspaceID != workspaceID || comment.TaskID != taskID {
			return ErrTaskCommentNotFound
		}
		comment.Body = body
		comment.EditedAt = &editedAt
		if err := updateTaskCommentTx(ctx, tx, comment); err != nil {
			return err
		}
		updated = comment
		return nil
	})
	return updated, err
}

// DeleteTaskComment deletes a comment in its task scope, rejecting roots with replies.
func (r *Repository) DeleteTaskComment(id, workspaceID, taskID string) error {
	ctx := context.Background()
	return r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		comment, err := getTaskCommentTx(ctx, tx, id)
		if err != nil {
			return err
		}
		if comment == nil || comment.WorkspaceID != workspaceID || comment.TaskID != taskID {
			return ErrTaskCommentNotFound
		}
		if comment.ParentCommentID == nil {
			replies, err := searchAllTx(ctx, tx, taskCommentsCollection, []collectionstore.Filter{
				{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
				{Field: "task_id", Op: collectionstore.OpEqual, Value: taskID},
				{Field: "parent_comment_id", Op: collectionstore.OpEqual, Value: id},
			})
			if err != nil {
				return err
			}
			if len(replies) != 0 {
				return ErrTaskCommentHasReplies
			}
		}
		return tx.Delete(ctx, taskCommentsCollection, id)
	})
}

func (r *Repository) ensureTaskScheduleFields(ctx context.Context) error {
	schema, err := r.store.CollectionSchema(ctx, taskItemsCollection)
	if errors.Is(err, collectionstore.ErrCollectionFound) {
		return nil
	}
	if err != nil {
		return err
	}
	fields := make(map[string]bool, len(schema.Fields))
	for _, field := range schema.Fields {
		fields[field.Key] = true
	}
	if fields["planned_end_at"] && !fields["due_date"] {
		if err := retryTaskSchemaChange(ctx, func() error {
			return r.store.RenameField(ctx, taskItemsCollection, "planned_end_at", "due_date")
		}); err != nil {
			return fmt.Errorf("rename task field planned_end_at to due_date: %w", err)
		}
		delete(fields, "planned_end_at")
		fields["due_date"] = true
	}
	for _, key := range []string{"started_at", "due_date"} {
		if fields[key] {
			continue
		}
		current := key
		if err := retryTaskSchemaChange(ctx, func() error {
			return r.store.AddField(ctx, taskItemsCollection, collectionstore.Field{
				Key:  current,
				Type: collectionstore.FieldText,
			})
		}); err != nil {
			return fmt.Errorf("add task field %s: %w", current, err)
		}
	}
	return nil
}

// ensureTaskSprintField menambahkan dan mengindeks field sprint pada collection task lama.
func (r *Repository) ensureTaskSprintField(ctx context.Context) error {
	schema, err := r.store.CollectionSchema(ctx, taskItemsCollection)
	if errors.Is(err, collectionstore.ErrCollectionFound) {
		return nil
	}
	if err != nil {
		return err
	}
	fields := make(map[string]bool, len(schema.Fields))
	indexed := make(map[string]bool, len(schema.Fields))
	for _, field := range schema.Fields {
		fields[field.Key] = true
		indexed[field.Key] = field.Indexed
	}
	if !fields["sprint_id"] {
		err = retryTaskSchemaChange(ctx, func() error {
			return r.store.AddField(ctx, taskItemsCollection, collectionstore.Field{
				Key:     "sprint_id",
				Type:    collectionstore.FieldText,
				Indexed: true,
			})
		})
		if err != nil {
			after, checkErr := r.store.CollectionSchema(ctx, taskItemsCollection)
			if checkErr != nil {
				return fmt.Errorf("add task field sprint_id: %w", err)
			}
			found := false
			for _, field := range after.Fields {
				if field.Key == "sprint_id" {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("add task field sprint_id: %w", err)
			}
		}
		return nil
	}
	if !indexed["sprint_id"] {
		return retryTaskSchemaChange(ctx, func() error {
			return r.store.SetFieldIndexed(ctx, taskItemsCollection, "sprint_id", true)
		})
	}
	return nil
}

type taskParentFieldState struct {
	collectionExists bool
	exists           bool
	indexed          bool
}

// ensureTaskParentField menambahkan field relasi ke collection lama secara idempoten.
func (r *Repository) ensureTaskParentField(ctx context.Context) error {
	state, err := r.taskParentFieldState(ctx)
	if err != nil || !state.collectionExists || (state.exists && state.indexed) {
		return err
	}
	if !state.exists {
		err = retryTaskSchemaChange(ctx, func() error {
			return r.store.AddField(ctx, taskItemsCollection, collectionstore.Field{
				Key:     "parent_task_id",
				Type:    collectionstore.FieldText,
				Indexed: true,
			})
		})
		if err != nil {
			// Proses lain dapat menang race setelah pemeriksaan skema pertama.
			after, checkErr := r.taskParentFieldState(ctx)
			if checkErr != nil || !after.exists {
				return fmt.Errorf("add task field parent_task_id: %w", err)
			}
		}
	}
	return r.ensureTaskParentIndexed(ctx)
}

// ensureTaskParentIndexed memastikan field hasil migrasi tetap terindeks.
func (r *Repository) ensureTaskParentIndexed(ctx context.Context) error {
	state, err := r.taskParentFieldState(ctx)
	if err != nil || !state.exists || state.indexed {
		return err
	}
	err = retryTaskSchemaChange(ctx, func() error {
		return r.store.SetFieldIndexed(ctx, taskItemsCollection, "parent_task_id", true)
	})
	if err != nil {
		after, checkErr := r.taskParentFieldState(ctx)
		if checkErr != nil || !after.indexed {
			return fmt.Errorf("index task field parent_task_id: %w", err)
		}
	}
	return nil
}

func (r *Repository) taskParentFieldState(ctx context.Context) (taskParentFieldState, error) {
	schema, err := r.store.CollectionSchema(ctx, taskItemsCollection)
	if errors.Is(err, collectionstore.ErrCollectionFound) {
		return taskParentFieldState{}, nil
	}
	if err != nil {
		return taskParentFieldState{}, err
	}
	for _, field := range schema.Fields {
		if field.Key == "parent_task_id" {
			return taskParentFieldState{collectionExists: true, exists: true, indexed: field.Indexed}, nil
		}
	}
	return taskParentFieldState{collectionExists: true}, nil
}

// retryTaskSchemaChange mengulang perubahan skema yang terkunci SQLite, mengikuti pola collection store.
func retryTaskSchemaChange(ctx context.Context, fn func() error) error {
	const attempts = 12
	var err error
	for attempt := 0; attempt < attempts; attempt++ {
		err = fn()
		if err == nil || !isTaskSchemaBusy(err) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt+1) * 20 * time.Millisecond):
		}
	}
	return err
}

func isTaskSchemaBusy(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "database is locked") ||
		strings.Contains(message, "database table is locked") ||
		strings.Contains(message, "sqlite_busy")
}

// SeedStarterTasks menambahkan task awal secara idempoten ke workspace personal.
func SeedStarterTasks(db *sql.DB, store *collectionstore.Store, ownerID, lang, now string, sprintIDs ...string) error {
	return seedStarterTasks(db, store, ownerID, lang, now, false, sprintIDs...)
}

// SeedStarterTasksWithStatusHistory seeds onboarding tasks and their status history.
func SeedStarterTasksWithStatusHistory(db *sql.DB, store *collectionstore.Store, ownerID, lang, now string, sprintIDs ...string) error {
	return seedStarterTasks(db, store, ownerID, lang, now, true, sprintIDs...)
}

func seedStarterTasks(
	db *sql.DB,
	store *collectionstore.Store,
	ownerID, lang, now string,
	withStatusHistory bool,
	sprintIDs ...string,
) error {
	if len(sprintIDs) == 0 || sprintIDs[0] == "" {
		return ErrSprintRequiredForStarterSeed
	}
	if store == nil {
		store = collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
	}
	repository := NewRepository(db).WithStore(store)
	if err := repository.EnsureCollections(); err != nil {
		return err
	}
	workspace, err := workspaces.NewRepository(db).WithStore(store).EnsurePersonalWorkspace(ownerID, now)
	if err != nil {
		return err
	}
	if err := repository.EnsureWorkspaceTaskGroups(workspace.ID, ownerID, now); err != nil {
		return err
	}
	titles := starterTaskTitles(lang)
	ctx := context.Background()
	return repository.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		activeTodo, err := tasksByGroupTx(ctx, tx, workspace.ID, TaskStatusTodo, false)
		if err != nil {
			return err
		}
		nextPosition := int64(0)
		for i := range activeTodo {
			if activeTodo[i].Position >= nextPosition {
				nextPosition = activeTodo[i].Position + 1
			}
		}

		for index, title := range titles {
			id := starterTaskID(ownerID, workspace.ID, index)
			existing, err := getTaskTx(ctx, tx, id)
			if err != nil {
				return err
			}
			sprintAssociation := starterSprintAssociation(index, sprintIDs)
			startedAt, dueDate := starterTaskDates(index, now)
			finalStatus, completedAt, archivedAt := starterTaskState(index, now)
			if existing != nil {
				if existing.OwnerID != ownerID || existing.WorkspaceID != workspace.ID ||
					existing.CreatedByID != ownerID {
					return fmt.Errorf("starter task %d does not match the expected seed", index+1)
				}
				continue
			}
			if _, err := tx.Get(ctx, starterTaskTombstonesCollection, id); err == nil {
				continue
			} else if !errors.Is(err, collectionstore.ErrDocumentFound) {
				return err
			}
			initialStatus := finalStatus
			createdAt := now
			seedArchivedAt := archivedAt
			if withStatusHistory && finalStatus == TaskStatusTodo &&
				starterSprintIndex(index) == 0 && startedAt != nil {
				createdAt = *startedAt
			}
			if withStatusHistory && finalStatus != TaskStatusTodo {
				demoStartedAt, _ := starterDemoTransitionTimes(index, now)
				startedAt = &demoStartedAt
				createdAt = demoStartedAt
				initialStatus = TaskStatusTodo
				completedAt = nil
				archivedAt = nil
			}
			task := &Task{
				ID:                       id,
				OwnerID:                  ownerID,
				WorkspaceID:              workspace.ID,
				CreatedByID:              ownerID,
				SyntheticStarterActivity: withStatusHistory,
				Title:                    title,
				Details:                  "",
				Status:                   initialStatus,
				Position:                 nextPosition,
				SprintID:                 sprintAssociation,
				StartedAt:                startedAt,
				DueDate:                  dueDate,
				CompletedAt:              completedAt,
				ArchivedAt:               archivedAt,
				CreatedAt:                createdAt,
				UpdatedAt:                now,
			}
			if err := insertTask(ctx, tx, task); err != nil {
				return err
			}
			if withStatusHistory && finalStatus != TaskStatusTodo {
				demoStartedAt, demoCompletedAt := starterDemoTransitionTimes(index, now)
				if err := moveTaskTx(ctx, tx, task, TaskStatusInProgress, nil, demoStartedAt, true, true); err != nil {
					return err
				}
				if err := updateTaskTx(ctx, tx, task); err != nil {
					return err
				}
				if finalStatus == TaskStatusDone {
					if err := moveTaskTx(ctx, tx, task, TaskStatusDone, nil, demoCompletedAt, true, true); err != nil {
						return err
					}
					task.CompletedAt = stringPointer(demoCompletedAt)
					task.ArchivedAt = seedArchivedAt
					task.UpdatedAt = now
					if err := updateTaskTx(ctx, tx, task); err != nil {
						return err
					}
				}
			}
			if finalStatus == TaskStatusTodo {
				nextPosition++
			}
		}

		for index := range titles {
			task, err := getTaskTx(ctx, tx, starterTaskID(ownerID, workspace.ID, index))
			if err != nil {
				return err
			}
			id := starterTaskID(ownerID, workspace.ID, index)
			if task == nil {
				if _, tombstoneErr := tx.Get(ctx, starterTaskTombstonesCollection, id); tombstoneErr == nil {
					continue
				} else if !errors.Is(tombstoneErr, collectionstore.ErrDocumentFound) {
					return tombstoneErr
				}
				return fmt.Errorf("starter task %d failed seed validation", index+1)
			}
			if task.WorkspaceID != workspace.ID {
				return fmt.Errorf("starter task %d failed seed validation", index+1)
			}
		}

		for parentIndex := 0; parentIndex < 4; parentIndex++ {
			parentID := starterTaskID(ownerID, workspace.ID, parentIndex)
			parent, err := getTaskTx(ctx, tx, parentID)
			if err != nil {
				return err
			}
			if parent == nil {
				continue
			}
			for subtaskIndex := 0; subtaskIndex < 2; subtaskIndex++ {
				subtaskID := starterSubtaskID(ownerID, workspace.ID, parentIndex, subtaskIndex)
				existing, err := getTaskTx(ctx, tx, subtaskID)
				if err != nil {
					return err
				}
				if existing != nil {
					continue
				}
				if _, err := tx.Get(ctx, starterTaskTombstonesCollection, subtaskID); err == nil {
					continue
				} else if !errors.Is(err, collectionstore.ErrDocumentFound) {
					return err
				}
				startedAt, dueDate := starterSubtaskDates(parentIndex, subtaskIndex, now)
				title := starterSubtaskTitle(lang, parentIndex, subtaskIndex)
				subtask := &Task{
					ID:                       subtaskID,
					OwnerID:                  ownerID,
					WorkspaceID:              workspace.ID,
					CreatedByID:              ownerID,
					SyntheticStarterActivity: withStatusHistory,
					Title:                    title,
					Details:                  "",
					Status:                   TaskStatusTodo,
					Position:                 nextPosition,
					SprintID:                 starterSprintAssociation(parentIndex, sprintIDs),
					StartedAt:                startedAt,
					DueDate:                  dueDate,
					CreatedAt:                *startedAt,
					UpdatedAt:                now,
					ParentTaskID:             parentID,
				}
				if err := insertTask(ctx, tx, subtask); err != nil {
					return err
				}
				nextPosition++
			}
		}
		return nil
	})
}

func starterTaskID(ownerID, workspaceID string, index int) string {
	sum := sha256.Sum256([]byte(ownerID + "\x00" + workspaceID + "\x00" + strconv.Itoa(index)))
	return "starter-" + hex.EncodeToString(sum[:])
}

func starterSubtaskID(ownerID, workspaceID string, parentIndex, subtaskIndex int) string {
	sum := sha256.Sum256([]byte(ownerID + "\x00" + workspaceID + "\x00subtask\x00" +
		strconv.Itoa(parentIndex) + "\x00" + strconv.Itoa(subtaskIndex)))
	return "starter-subtask-" + hex.EncodeToString(sum[:])
}

func starterTaskDates(index int, now string) (*string, *string) {
	base := time.Now().UTC()
	if parsed, err := time.Parse(time.RFC3339, now); err == nil {
		base = parsed.UTC()
	}
	offset := index
	if sprintIndex := starterSprintIndex(index); sprintIndex >= 0 {
		offset = (sprintIndex - 2) * 7
	} else if index == 10 {
		offset = 0
	}
	start := base.AddDate(0, 0, offset).Format(time.RFC3339)
	due := base.AddDate(0, 0, offset+3).Format(time.RFC3339)
	return &start, &due
}

func starterTaskState(index int, now string) (TaskStatus, *string, *string) {
	switch {
	case index < 4:
		return TaskStatusTodo, nil, nil
	case index < 8:
		return TaskStatusInProgress, nil, nil
	case index == 10 || index == 11:
		return TaskStatusTodo, nil, nil
	case index < 12:
		return TaskStatusDone, stringPointer(now), nil
	default:
		return TaskStatusDone, stringPointer(now), stringPointer(now)
	}
}

func starterDemoTransitionTimes(index int, now string) (string, string) {
	base := time.Now().UTC()
	if parsed, err := time.Parse(time.RFC3339, now); err == nil {
		base = parsed.UTC()
	}
	if index >= 4 && index <= 7 {
		startedAt := base.AddDate(0, 0, -(index - 2))
		return startedAt.Format(time.RFC3339), ""
	}
	var completionDaysAgo int
	switch index {
	case 8:
		completionDaysAgo = 8
	case 9:
		completionDaysAgo = 2
	case 12:
		completionDaysAgo = 3
	case 13:
		completionDaysAgo = 4
	case 14:
		completionDaysAgo = 5
	default:
		return now, now
	}
	completedAt := base.AddDate(0, 0, -completionDaysAgo)
	startedAt := completedAt.AddDate(0, 0, -1)
	return startedAt.Format(time.RFC3339), completedAt.Format(time.RFC3339)
}

func starterSubtaskDates(parentIndex, subtaskIndex int, now string) (*string, *string) {
	base := time.Now().UTC()
	if parsed, err := time.Parse(time.RFC3339, now); err == nil {
		base = parsed.UTC()
	}
	sprintIndex := starterSprintIndex(parentIndex)
	offset := (sprintIndex - 2) * 7
	if sprintIndex < 0 {
		offset = subtaskIndex
	} else if sprintIndex == 2 {
		offset = 0
	} else {
		offset += subtaskIndex
	}
	start := base.AddDate(0, 0, offset).Format(time.RFC3339)
	due := base.AddDate(0, 0, offset+2).Format(time.RFC3339)
	return &start, &due
}

func starterSubtaskTitle(lang string, parentIndex, subtaskIndex int) string {
	if lang == "en" {
		english := []string{
			"Break down the goal",
			"Confirm acceptance criteria",
		}
		return english[subtaskIndex]
	}
	indonesian := []string{
		"Uraikan tujuan",
		"Konfirmasi kriteria selesai",
	}
	return indonesian[subtaskIndex]
}

func sameStringPointer(left, right *string) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func starterSprintIndex(index int) int {
	switch {
	case index < 3:
		return 0
	case index < 4:
		return 2
	case index < 8:
		return 1
	case index == 8:
		return 0
	case index == 9:
		return 1
	case index == 11:
		return 3
	default:
		return -1
	}
}

func starterSprintAssociation(index int, sprintIDs []string) *string {
	sprintIndex := starterSprintIndex(index)
	if sprintIndex < 0 || sprintIndex >= len(sprintIDs) {
		return nil
	}
	return stringPointer(sprintIDs[sprintIndex])
}

func starterTaskTitles(lang string) []string {
	if lang == "en" {
		return []string{
			"Plan the first week",
			"Organize the task list",
			"Try the workflow",
			"Collect ideas",
			"Set priorities",
			"Record follow-ups",
			"Review sprint goals",
			"Prepare release checklist",
			"Document team decisions",
			"Improve onboarding",
			"Clean up project backlog",
			"Plan the next milestone",
			"Prepare demo",
			"Review customer feedback",
			"Measure team velocity",
		}
	}
	return []string{
		"Rencanakan minggu pertama",
		"Susun daftar tugas",
		"Coba alur kerja",
		"Kumpulkan ide",
		"Siapkan prioritas",
		"Catat tindak lanjut",
		"Tinjau target sprint",
		"Siapkan checklist rilis",
		"Dokumentasikan keputusan tim",
		"Tingkatkan onboarding",
		"Rapikan backlog proyek",
		"Rencanakan milestone berikutnya",
		"Siapkan demo",
		"Tinjau umpan balik pelanggan",
		"Ukuran kecepatan tim",
	}
}

// usersByIDs memuat email pengguna dari collection users.
func (r *Repository) usersByIDs(ids []string) (map[string]UserRef, error) {
	refs := make(map[string]UserRef, len(ids))
	unique := make(map[string]bool)
	for _, id := range ids {
		if id != "" && !unique[id] {
			unique[id] = true
			refs[id] = UserRef{ID: id}
		}
	}
	if len(unique) == 0 {
		return refs, nil
	}
	keys := make([]string, 0, len(unique))
	for id := range unique {
		keys = append(keys, id)
	}
	records, err := r.userStore.BatchGet(context.Background(), collectionstore.UsersCollection, keys)
	if err != nil {
		if errors.Is(err, collectionstore.ErrCollectionFound) {
			return refs, nil
		}
		return nil, err
	}
	for _, record := range records {
		email, _ := record.Metadata["email"].(string)
		refs[record.ID] = UserRef{ID: record.ID, Email: email}
	}
	return refs, nil
}

// EnrichTask mengisi identitas pengguna dan ringkasan parent untuk tampilan.
func (r *Repository) EnrichTask(task *Task) error {
	items := []Task{*task}
	if err := r.enrichTasks(items); err != nil {
		return err
	}
	*task = items[0]
	return nil
}

// EnrichTaskCommentThreads adds author references to already-authorized threads.
func (r *Repository) EnrichTaskCommentThreads(threads []TaskCommentThread) error {
	ids := make([]string, 0, len(threads))
	for i := range threads {
		ids = append(ids, threads[i].AuthorID)
		for j := range threads[i].Replies {
			ids = append(ids, threads[i].Replies[j].AuthorID)
		}
	}
	refs, err := r.usersByIDs(ids)
	if err != nil {
		return err
	}
	for i := range threads {
		threads[i].Author = userRefPointer(refs, threads[i].AuthorID)
		for j := range threads[i].Replies {
			threads[i].Replies[j].Author = userRefPointer(refs, threads[i].Replies[j].AuthorID)
		}
	}
	return nil
}

// EnrichTaskComment adds the author reference after the caller has authorized the task.
func (r *Repository) EnrichTaskComment(comment *TaskComment) error {
	if comment == nil {
		return nil
	}
	refs, err := r.usersByIDs([]string{comment.AuthorID})
	if err != nil {
		return err
	}
	comment.Author = userRefPointer(refs, comment.AuthorID)
	return nil
}

func userRefPointer(refs map[string]UserRef, id string) *UserRef {
	ref := refs[id]
	return &UserRef{ID: id, Email: ref.Email}
}

func (r *Repository) taskUserRefs(items []Task) (map[string]UserRef, error) {
	var ids []string
	for _, item := range items {
		ids = append(ids, item.CreatedByID)
		if item.AssigneeID != nil {
			ids = append(ids, *item.AssigneeID)
		}
		if item.AssignedByID != nil {
			ids = append(ids, *item.AssignedByID)
		}
	}
	return r.usersByIDs(ids)
}

func applyTaskUserRefs(item *Task, refs map[string]UserRef) {
	if item.CreatedByID != "" {
		ref := refs[item.CreatedByID]
		item.CreatedBy = &UserRef{ID: item.CreatedByID, Email: ref.Email}
	}
	if item.AssigneeID != nil {
		ref := refs[*item.AssigneeID]
		item.Assignee = &UserRef{ID: *item.AssigneeID, Email: ref.Email}
	}
	if item.AssignedByID != nil {
		ref := refs[*item.AssignedByID]
		item.AssignedBy = &UserRef{ID: *item.AssignedByID, Email: ref.Email}
	}
}

func (r *Repository) enrichTasks(items []Task) error {
	refs, err := r.taskUserRefs(items)
	if err != nil {
		return err
	}
	for i := range items {
		applyTaskUserRefs(&items[i], refs)
	}
	return r.enrichTaskParents(items)
}

// enrichTaskParents mengisi ringkasan induk dari workspace yang sama.
// Parent yang sudah diarsipkan tetap dibaca; parent dari workspace lain diabaikan.
func (r *Repository) enrichTaskParents(items []Task) error {
	type parentKey struct {
		workspaceID string
		taskID      string
	}
	ids := make([]string, 0, len(items))
	seen := make(map[parentKey]bool, len(items))
	for _, item := range items {
		if item.ParentTaskID == "" {
			continue
		}
		key := parentKey{workspaceID: item.WorkspaceID, taskID: item.ParentTaskID}
		if seen[key] {
			continue
		}
		seen[key] = true
		ids = append(ids, item.ParentTaskID)
	}
	if len(ids) == 0 {
		return nil
	}
	records, err := r.store.BatchGet(context.Background(), taskItemsCollection, ids)
	if errors.Is(err, collectionstore.ErrCollectionFound) {
		return nil
	}
	if err != nil {
		return err
	}
	parents := make(map[parentKey]*TaskParent, len(records))
	for i := range records {
		parent, err := decodeTask(&records[i])
		if err != nil {
			return err
		}
		key := parentKey{workspaceID: parent.WorkspaceID, taskID: parent.ID}
		if !seen[key] {
			continue
		}
		parents[key] = &TaskParent{ID: parent.ID, Title: parent.Title}
	}
	for i := range items {
		if items[i].ParentTaskID == "" {
			continue
		}
		key := parentKey{workspaceID: items[i].WorkspaceID, taskID: items[i].ParentTaskID}
		items[i].Parent = parents[key]
	}
	return nil
}

// CreateTask menyimpan tugas baru dalam workspace.
func (r *Repository) CreateTask(
	id, workspaceID, actorID, title, details string,
	status TaskStatus, assigneeID, startedAt, dueDate *string, parentTaskID, now string,
) (*Task, error) {
	if status != TaskStatusTodo {
		return nil, ErrTaskRequiresSprint
	}
	ctx := context.Background()
	task := &Task{
		ID:           id,
		OwnerID:      actorID,
		WorkspaceID:  workspaceID,
		CreatedByID:  actorID,
		Title:        title,
		Details:      details,
		Status:       status,
		AssigneeID:   assigneeID,
		StartedAt:    startedAt,
		DueDate:      dueDate,
		ParentTaskID: parentTaskID,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if status == TaskStatusDone {
		task.CompletedAt = stringPointer(now)
	}
	if assigneeID != nil {
		task.AssignedByID = stringPointer(actorID)
		task.AssignedAt = stringPointer(now)
	}
	err := r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		if parentTaskID != "" {
			parent, err := getTaskTx(ctx, tx, parentTaskID)
			if err != nil {
				return err
			}
			if parent == nil || parent.WorkspaceID != workspaceID ||
				parent.ArchivedAt != nil || parent.ParentTaskID != "" {
				return ErrInvalidParentTask
			}
		}
		active, err := tasksByGroupTx(ctx, tx, workspaceID, status, false)
		if err != nil {
			return err
		}
		task.Position = int64(len(active))
		return insertTask(ctx, tx, task)
	})
	if err != nil {
		return nil, err
	}
	return task, nil
}

// ListWorkspaceTasks mengembalikan semua tugas aktif dalam workspace.
func (r *Repository) ListWorkspaceTasks(workspaceID string) ([]Task, error) {
	tasks, _, err := r.ListWorkspaceTasksWithGroups(workspaceID)
	return tasks, err
}

// ListWorkspaceTasksWithGroups returns active tasks and their groups from one group lookup.
func (r *Repository) ListWorkspaceTasksWithGroups(workspaceID string) ([]Task, []TaskGroup, error) {
	groups, err := r.ListWorkspaceTaskGroups(workspaceID)
	if err != nil {
		return nil, nil, err
	}
	records, err := r.search(context.Background(), taskItemsCollection, []collectionstore.Filter{
		{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
		{Field: "is_archived", Op: collectionstore.OpEqual, Value: false},
	})
	if err != nil {
		return nil, nil, err
	}
	tasks, err := decodeTasks(records)
	if err != nil {
		return nil, nil, err
	}
	if err := r.enrichTasks(tasks); err != nil {
		return nil, nil, err
	}
	groupPosition := make(map[string]int64, len(groups))
	for _, group := range groups {
		groupPosition[group.ID] = group.Position
	}
	sort.Slice(tasks, func(i, j int) bool {
		left, right := tasks[i], tasks[j]
		if groupPosition[string(left.Status)] != groupPosition[string(right.Status)] {
			return groupPosition[string(left.Status)] < groupPosition[string(right.Status)]
		}
		if left.Position != right.Position {
			return left.Position < right.Position
		}
		if left.CreatedAt != right.CreatedAt {
			return left.CreatedAt < right.CreatedAt
		}
		return left.ID < right.ID
	})
	return tasks, groups, nil
}

// ListWorkspaceArchivedTasks mengembalikan arsip terbaru dalam workspace.
func (r *Repository) ListWorkspaceArchivedTasks(workspaceID string) ([]Task, error) {
	records, err := r.search(context.Background(), taskItemsCollection, []collectionstore.Filter{
		{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
		{Field: "is_archived", Op: collectionstore.OpEqual, Value: true},
	})
	if err != nil {
		return nil, err
	}
	tasks, err := decodeTasks(records)
	if err != nil {
		return nil, err
	}
	if err := r.enrichTasks(tasks); err != nil {
		return nil, err
	}
	sort.Slice(tasks, func(i, j int) bool {
		left, right := tasks[i], tasks[j]
		leftAt, rightAt := "", ""
		if left.ArchivedAt != nil {
			leftAt = *left.ArchivedAt
		}
		if right.ArchivedAt != nil {
			rightAt = *right.ArchivedAt
		}
		if leftAt != rightAt {
			return leftAt > rightAt
		}
		if left.CreatedAt != right.CreatedAt {
			return left.CreatedAt > right.CreatedAt
		}
		return left.ID < right.ID
	})
	return tasks, nil
}

// ListSubtasksByParent mencari subtask pada workspace berdasarkan parent.
// Filter memakai field terindeks; pemanggil dapat menyaring status arsip sesuai kebutuhan.
func (r *Repository) ListSubtasksByParent(workspaceID, parentTaskID string) ([]Task, error) {
	if workspaceID == "" || parentTaskID == "" {
		return []Task{}, nil
	}
	records, err := r.search(context.Background(), taskItemsCollection, []collectionstore.Filter{
		{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
		{Field: "parent_task_id", Op: collectionstore.OpEqual, Value: parentTaskID},
	})
	if err != nil {
		return nil, err
	}
	tasks, err := decodeTasks(records)
	if err != nil {
		return nil, err
	}
	sort.Slice(tasks, func(i, j int) bool {
		if tasks[i].Position != tasks[j].Position {
			return tasks[i].Position < tasks[j].Position
		}
		if tasks[i].CreatedAt != tasks[j].CreatedAt {
			return tasks[i].CreatedAt < tasks[j].CreatedAt
		}
		return tasks[i].ID < tasks[j].ID
	})
	return tasks, nil
}

// GetTaskAnyByID mencari tugas berdasarkan id saja.
func (r *Repository) GetTaskAnyByID(id string) (*Task, error) {
	record, err := r.store.Get(context.Background(), taskItemsCollection, id)
	if errors.Is(err, collectionstore.ErrDocumentFound) || errors.Is(err, collectionstore.ErrCollectionFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return decodeTask(record)
}

// GetTaskInWorkspace mencari tugas pada workspace tertentu.
func (r *Repository) GetTaskInWorkspace(id, workspaceID string) (*Task, error) {
	task, err := r.GetTaskAnyByID(id)
	if err != nil || task == nil || task.WorkspaceID != workspaceID {
		return nil, err
	}
	return task, nil
}

// SetSprintInWorkspace mengubah asosiasi sprint task aktif tanpa mengubah field task lain.
func (r *Repository) SetSprintInWorkspace(id, workspaceID string, sprintID *string, now string) (*Task, error) {
	ctx := context.Background()
	var updated *Task
	err := r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		task, err := getTaskTx(ctx, tx, id)
		if err != nil || task == nil {
			return err
		}
		if task.WorkspaceID != workspaceID {
			return nil
		}
		if task.ArchivedAt != nil {
			return nil
		}
		beforeSprintID := cloneStringPointer(task.SprintID)
		beforeIsDone, err := taskStatusDoneTx(ctx, tx, task.WorkspaceID, task.Status)
		if err != nil {
			return err
		}
		if sprintID == nil {
			if task.Status != TaskStatusTodo {
				if err := moveTaskTx(ctx, tx, task, TaskStatusTodo, nil, now, true, false); err != nil {
					return err
				}
			}
			task.CompletedAt = nil
		}
		if !sameStringPointer(beforeSprintID, sprintID) {
			afterIsDone, err := taskStatusDoneTx(ctx, tx, task.WorkspaceID, task.Status)
			if err != nil {
				return err
			}
			if err := insertSprintBurndownEventWithProvenanceTx(
				ctx, tx, task.WorkspaceID, task.ID, beforeSprintID, beforeIsDone,
				sprintID, afterIsDone, now, task.SyntheticStarterActivity,
			); err != nil {
				return err
			}
		}
		task.SprintID = sprintID
		task.UpdatedAt = now
		if err := updateTaskTx(ctx, tx, task); err != nil {
			return err
		}
		updated = task
		return nil
	})
	if err != nil || updated == nil {
		return updated, err
	}
	if err := r.EnrichTask(updated); err != nil {
		return nil, err
	}
	return updated, nil
}

// UnassignSprintTasksTx clears a sprint and resets affected tasks to Todo in the caller's transaction.
func UnassignSprintTasksTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	workspaceID, sprintID, now string,
) error {
	records, err := searchAllTx(ctx, tx, taskItemsCollection, []collectionstore.Filter{
		{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
		{Field: "sprint_id", Op: collectionstore.OpEqual, Value: sprintID},
	})
	if errors.Is(err, collectionstore.ErrCollectionFound) {
		return nil
	}
	if err != nil {
		return err
	}
	for i := range records {
		task, err := decodeTask(&records[i])
		if err != nil {
			return err
		}
		beforeSprintID := cloneStringPointer(task.SprintID)
		beforeIsDone, err := taskStatusDoneTx(ctx, tx, task.WorkspaceID, task.Status)
		if err != nil {
			return err
		}
		if task.ArchivedAt == nil && task.Status != TaskStatusTodo {
			if err := moveTaskTx(ctx, tx, task, TaskStatusTodo, nil, now, true, false); err != nil {
				return err
			}
		} else if task.ArchivedAt != nil {
			if task.Status != TaskStatusTodo {
				beforeIsDone, err := taskStatusDoneTx(ctx, tx, task.WorkspaceID, task.Status)
				if err != nil {
					return err
				}
				afterIsDone, err := taskStatusDoneTx(ctx, tx, task.WorkspaceID, TaskStatusTodo)
				if err != nil {
					return err
				}
				if err := insertStatusChangeEventTx(
					ctx, tx, task.WorkspaceID, task.ID, task.Status, TaskStatusTodo,
					beforeIsDone, afterIsDone, now, task.SyntheticStarterActivity,
				); err != nil {
					return err
				}
			}
			task.Status = TaskStatusTodo
		}
		task.CompletedAt = nil
		if beforeSprintID != nil {
			afterIsDone, err := taskStatusDoneTx(ctx, tx, task.WorkspaceID, task.Status)
			if err != nil {
				return err
			}
			if err := insertSprintBurndownEventWithProvenanceTx(
				ctx, tx, task.WorkspaceID, task.ID, beforeSprintID, beforeIsDone, nil, afterIsDone, now,
				task.SyntheticStarterActivity,
			); err != nil {
				return err
			}
		}
		task.SprintID = nil
		task.UpdatedAt = now
		if err := updateTaskTx(ctx, tx, task); err != nil {
			return err
		}
	}
	return nil
}

// UpdateTaskInWorkspace memperbarui field, posisi, dan assignment secara atomik.
func (r *Repository) UpdateTaskInWorkspace(
	id, workspaceID, actorID string, req UpdateRequest, now string,
) (*Task, error) {
	ctx := context.Background()
	var updated *Task
	err := r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		task, err := getTaskTx(ctx, tx, id)
		if err != nil || task == nil {
			return err
		}
		if task.WorkspaceID != workspaceID || task.ArchivedAt != nil {
			return nil
		}

		oldStatus := task.Status
		newStatus := task.Status
		if req.Status != nil {
			newStatus = *req.Status
		}
		if task.SprintID == nil && newStatus != TaskStatusTodo {
			return ErrTaskRequiresSprint
		}
		requestedPosition := task.Position
		if req.Position != nil {
			requestedPosition = *req.Position
		}
		if newStatus != task.Status || requestedPosition != task.Position {
			if err := moveTaskTx(ctx, tx, task, newStatus, req.Position, now, true, true); err != nil {
				return err
			}
		}
		if oldStatus != TaskStatusDone && newStatus == TaskStatusDone {
			task.CompletedAt = stringPointer(now)
		} else if oldStatus == TaskStatusDone && newStatus != TaskStatusDone {
			task.CompletedAt = nil
		}
		task.Status = newStatus
		if req.Title != nil {
			task.Title = *req.Title
		}
		if req.Details != nil {
			task.Details = *req.Details
		}
		if req.StartedAt.Set {
			task.StartedAt = req.StartedAt.Value
		}
		if req.DueDate.Set {
			task.DueDate = req.DueDate.Value
		}
		if req.DependencyTaskIDs.Set {
			task.DependencyTaskIDs = req.DependencyTaskIDs.Value
		}
		if req.AssigneeID.Set {
			task.AssigneeID = req.AssigneeID.Value
			task.AssignedByID = nil
			task.AssignedAt = nil
			if req.AssigneeID.Value != nil {
				task.AssignedByID = stringPointer(actorID)
				task.AssignedAt = stringPointer(now)
			}
		}
		task.UpdatedAt = now
		if err := updateTaskTx(ctx, tx, task); err != nil {
			return err
		}
		updated = task
		return nil
	})
	if err != nil || updated == nil {
		return updated, err
	}
	if err := r.EnrichTask(updated); err != nil {
		return nil, err
	}
	return updated, nil
}

// DeleteTaskInWorkspace menghapus tugas dan merapatkan posisi workspace.
// Parent ditolak selama masih memiliki subtask; pengecekan dan penghapusan
// berada dalam satu transaksi agar aman terhadap perubahan konkuren.
func (r *Repository) DeleteTaskInWorkspace(id, workspaceID string) error {
	ctx := context.Background()
	return r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		task, err := getTaskTx(ctx, tx, id)
		if err != nil {
			return err
		}
		if task == nil || task.WorkspaceID != workspaceID {
			return ErrTaskNotFound
		}
		// Sengaja tidak memfilter is_archived: subtask terarsip tetap merupakan
		// record yang harus dihapus satu per satu sebelum parent dihapus.
		children, err := searchAllTx(ctx, tx, taskItemsCollection, []collectionstore.Filter{
			{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
			{Field: "parent_task_id", Op: collectionstore.OpEqual, Value: id},
		})
		if err != nil {
			return err
		}
		if len(children) > 0 {
			return ErrParentHasSubtasks
		}
		if task.SprintID != nil {
			beforeIsDone, err := taskStatusDoneTx(ctx, tx, task.WorkspaceID, task.Status)
			if err != nil {
				return err
			}
			if err := insertSprintBurndownDeletionEventTx(
				ctx, tx, task.WorkspaceID, task.ID, task.SprintID, beforeIsDone,
				Now(), task.SyntheticStarterActivity,
			); err != nil {
				return err
			}
		}
		if _, err := tx.DeleteMany(ctx, taskStatusOutboxCollection, []collectionstore.Filter{
			{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
			{Field: "task_id", Op: collectionstore.OpEqual, Value: id},
		}); err != nil {
			return err
		}
		if err := removeStatusTaskContributionTx(ctx, tx, workspaceID, id); err != nil {
			return err
		}
		if _, err := tx.DeleteMany(ctx, taskCommentsCollection, []collectionstore.Filter{
			{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
			{Field: "task_id", Op: collectionstore.OpEqual, Value: id},
		}); err != nil {
			return err
		}
		if strings.HasPrefix(id, "starter-") {
			tombstoneID := id
			payload, err := json.Marshal(map[string]string{
				"workspace_id": workspaceID,
				"task_id":      id,
				"deleted_at":   Now(),
			})
			if err != nil {
				return err
			}
			if _, err := tx.Get(ctx, starterTaskTombstonesCollection, tombstoneID); err != nil {
				if errors.Is(err, collectionstore.ErrDocumentFound) {
					if _, err := tx.Insert(ctx, starterTaskTombstonesCollection, collectionstore.Document{
						ID:          tombstoneID,
						Payload:     payload,
						ContentType: taskJSONContentType,
						Metadata: map[string]any{
							"workspace_id": workspaceID,
							"task_id":      id,
							"deleted_at":   Now(),
						},
					}); err != nil {
						return err
					}
				} else {
					return err
				}
			}
		}
		if err := tx.Delete(ctx, taskItemsCollection, id); err != nil {
			return err
		}
		if task.ArchivedAt == nil {
			group, err := tasksByGroupTx(ctx, tx, workspaceID, task.Status, false)
			if err != nil {
				return err
			}
			return compactTaskPositions(ctx, tx, group, id)
		}
		return nil
	})
}

// GetWorkspaceArchiveSettings mengembalikan retensi arsip workspace.
func (r *Repository) GetWorkspaceArchiveSettings(workspaceID string) (ArchiveSettings, error) {
	defaults := ArchiveSettings{ArchiveAfterDays: DefaultArchiveAfterDays}
	record, err := r.store.Get(context.Background(), taskSettingsCollection, workspaceID)
	if errors.Is(err, collectionstore.ErrDocumentFound) || errors.Is(err, collectionstore.ErrCollectionFound) {
		return defaults, nil
	}
	if err != nil {
		return ArchiveSettings{}, err
	}
	var settings ArchiveSettings
	if err := json.Unmarshal(record.Payload, &settings); err != nil {
		return ArchiveSettings{}, err
	}
	if settings.ArchiveAfterDays < 1 {
		return ArchiveSettings{}, fmt.Errorf("invalid stored archive retention for workspace %q", workspaceID)
	}
	return settings, nil
}

// SaveWorkspaceArchiveSettings menyimpan retensi arsip workspace.
func (r *Repository) SaveWorkspaceArchiveSettings(workspaceID string, settings ArchiveSettings, now string) error {
	payload, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	metadata := map[string]any{
		"workspace_id":       workspaceID,
		"archive_after_days": settings.ArchiveAfterDays,
		"updated_at":         now,
	}
	ctx := context.Background()
	_, err = r.store.Get(ctx, taskSettingsCollection, workspaceID)
	if errors.Is(err, collectionstore.ErrDocumentFound) {
		_, err = r.store.Insert(ctx, taskSettingsCollection, collectionstore.Document{
			ID: workspaceID, Payload: payload, ContentType: taskJSONContentType, Metadata: metadata,
		})
		return err
	}
	if err != nil {
		return err
	}
	return r.store.Update(ctx, taskSettingsCollection, workspaceID, collectionstore.DocumentPatch{
		Payload: &payload, Metadata: metadata,
	})
}

// ArchiveTaskInWorkspace mengarsipkan task Done dalam workspace.
func (r *Repository) ArchiveTaskInWorkspace(id, workspaceID, now string) (*Task, error) {
	ctx := context.Background()
	var archived *Task
	err := r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		task, err := getTaskTx(ctx, tx, id)
		if err != nil || task == nil || task.WorkspaceID != workspaceID || task.ArchivedAt != nil {
			return err
		}
		if task.Status != TaskStatusDone {
			return ErrTaskNotDone
		}
		group, err := tasksByGroupTx(ctx, tx, workspaceID, task.Status, false)
		if err != nil {
			return err
		}
		if err := compactTaskPositions(ctx, tx, group, id); err != nil {
			return err
		}
		task.ArchivedAt = stringPointer(now)
		task.UpdatedAt = now
		if err := updateTaskTx(ctx, tx, task); err != nil {
			return err
		}
		archived = task
		return nil
	})
	if err != nil || archived == nil {
		return archived, err
	}
	if err := r.EnrichTask(archived); err != nil {
		return nil, err
	}
	return archived, nil
}

// RestoreTaskInWorkspace mengembalikan task ke kelompok Done aktif.
func (r *Repository) RestoreTaskInWorkspace(id, workspaceID, now string) (*Task, error) {
	ctx := context.Background()
	var restored *Task
	err := r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		task, err := getTaskTx(ctx, tx, id)
		if err != nil || task == nil || task.WorkspaceID != workspaceID || task.ArchivedAt == nil {
			return err
		}
		if task.SprintID == nil {
			task.Status = TaskStatusTodo
			task.CompletedAt = nil
		} else {
			task.CompletedAt = stringPointer(now)
		}
		active, err := tasksByGroupTx(ctx, tx, workspaceID, task.Status, false)
		if err != nil {
			return err
		}
		task.Position = int64(len(active))
		task.ArchivedAt = nil
		task.UpdatedAt = now
		if err := updateTaskTx(ctx, tx, task); err != nil {
			return err
		}
		restored = task
		return nil
	})
	if err != nil || restored == nil {
		return restored, err
	}
	if err := r.EnrichTask(restored); err != nil {
		return nil, err
	}
	return restored, nil
}

// ArchiveExpiredTasks mengarsipkan task Done sesuai retensi tiap workspace.
func (r *Repository) ArchiveExpiredTasks(ctx context.Context, now time.Time) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	now = now.UTC()
	nowText := now.Format(time.RFC3339)
	var archived int64
	err := r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		taskRecords, err := searchAllTx(ctx, tx, taskItemsCollection, nil)
		if err != nil {
			if errors.Is(err, collectionstore.ErrCollectionFound) {
				return nil
			}
			return err
		}
		settingsRecords, err := searchAllTx(ctx, tx, taskSettingsCollection, nil)
		if err != nil && !errors.Is(err, collectionstore.ErrCollectionFound) {
			return err
		}
		retention := map[string]int{}
		for _, record := range settingsRecords {
			var settings ArchiveSettings
			if err := json.Unmarshal(record.Payload, &settings); err != nil {
				return err
			}
			if settings.ArchiveAfterDays > 0 {
				retention[record.ID] = settings.ArchiveAfterDays
			}
		}

		all := make([]Task, 0, len(taskRecords))
		for _, record := range taskRecords {
			task, err := decodeTask(&record)
			if err != nil {
				return err
			}
			all = append(all, *task)
		}
		archivedIDs := map[string]bool{}
		for i := range all {
			task := &all[i]
			if task.Status != TaskStatusDone || task.ArchivedAt != nil || task.CompletedAt == nil {
				continue
			}
			completedAt, err := time.Parse(time.RFC3339Nano, *task.CompletedAt)
			if err != nil {
				return fmt.Errorf("parse completed_at for task %q: %w", task.ID, err)
			}
			days := retention[task.WorkspaceID]
			if days == 0 {
				days = DefaultArchiveAfterDays
			}
			if completedAt.After(now.AddDate(0, 0, -days)) {
				continue
			}
			task.ArchivedAt = stringPointer(nowText)
			task.UpdatedAt = nowText
			if err := updateTaskTx(ctx, tx, task); err != nil {
				return err
			}
			archivedIDs[task.ID] = true
			archived++
		}

		if len(archivedIDs) == 0 {
			return nil
		}
		byWorkspace := map[string][]Task{}
		for _, task := range all {
			if task.Status == TaskStatusDone && task.ArchivedAt == nil {
				byWorkspace[task.WorkspaceID] = append(byWorkspace[task.WorkspaceID], task)
			}
		}
		for _, group := range byWorkspace {
			sort.Slice(group, func(i, j int) bool {
				if group[i].Position != group[j].Position {
					return group[i].Position < group[j].Position
				}
				return group[i].ID < group[j].ID
			})
			if err := compactTaskPositions(ctx, tx, group, ""); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return archived, nil
}

// EnsureTaskGroups memastikan workspace personal pengguna memiliki grup bawaan.
func (r *Repository) EnsureTaskGroups(ownerID, now string) error {
	workspace, err := workspaces.NewRepository(r.db).EnsurePersonalWorkspace(ownerID, now)
	if err != nil {
		return err
	}
	return r.EnsureWorkspaceTaskGroups(workspace.ID, ownerID, now)
}

// EnsureWorkspaceTaskGroups memastikan workspace memiliki grup bawaan.
func (r *Repository) EnsureWorkspaceTaskGroups(workspaceID, ownerID, now string) error {
	if err := r.EnsureCollections(); err != nil {
		return err
	}
	ctx := context.Background()
	return r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		return seedDefaultTaskGroups(ctx, tx, workspaceID, ownerID, now)
	})
}

// ListWorkspaceTaskGroups mengembalikan grup workspace dalam urutan tampil.
func (r *Repository) ListWorkspaceTaskGroups(workspaceID string) ([]TaskGroup, error) {
	records, err := r.search(context.Background(), taskGroupsCollection, []collectionstore.Filter{
		{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
	})
	if err != nil {
		return nil, err
	}
	groups, err := decodeTaskGroups(records)
	if err != nil {
		return nil, err
	}
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].Position != groups[j].Position {
			return groups[i].Position < groups[j].Position
		}
		return groups[i].ID < groups[j].ID
	})
	return groups, nil
}

// GetWorkspaceTaskGroup mencari grup pada workspace.
func (r *Repository) GetWorkspaceTaskGroup(id, workspaceID string) (*TaskGroup, error) {
	record, err := r.store.Get(context.Background(), taskGroupsCollection, groupDocumentID(workspaceID, id))
	if errors.Is(err, collectionstore.ErrDocumentFound) || errors.Is(err, collectionstore.ErrCollectionFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	group, err := decodeTaskGroup(record)
	if err != nil || group.WorkspaceID != workspaceID {
		return nil, err
	}
	return group, nil
}

// CountTasksInWorkspaceGroup menghitung task aktif pada satu grup workspace.
func (r *Repository) CountTasksInWorkspaceGroup(workspaceID, groupID string) (int64, error) {
	records, err := r.search(context.Background(), taskItemsCollection, []collectionstore.Filter{
		{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
		{Field: "status", Op: collectionstore.OpEqual, Value: string(groupID)},
		{Field: "is_archived", Op: collectionstore.OpEqual, Value: false},
	})
	return int64(len(records)), err
}

// CreateWorkspaceTaskGroup menyimpan grup baru pada akhir urutan workspace.
func (r *Repository) CreateWorkspaceTaskGroup(
	workspaceID, ownerID, name string, position int64, now string,
) (*TaskGroup, error) {
	group := &TaskGroup{
		ID:          mustID(),
		WorkspaceID: workspaceID,
		OwnerID:     ownerID,
		Name:        name,
		Position:    position,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	payload, err := json.Marshal(group)
	if err != nil {
		return nil, err
	}
	_, err = r.store.Insert(context.Background(), taskGroupsCollection, collectionstore.Document{
		ID:          groupDocumentID(workspaceID, group.ID),
		Payload:     payload,
		ContentType: taskJSONContentType,
		Metadata:    taskGroupMetadata(group),
	})
	if err != nil {
		return nil, err
	}
	return group, nil
}

// UpdateWorkspaceTaskGroup memperbarui nama dan/atau posisi grup workspace.
func (r *Repository) UpdateWorkspaceTaskGroup(
	id, workspaceID string, req UpdateTaskGroupRequest, now string,
) (*TaskGroup, error) {
	ctx := context.Background()
	var updated *TaskGroup
	err := r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		record, err := tx.Get(ctx, taskGroupsCollection, groupDocumentID(workspaceID, id))
		if errors.Is(err, collectionstore.ErrDocumentFound) {
			return nil
		}
		if err != nil {
			return err
		}
		group, err := decodeTaskGroup(record)
		if err != nil {
			return err
		}
		groups, err := taskGroupsTx(ctx, tx, workspaceID)
		if err != nil {
			return err
		}
		oldPosition := group.Position
		newPosition := oldPosition
		if req.Position != nil {
			newPosition = *req.Position
		}
		if len(groups) > 0 && newPosition >= int64(len(groups)) {
			newPosition = int64(len(groups) - 1)
		}
		if newPosition < 0 {
			newPosition = 0
		}
		if newPosition != oldPosition {
			remaining := removeGroup(groups, id)
			if newPosition > int64(len(remaining)) {
				newPosition = int64(len(remaining))
			}
			remaining = insertGroup(remaining, group, int(newPosition))
			for i := range remaining {
				if remaining[i].Position == int64(i) {
					continue
				}
				remaining[i].Position = int64(i)
				remaining[i].UpdatedAt = now
				if err := updateTaskGroupTx(ctx, tx, &remaining[i]); err != nil {
					return err
				}
			}
			group.Position = newPosition
		}
		if req.Name != nil {
			group.Name = *req.Name
		}
		group.UpdatedAt = now
		if err := updateTaskGroupTx(ctx, tx, group); err != nil {
			return err
		}
		updated = group
		return nil
	})
	return updated, err
}

// DeleteWorkspaceTaskGroup menghapus grup dan menutup gap urutan.
func (r *Repository) DeleteWorkspaceTaskGroup(id, workspaceID string) error {
	ctx := context.Background()
	return r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		documentID := groupDocumentID(workspaceID, id)
		_, err := tx.Get(ctx, taskGroupsCollection, documentID)
		if errors.Is(err, collectionstore.ErrDocumentFound) {
			return ErrTaskGroupNotFound
		}
		if err != nil {
			return err
		}
		groups, err := taskGroupsTx(ctx, tx, workspaceID)
		if err != nil {
			return err
		}
		remaining := removeGroup(groups, id)
		if err := tx.Delete(ctx, taskGroupsCollection, documentID); err != nil {
			return err
		}
		for i := range remaining {
			remaining[i].Position = int64(i)
			if err := updateTaskGroupTx(ctx, tx, &remaining[i]); err != nil {
				return err
			}
		}
		return nil
	})
}

// ListTasks mengembalikan tugas pada workspace personal pengguna.
func (r *Repository) ListTasks(ownerID string) ([]Task, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil || workspace == nil {
		return nil, err
	}
	return r.ListWorkspaceTasks(workspace.ID)
}

// ListArchivedTasks mengembalikan arsip pada workspace personal pengguna.
func (r *Repository) ListArchivedTasks(ownerID string) ([]Task, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil || workspace == nil {
		return nil, err
	}
	return r.ListWorkspaceArchivedTasks(workspace.ID)
}

// ListTaskGroups mengembalikan grup pada workspace personal pengguna.
func (r *Repository) ListTaskGroups(ownerID string) ([]TaskGroup, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil || workspace == nil {
		return nil, err
	}
	return r.ListWorkspaceTaskGroups(workspace.ID)
}

// GetTaskGroup mencari grup personal pengguna.
func (r *Repository) GetTaskGroup(id, ownerID string) (*TaskGroup, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil || workspace == nil {
		return nil, err
	}
	return r.GetWorkspaceTaskGroup(id, workspace.ID)
}

// CountTasksInGroup menghitung task aktif pada grup personal pengguna.
func (r *Repository) CountTasksInGroup(ownerID, groupID string) (int64, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil || workspace == nil {
		return 0, err
	}
	return r.CountTasksInWorkspaceGroup(workspace.ID, groupID)
}

// CreateTaskGroup membuat grup pada workspace personal pengguna.
func (r *Repository) CreateTaskGroup(ownerID, name string, position int64, now string) (*TaskGroup, error) {
	workspace, err := r.ensurePersonalWorkspace(ownerID, now)
	if err != nil {
		return nil, err
	}
	return r.CreateWorkspaceTaskGroup(workspace.ID, ownerID, name, position, now)
}

// UpdateTaskGroup memperbarui grup pada workspace personal pengguna.
func (r *Repository) UpdateTaskGroup(
	id, ownerID string, req UpdateTaskGroupRequest, now string,
) (*TaskGroup, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil || workspace == nil {
		return nil, err
	}
	return r.UpdateWorkspaceTaskGroup(id, workspace.ID, req, now)
}

// DeleteTaskGroup menghapus grup pada workspace personal pengguna.
func (r *Repository) DeleteTaskGroup(id, ownerID string) error {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil {
		return err
	}
	if workspace == nil {
		return ErrTaskGroupNotFound
	}
	return r.DeleteWorkspaceTaskGroup(id, workspace.ID)
}

// GetTaskByID mencari tugas pada workspace personal pengguna.
func (r *Repository) GetTaskByID(id, ownerID string) (*Task, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil || workspace == nil {
		return nil, err
	}
	task, err := r.GetTaskInWorkspace(id, workspace.ID)
	if err != nil || task == nil {
		return task, err
	}
	if err := r.EnrichTask(task); err != nil {
		return nil, err
	}
	return task, nil
}

// GetArchiveSettings mengembalikan retensi arsip workspace personal pengguna.
func (r *Repository) GetArchiveSettings(ownerID string) (ArchiveSettings, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil {
		return ArchiveSettings{}, err
	}
	if workspace == nil {
		return ArchiveSettings{ArchiveAfterDays: DefaultArchiveAfterDays}, nil
	}
	return r.GetWorkspaceArchiveSettings(workspace.ID)
}

// SaveArchiveSettings menyimpan retensi arsip workspace personal pengguna.
func (r *Repository) SaveArchiveSettings(ownerID string, settings ArchiveSettings, now string) error {
	workspace, err := r.ensurePersonalWorkspace(ownerID, now)
	if err != nil {
		return err
	}
	return r.SaveWorkspaceArchiveSettings(workspace.ID, settings, now)
}

// ArchiveTask mengarsipkan task pada workspace personal pengguna.
func (r *Repository) ArchiveTask(id, ownerID, now string) (*Task, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil || workspace == nil {
		return nil, err
	}
	return r.ArchiveTaskInWorkspace(id, workspace.ID, now)
}

// RestoreTask memulihkan task pada workspace personal pengguna.
func (r *Repository) RestoreTask(id, ownerID, now string) (*Task, error) {
	workspace, err := r.personalWorkspace(ownerID)
	if err != nil || workspace == nil {
		return nil, err
	}
	return r.RestoreTaskInWorkspace(id, workspace.ID, now)
}

func (r *Repository) personalWorkspace(ownerID string) (*workspaces.Workspace, error) {
	return workspaces.NewRepository(r.db).GetPersonalWorkspace(ownerID)
}

func (r *Repository) ensurePersonalWorkspace(ownerID, now string) (*workspaces.Workspace, error) {
	return workspaces.NewRepository(r.db).EnsurePersonalWorkspace(ownerID, now)
}

func (r *Repository) search(
	ctx context.Context,
	collection string,
	filters []collectionstore.Filter,
) ([]collectionstore.Record, error) {
	return searchCollection(ctx, r.store, collection, filters)
}

func searchCollection(
	ctx context.Context,
	store *collectionstore.Store,
	collection string,
	filters []collectionstore.Filter,
) ([]collectionstore.Record, error) {
	var records []collectionstore.Record
	cursor := ""
	for {
		result, err := store.Search(ctx, collection, collectionstore.SearchOptions{
			Filters: filters,
			Limit:   collectionstore.MaxSearchLimit,
			Cursor:  cursor,
		})
		if err != nil {
			return nil, err
		}
		records = append(records, result.Documents...)
		if result.NextCursor == "" {
			return records, nil
		}
		cursor = result.NextCursor
	}
}

func searchAllTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	collection string,
	filters []collectionstore.Filter,
) ([]collectionstore.Record, error) {
	var records []collectionstore.Record
	cursor := ""
	for {
		result, err := tx.Search(ctx, collection, collectionstore.SearchOptions{
			Filters: filters,
			Limit:   collectionstore.MaxSearchLimit,
			Cursor:  cursor,
		})
		if err != nil {
			return nil, err
		}
		records = append(records, result.Documents...)
		if result.NextCursor == "" {
			return records, nil
		}
		cursor = result.NextCursor
	}
}

func tasksByGroupTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	workspaceID string,
	status TaskStatus,
	archived bool,
) ([]Task, error) {
	records, err := searchAllTx(ctx, tx, taskItemsCollection, []collectionstore.Filter{
		{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
		{Field: "status", Op: collectionstore.OpEqual, Value: string(status)},
		{Field: "is_archived", Op: collectionstore.OpEqual, Value: archived},
	})
	if err != nil {
		return nil, err
	}
	tasks, err := decodeTasks(records)
	if err != nil {
		return nil, err
	}
	sort.Slice(tasks, func(i, j int) bool {
		if tasks[i].Position != tasks[j].Position {
			return tasks[i].Position < tasks[j].Position
		}
		return tasks[i].ID < tasks[j].ID
	})
	return tasks, nil
}

func getTaskTx(ctx context.Context, tx *collectionstore.Tx, id string) (*Task, error) {
	record, err := tx.Get(ctx, taskItemsCollection, id)
	if errors.Is(err, collectionstore.ErrDocumentFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return decodeTask(record)
}

// taskPayload mengecualikan metadata tampilan dari payload tersimpan.
func taskPayload(task *Task) ([]byte, error) {
	stored := *task
	stored.Parent = nil
	return json.Marshal(&stored)
}

func insertTask(ctx context.Context, tx *collectionstore.Tx, task *Task) error {
	payload, err := taskPayload(task)
	if err != nil {
		return err
	}
	if _, err := tx.Insert(ctx, taskItemsCollection, collectionstore.Document{
		ID:          task.ID,
		Payload:     payload,
		ContentType: taskJSONContentType,
		Metadata:    taskMetadata(task),
	}); err != nil {
		return err
	}
	if task.SprintID == nil {
		return nil
	}
	isDone, err := taskStatusDoneTx(ctx, tx, task.WorkspaceID, task.Status)
	if err != nil {
		return err
	}
	return insertSprintBurndownEventWithProvenanceTx(
		ctx, tx, task.WorkspaceID, task.ID, nil, false, task.SprintID, isDone, task.CreatedAt,
		task.SyntheticStarterActivity,
	)
}

func updateTaskTx(ctx context.Context, tx *collectionstore.Tx, task *Task) error {
	payload, err := taskPayload(task)
	if err != nil {
		return err
	}
	return tx.Update(ctx, taskItemsCollection, task.ID, collectionstore.DocumentPatch{
		Payload:  &payload,
		Metadata: taskMetadata(task),
	})
}

func (r *Repository) setTask(task *Task) error {
	payload, err := taskPayload(task)
	if err != nil {
		return err
	}
	return r.store.Update(context.Background(), taskItemsCollection, task.ID, collectionstore.DocumentPatch{
		Payload:  &payload,
		Metadata: taskMetadata(task),
	})
}

func taskMetadata(task *Task) map[string]any {
	var archivedAt any
	if task.ArchivedAt != nil {
		archivedAt = *task.ArchivedAt
	}
	return map[string]any{
		"workspace_id":               task.WorkspaceID,
		"owner_id":                   task.OwnerID,
		"created_by_id":              task.CreatedByID,
		"title":                      task.Title,
		"details":                    task.Details,
		"status":                     string(task.Status),
		"position":                   task.Position,
		"assignee_id":                pointerValue(task.AssigneeID),
		"assigned_by_id":             pointerValue(task.AssignedByID),
		"assigned_at":                pointerValue(task.AssignedAt),
		"started_at":                 pointerValue(task.StartedAt),
		"due_date":                   pointerValue(task.DueDate),
		"completed_at":               pointerValue(task.CompletedAt),
		"archived_at":                archivedAt,
		"is_archived":                task.ArchivedAt != nil,
		"sprint_id":                  pointerValue(task.SprintID),
		"created_at":                 task.CreatedAt,
		"updated_at":                 task.UpdatedAt,
		"parent_task_id":             task.ParentTaskID,
		"synthetic_starter_activity": task.SyntheticStarterActivity,
	}
}

func taskCommentMetadata(comment *TaskComment) map[string]any {
	parentCommentID := ""
	if comment.ParentCommentID != nil {
		parentCommentID = *comment.ParentCommentID
	}
	return map[string]any{
		"workspace_id":        comment.WorkspaceID,
		"task_id":             comment.TaskID,
		"author_id":           comment.AuthorID,
		"parent_comment_id":   parentCommentID,
		"reply_to_comment_id": pointerValue(comment.ReplyToCommentID),
		"commented_at":        comment.CommentedAt,
		"edited_at":           pointerValue(comment.EditedAt),
		"body":                comment.Body,
	}
}

func insertTaskComment(ctx context.Context, tx *collectionstore.Tx, comment *TaskComment) error {
	payload, err := taskCommentPayload(comment)
	if err != nil {
		return err
	}
	id, err := tx.Insert(ctx, taskCommentsCollection, collectionstore.Document{
		ID:          comment.ID,
		Payload:     payload,
		ContentType: taskJSONContentType,
		Metadata:    taskCommentMetadata(comment),
	})
	if err != nil {
		return err
	}
	comment.ID = id
	return nil
}

func updateTaskCommentTx(ctx context.Context, tx *collectionstore.Tx, comment *TaskComment) error {
	payload, err := taskCommentPayload(comment)
	if err != nil {
		return err
	}
	return tx.Update(ctx, taskCommentsCollection, comment.ID, collectionstore.DocumentPatch{
		Payload:  &payload,
		Metadata: taskCommentMetadata(comment),
	})
}

func taskCommentPayload(comment *TaskComment) ([]byte, error) {
	stored := *comment
	stored.Author = nil
	return json.Marshal(&stored)
}

func getTaskCommentTx(ctx context.Context, tx *collectionstore.Tx, id string) (*TaskComment, error) {
	record, err := tx.Get(ctx, taskCommentsCollection, id)
	if errors.Is(err, collectionstore.ErrDocumentFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return decodeTaskComment(record)
}

func decodeTaskComment(record *collectionstore.Record) (*TaskComment, error) {
	var comment TaskComment
	if err := json.Unmarshal(record.Payload, &comment); err != nil {
		return nil, err
	}
	comment.ID = record.ID
	comment.WorkspaceID, _ = record.Metadata["workspace_id"].(string)
	comment.TaskID, _ = record.Metadata["task_id"].(string)
	comment.AuthorID, _ = record.Metadata["author_id"].(string)
	comment.ParentCommentID = nonEmptyStringPointer(metadataStringPointer(record.Metadata["parent_comment_id"]))
	comment.ReplyToCommentID = nonEmptyStringPointer(metadataStringPointer(record.Metadata["reply_to_comment_id"]))
	comment.CommentedAt, _ = record.Metadata["commented_at"].(string)
	comment.EditedAt = metadataStringPointer(record.Metadata["edited_at"])
	if body, ok := record.Metadata["body"].(string); ok {
		comment.Body = body
	}
	return &comment, nil
}

func searchTaskComments(
	ctx context.Context,
	store *collectionstore.Store,
	filters []collectionstore.Filter,
) ([]collectionstore.Record, error) {
	var records []collectionstore.Record
	err := store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		var err error
		records, err = searchTaskCommentsTx(ctx, tx, filters)
		return err
	})
	return records, err
}

func searchTaskCommentsTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	filters []collectionstore.Filter,
) ([]collectionstore.Record, error) {
	var records []collectionstore.Record
	cursor := ""
	for {
		result, err := tx.Search(ctx, taskCommentsCollection, collectionstore.SearchOptions{
			Filters: filters,
			SortBy:  "commented_at",
			Limit:   collectionstore.MaxSearchLimit,
			Cursor:  cursor,
		})
		if err != nil {
			return nil, err
		}
		records = append(records, result.Documents...)
		if result.NextCursor == "" {
			return records, nil
		}
		cursor = result.NextCursor
	}
}

func nonEmptyStringPointer(value *string) *string {
	if value == nil || *value == "" {
		return nil
	}
	return value
}

func pointerValue(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func decodeTask(record *collectionstore.Record) (*Task, error) {
	var task Task
	if err := json.Unmarshal(record.Payload, &task); err != nil {
		return nil, err
	}
	task.ID = record.ID
	task.OwnerID, _ = record.Metadata["owner_id"].(string)
	task.WorkspaceID, _ = record.Metadata["workspace_id"].(string)
	task.CreatedByID, _ = record.Metadata["created_by_id"].(string)
	task.SyntheticStarterActivity, _ = record.Metadata["synthetic_starter_activity"].(bool)
	task.SprintID = metadataStringPointer(record.Metadata["sprint_id"])
	task.AssigneeID = metadataStringPointer(record.Metadata["assignee_id"])
	task.AssignedByID = metadataStringPointer(record.Metadata["assigned_by_id"])
	task.AssignedAt = metadataStringPointer(record.Metadata["assigned_at"])
	if task.DueDate == nil {
		task.DueDate = metadataStringPointer(record.Metadata["due_date"])
	}
	if task.ParentTaskID == "" {
		task.ParentTaskID, _ = record.Metadata["parent_task_id"].(string)
	}
	return &task, nil
}

func decodeTasks(records []collectionstore.Record) ([]Task, error) {
	tasks := make([]Task, 0, len(records))
	for i := range records {
		task, err := decodeTask(&records[i])
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *task)
	}
	return tasks, nil
}

func metadataStringPointer(value any) *string {
	text, ok := value.(string)
	if !ok {
		return nil
	}
	return &text
}

func moveTaskTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	task *Task,
	newStatus TaskStatus,
	requestedPosition *int64,
	changedAt string,
	recordEvent bool,
	recordSprintMetric bool,
) error {
	oldStatus := task.Status
	oldGroup, err := tasksByGroupTx(ctx, tx, task.WorkspaceID, oldStatus, false)
	if err != nil {
		return err
	}
	oldGroup = removeTask(oldGroup, task.ID)
	if oldStatus != newStatus {
		if err := compactTaskPositions(ctx, tx, oldGroup, ""); err != nil {
			return err
		}
	}

	newGroup := oldGroup
	if oldStatus != newStatus {
		newGroup, err = tasksByGroupTx(ctx, tx, task.WorkspaceID, newStatus, false)
		if err != nil {
			return err
		}
	}
	newPosition := int64(len(newGroup))
	if requestedPosition != nil {
		newPosition = *requestedPosition
	}
	if newPosition < 0 {
		newPosition = 0
	}
	if newPosition > int64(len(newGroup)) {
		newPosition = int64(len(newGroup))
	}
	task.Status = newStatus
	task.Position = newPosition
	newGroup = insertTaskAt(newGroup, *task, int(newPosition))
	for i := range newGroup {
		if newGroup[i].ID == task.ID {
			continue
		}
		if newGroup[i].Position != int64(i) {
			newGroup[i].Position = int64(i)
			if err := updateTaskTx(ctx, tx, &newGroup[i]); err != nil {
				return err
			}
		}
	}
	task.Position = newPosition
	if recordEvent && oldStatus != newStatus {
		beforeIsDone, err := taskStatusDoneTx(ctx, tx, task.WorkspaceID, oldStatus)
		if err != nil {
			return err
		}
		afterIsDone, err := taskStatusDoneTx(ctx, tx, task.WorkspaceID, newStatus)
		if err != nil {
			return err
		}
		if err := insertStatusChangeEventTx(
			ctx, tx, task.WorkspaceID, task.ID, oldStatus, newStatus,
			beforeIsDone, afterIsDone, changedAt, task.SyntheticStarterActivity,
		); err != nil {
			return err
		}
		if recordSprintMetric && task.SprintID != nil && beforeIsDone != afterIsDone {
			if err := insertSprintBurndownEventWithProvenanceTx(
				ctx, tx, task.WorkspaceID, task.ID, task.SprintID, beforeIsDone,
				task.SprintID, afterIsDone, changedAt, task.SyntheticStarterActivity,
			); err != nil {
				return err
			}
		}
	}
	return nil
}

func taskStatusDoneTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	workspaceID string,
	status TaskStatus,
) (bool, error) {
	if status == TaskStatusTodo {
		return false, nil
	}
	record, err := tx.Get(ctx, taskGroupsCollection, groupDocumentID(workspaceID, string(status)))
	if errors.Is(err, collectionstore.ErrDocumentFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	group, err := decodeTaskGroup(record)
	if err != nil {
		return false, err
	}
	return group.IsDone, nil
}

func insertStatusChangeEventTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	workspaceID, taskID string,
	beforeStatus, afterStatus TaskStatus,
	beforeIsDone, afterIsDone bool,
	changedAt string,
	syntheticStarterActivity bool,
) error {
	eventID, err := appid.NewULID()
	if err != nil {
		return err
	}
	event := StatusChangeEvent{
		ID:                       eventID,
		WorkspaceID:              workspaceID,
		TaskID:                   taskID,
		BeforeStatus:             beforeStatus,
		AfterStatus:              afterStatus,
		BeforeIsDone:             beforeIsDone,
		AfterIsDone:              afterIsDone,
		SyntheticStarterActivity: syntheticStarterActivity,
		ChangedAt:                changedAt,
	}
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = tx.Insert(ctx, taskStatusOutboxCollection, collectionstore.Document{
		ID:          eventID,
		Payload:     payload,
		ContentType: taskJSONContentType,
		Metadata: map[string]any{
			"workspace_id":               workspaceID,
			"task_id":                    taskID,
			"before_status":              string(beforeStatus),
			"after_status":               string(afterStatus),
			"before_is_done":             beforeIsDone,
			"after_is_done":              afterIsDone,
			"changed_at":                 changedAt,
			"synthetic_starter_activity": syntheticStarterActivity,
		},
	})
	return err
}

func compactTaskPositions(ctx context.Context, tx *collectionstore.Tx, tasks []Task, excludedID string) error {
	position := int64(0)
	for i := range tasks {
		if tasks[i].ID == excludedID {
			continue
		}
		if tasks[i].Position != position {
			tasks[i].Position = position
			if err := updateTaskTx(ctx, tx, &tasks[i]); err != nil {
				return err
			}
		}
		position++
	}
	return nil
}

func removeTask(tasks []Task, id string) []Task {
	result := make([]Task, 0, len(tasks))
	for _, task := range tasks {
		if task.ID != id {
			result = append(result, task)
		}
	}
	return result
}

func insertTaskAt(tasks []Task, task Task, position int) []Task {
	if position < 0 {
		position = 0
	}
	if position > len(tasks) {
		position = len(tasks)
	}
	tasks = append(tasks, Task{})
	copy(tasks[position+1:], tasks[position:])
	tasks[position] = task
	return tasks
}

func taskGroupMetadata(group *TaskGroup) map[string]any {
	return map[string]any{
		"workspace_id": group.WorkspaceID,
		"owner_id":     group.OwnerID,
		"name":         group.Name,
		"position":     group.Position,
		"is_done":      group.IsDone,
		"is_default":   group.IsDefault,
		"created_at":   group.CreatedAt,
		"updated_at":   group.UpdatedAt,
	}
}

func groupDocumentID(workspaceID, groupID string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(workspaceID)) + "." +
		base64.RawURLEncoding.EncodeToString([]byte(groupID))
}

func decodeTaskGroup(record *collectionstore.Record) (*TaskGroup, error) {
	var group TaskGroup
	if err := json.Unmarshal(record.Payload, &group); err != nil {
		return nil, err
	}
	group.WorkspaceID, _ = record.Metadata["workspace_id"].(string)
	group.OwnerID, _ = record.Metadata["owner_id"].(string)
	return &group, nil
}

func decodeTaskGroups(records []collectionstore.Record) ([]TaskGroup, error) {
	groups := make([]TaskGroup, 0, len(records))
	for i := range records {
		group, err := decodeTaskGroup(&records[i])
		if err != nil {
			return nil, err
		}
		groups = append(groups, *group)
	}
	return groups, nil
}

func taskGroupsTx(ctx context.Context, tx *collectionstore.Tx, workspaceID string) ([]TaskGroup, error) {
	records, err := searchAllTx(ctx, tx, taskGroupsCollection, []collectionstore.Filter{
		{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
	})
	if err != nil {
		return nil, err
	}
	groups, err := decodeTaskGroups(records)
	if err != nil {
		return nil, err
	}
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].Position != groups[j].Position {
			return groups[i].Position < groups[j].Position
		}
		return groups[i].ID < groups[j].ID
	})
	return groups, nil
}

func updateTaskGroupTx(ctx context.Context, tx *collectionstore.Tx, group *TaskGroup) error {
	payload, err := json.Marshal(group)
	if err != nil {
		return err
	}
	return tx.Update(ctx, taskGroupsCollection, groupDocumentID(group.WorkspaceID, group.ID), collectionstore.DocumentPatch{
		Payload:  &payload,
		Metadata: taskGroupMetadata(group),
	})
}

func removeGroup(groups []TaskGroup, id string) []TaskGroup {
	result := make([]TaskGroup, 0, len(groups))
	for _, group := range groups {
		if group.ID != id {
			result = append(result, group)
		}
	}
	return result
}

func insertGroup(groups []TaskGroup, group *TaskGroup, position int) []TaskGroup {
	if position < 0 {
		position = 0
	}
	if position > len(groups) {
		position = len(groups)
	}
	groups = append(groups, TaskGroup{})
	copy(groups[position+1:], groups[position:])
	groups[position] = *group
	return groups
}

func seedDefaultTaskGroups(
	ctx context.Context,
	tx *collectionstore.Tx,
	workspaceID, ownerID, now string,
) error {
	defaults := []struct {
		id       string
		name     string
		position int64
		isDone   bool
	}{
		{id: "todo", name: "Todo", position: 0},
		{id: "in_progress", name: "In Progress", position: 1},
		{id: "done", name: "Done", position: 2, isDone: true},
	}
	for _, item := range defaults {
		documentID := groupDocumentID(workspaceID, item.id)
		_, err := tx.Get(ctx, taskGroupsCollection, documentID)
		if err == nil {
			continue
		}
		if !errors.Is(err, collectionstore.ErrDocumentFound) {
			return err
		}
		group := &TaskGroup{
			ID:          item.id,
			WorkspaceID: workspaceID,
			OwnerID:     ownerID,
			Name:        item.name,
			Position:    item.position,
			IsDone:      item.isDone,
			IsDefault:   true,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		payload, err := json.Marshal(group)
		if err != nil {
			return err
		}
		if _, err := tx.Insert(ctx, taskGroupsCollection, collectionstore.Document{
			ID:          documentID,
			Payload:     payload,
			ContentType: taskJSONContentType,
			Metadata:    taskGroupMetadata(group),
		}); err != nil {
			return err
		}
	}
	return nil
}

func stringPointer(value string) *string {
	return &value
}
