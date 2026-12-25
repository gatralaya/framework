// Package jobs — skema dan repository SQLite job queue.
package jobs

import (
	"context"
	"database/sql"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
)

// Migrations membuat skema jobs.
const Migrations = `SELECT 1;`

// Repository mengelola migrasi queue.
type Repository struct{ db *sql.DB }

// NewRepository membuat repository queue.
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// RunMigrations menerapkan skema queue.
func (r *Repository) RunMigrations() error {
	ctx := context.Background()
	store := collectionstore.New(r.db)
	if _, err := store.EnsureCollection(ctx, collectionstore.GlobalCollectionSpecs()[2]); err == nil {
		return nil
	}
	// Migrasi deployment lama: tambah kolom result bila belum ada.
	_ = store.AddField(ctx, collectionstore.JobsCollection, collectionstore.Field{Key: "result", Type: collectionstore.FieldText})
	_, err := store.EnsureCollection(ctx, collectionstore.GlobalCollectionSpecs()[2])
	return err
}
