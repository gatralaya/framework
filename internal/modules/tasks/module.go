// Package tasks menyediakan CRUD tugas milik pengguna.
package tasks

import (
	"context"
	"log"
	"path/filepath"
	"strings"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/jobs"
	"github.com/gatralaya/framework/internal/modules/scheduler"
)

func init() {
	framework.RegisterModuleNamed("tasks", Register)
}

// Register memasang rute tasks dan menjalankan migrasi.
func Register(a *framework.App) {
	controlService := NewService(NewRepository(a.DB().DB))
	handler := NewHandler(controlService, a.TenantDatabases()).
		WithBaseURL(a.Config().BaseURL).
		WithControlDB(a.DB().DB).
		WithAttachmentRoot(attachmentRoot(a.Config()))

	// Resolve {username} dari path URL ke ID pengguna via email.
	store := collectionstore.New(a.DB().DB)
	handler.lookupUser = func(email string) (string, bool) {
		result, err := store.Search(context.Background(), collectionstore.UsersCollection, collectionstore.SearchOptions{
			Filters: []collectionstore.Filter{{
				Field: "email_norm",
				Op:    collectionstore.OpEqual,
				Value: strings.ToLower(strings.TrimSpace(email)),
			}},
			Limit: 1,
		})
		if err != nil || len(result.Documents) == 0 {
			return "", false
		}
		return result.Documents[0].ID, true
	}
	handler.lookupEmail = func(userID string) (string, bool) {
		record, err := store.Get(context.Background(), collectionstore.UsersCollection, userID)
		if err != nil {
			return "", false
		}
		email, _ := record.Metadata["email"].(string)
		if email == "" {
			return "", false
		}
		return email, true
	}

	// Daftarkan fitur ke navigasi /app (otomatis dari nama modul).
	framework.RegisterMenu(framework.MenuItem{
		Key:              "tasks",
		Href:             "/tasks",
		LabelKey:         "app.menu.tasks",
		DescKey:          "app.dashboard.tasks_desc",
		ExpandLabelKey:   "tasks.menu.expand",
		CollapseLabelKey: "tasks.menu.collapse",
		Children: []framework.MenuItem{
			{Key: "tasks-backlog", Href: "/tasks?view=backlog", LabelKey: "tasks.view.backlog"},
			{Key: "tasks-board", Href: "/tasks?view=board", LabelKey: "tasks.view.board"},
			{Key: "tasks-archive", Href: "/tasks?view=archive", LabelKey: "tasks.view.archive"},
		},
	})

	a.RegisterUserMount(framework.Group{
		Prefix: "/{username}",
		Routes: routes(handler),
	})

	jobs.RegisterHandler("tasks.maintenance", func(ctx context.Context, _ []byte) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		now := time.Now().UTC()
		var archivedTasks int64
		cursor := ""
		for {
			result, err := store.Search(ctx, collectionstore.UsersCollection, collectionstore.SearchOptions{
				Limit:  collectionstore.MaxSearchLimit,
				Cursor: cursor,
			})
			if err != nil {
				return err
			}
			for _, user := range result.Documents {
				archived, err := func() (int64, error) {
					tenantDB, err := a.TenantDatabases().Open(user.ID)
					if err != nil {
						return 0, err
					}
					defer tenantDB.Release()
					repo := NewRepository(tenantDB.DB).WithStore(tenantDB.Store).WithUserDB(a.DB().DB)
					if err := repo.EnsureCollections(); err != nil {
						return 0, err
					}
					return repo.ArchiveExpiredTasks(ctx, now)
				}()
				if err != nil {
					return err
				}
				archivedTasks += archived
			}
			if result.NextCursor == "" {
				break
			}
			cursor = result.NextCursor
		}
		cutoff := now.Add(-30 * 24 * time.Hour)
		queue := jobs.ConfigureRetentionQueue(a.DB().DB, a.Config())
		deletedJobs, err := queue.DeleteOlderThan(ctx, cutoff)
		if err != nil {
			return err
		}
		log.Printf("module=tasks job=tasks.maintenance status=ok archived_tasks=%d deleted_jobs=%d", archivedTasks, deletedJobs)
		return nil
	})
	jobs.RegisterHandler("tasks.status_projection", func(ctx context.Context, _ []byte) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		processed := 0
		processedSprintBurndown := 0
		store := collectionstore.New(a.DB().DB)
		result, err := store.Search(ctx, collectionstore.UsersCollection, collectionstore.SearchOptions{
			Limit: collectionstore.MaxSearchLimit,
		})
		if err != nil {
			return err
		}
		for _, user := range result.Documents {
			tenantDB, err := a.TenantDatabases().Open(user.ID)
			if err != nil {
				return err
			}
			batch, processErr := ProcessStatusOutboxBatchWithStore(ctx, tenantDB.Store, tenantDB.DB, statusProjectionBatchSize)
			if processErr != nil {
				tenantDB.Release()
				return processErr
			}
			sprintBatch, sprintProcessErr := processSprintBurndownOutboxBatch(
				ctx, tenantDB.Store, tenantDB.DB, sprintBurndownProjectionBatchSize, false,
			)
			tenantDB.Release()
			if sprintProcessErr != nil {
				return sprintProcessErr
			}
			processed += batch
			processedSprintBurndown += sprintBatch
		}
		log.Printf(
			"module=tasks job=tasks.status_projection status=ok processed_events=%d processed_sprint_burndown_events=%d",
			processed, processedSprintBurndown,
		)
		return nil
	})
	scheduler.RegisterSchedule(scheduler.Schedule{
		Name:    "tasks.daily_maintenance",
		Every:   24 * time.Hour,
		JobName: "tasks.maintenance",
		Payload: func() []byte { return []byte(`{}`) },
	})
	scheduler.RegisterSchedule(scheduler.Schedule{
		Name:    "tasks.status_projection",
		Every:   10 * time.Second,
		JobName: "tasks.status_projection",
		Payload: func() []byte { return []byte(`{}`) },
	})
}

func attachmentRoot(config framework.Config) string {
	if root := strings.TrimSpace(config.UserDatabaseDir); root != "" {
		return root
	}
	if databaseURL := strings.TrimSpace(config.DatabaseURL); databaseURL != "" &&
		databaseURL != ":memory:" && !strings.Contains(databaseURL, "://") {
		return filepath.Join(filepath.Dir(databaseURL), "users")
	}
	return filepath.Join("data", "users")
}
