// Package jobs — skema dan repository SQLite job queue.
package jobs

import (
	"database/sql"
)

// Migrations membuat skema jobs.
const Migrations = `
CREATE TABLE IF NOT EXISTS jobs (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	payload TEXT NOT NULL,
	status TEXT NOT NULL,
	run_at DATETIME NOT NULL,
	attempts INTEGER NOT NULL DEFAULT 0,
	max_attempts INTEGER NOT NULL DEFAULT 3,
	last_error TEXT,
	locked_by TEXT,
	locked_at DATETIME,
	dedupe_key TEXT,
	created_at DATETIME NOT NULL,
	updated_at DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_jobs_due ON jobs(status, run_at);
CREATE UNIQUE INDEX IF NOT EXISTS idx_jobs_dedupe ON jobs(dedupe_key) WHERE dedupe_key IS NOT NULL AND dedupe_key <> '';
`

// Repository mengelola migrasi queue.
type Repository struct{ db *sql.DB }

// NewRepository membuat repository queue.
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// RunMigrations menerapkan skema queue.
func (r *Repository) RunMigrations() error {
	_, err := r.db.Exec(Migrations)
	return err
}
