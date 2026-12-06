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
		Key:      "tasks",
		Href:     "/tasks",
		LabelKey: "app.menu.tasks",
		DescKey:  "app.dashboard.tasks_desc",
	})

	a.RegisterMount(framework.Group{
		Prefix: "",
		Routes: routes(handler),
	})

	jobs.RegisterHandler("tasks.maintenance", func(ctx context.Context, _ []byte) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		cutoff := time.Now().UTC().Add(-30 * 24 * time.Hour)
		deletedTasks, err := repo.DeleteCompletedOlderThan(ctx, cutoff)
		if err != nil {
			return err
		}
		queue := jobs.ConfigureRetentionQueue(a.DB().DB, a.Config())
		deletedJobs, err := queue.DeleteOlderThan(ctx, cutoff)
		if err != nil {
			return err
		}
		log.Printf("module=tasks job=tasks.maintenance status=ok deleted_tasks=%d deleted_jobs=%d", deletedTasks, deletedJobs)
		return nil
	})
	scheduler.RegisterSchedule(scheduler.Schedule{
		Name:    "tasks.daily_maintenance",
		Every:   24 * time.Hour,
		JobName: "tasks.maintenance",
		Payload: func() []byte { return []byte(`{}`) },
	})
}
