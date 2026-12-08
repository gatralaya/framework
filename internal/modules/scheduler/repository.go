// Package scheduler — skema persistensi schedule.
package scheduler

import (
	"context"
	"database/sql"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
)

// Migrations membuat tabel last-run schedule.
const Migrations = `SELECT 1;`

// Repository mengelola migrasi scheduler.
type Repository struct{ db *sql.DB }

// NewRepository membuat repository scheduler.
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// RunMigrations menerapkan skema scheduler.
func (r *Repository) RunMigrations() error {
	ctx := context.Background()
	store := collectionstore.New(r.db)
	if _, err := r.db.ExecContext(ctx, `DROP TABLE IF EXISTS "schedules"`); err != nil {
		return err
	}
	_, err := store.EnsureCollection(ctx, collectionstore.GlobalCollectionSpecs()[3])
	return err
}
