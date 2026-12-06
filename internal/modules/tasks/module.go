// Package tasks menyediakan CRUD tugas milik pengguna.
package tasks

import (
	"context"
	"log"
	"time"

	"github.com/gatralaya/framework/internal/framework"
	"github.com/gatralaya/framework/internal/modules/jobs"
	"github.com/gatralaya/framework/internal/modules/scheduler"
)

func init() {
	framework.RegisterModuleNamed("tasks", Register)
}

// Register memasang rute tasks dan menjalankan migrasi.
func Register(a *framework.App) {
	repo := NewRepository(a.DB().DB)
	if err := repo.RunMigrations(); err != nil {
		panic("tasks migrations: " + err.Error())
	}

	service := NewService(repo)
	handler := NewHandler(service)

	// Daftarkan fitur ke navigasi /app (otomatis dari nama modul).
	framework.RegisterMenu(framework.MenuItem{
		Key:              "tasks",
		Href:             "/tasks?view=board",
		LabelKey:         "app.menu.tasks",
		DescKey:          "app.dashboard.tasks_desc",
		ExpandLabelKey:   "tasks.menu.expand",
		CollapseLabelKey: "tasks.menu.collapse",
		Children: []framework.MenuItem{
			{Key: "tasks-board", Href: "/tasks?view=board", LabelKey: "tasks.view.board"},
			{Key: "tasks-list", Href: "/tasks?view=list", LabelKey: "tasks.view.list"},
			{Key: "tasks-archive", Href: "/tasks?view=archive", LabelKey: "tasks.view.archive"},
		},
	})

	a.RegisterMount(framework.Group{
		Prefix: "",
		Routes: routes(handler),
	})

	jobs.RegisterHandler("tasks.maintenance", func(ctx context.Context, _ []byte) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		now := time.Now().UTC()
		archivedTasks, err := service.ArchiveExpiredTasks(ctx, now)
		if err != nil {
			return err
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
	scheduler.RegisterSchedule(scheduler.Schedule{
		Name:    "tasks.daily_maintenance",
		Every:   24 * time.Hour,
		JobName: "tasks.maintenance",
		Payload: func() []byte { return []byte(`{}`) },
	})
}
