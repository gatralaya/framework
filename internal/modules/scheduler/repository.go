// Package scheduler — skema persistensi schedule.
package scheduler

import "database/sql"

// Migrations membuat tabel last-run schedule.
const Migrations = `
CREATE TABLE IF NOT EXISTS schedules (
	name TEXT PRIMARY KEY,
	last_run_at DATETIME NOT NULL
);
`

// Repository mengelola migrasi scheduler.
type Repository struct{ db *sql.DB }

// NewRepository membuat repository scheduler.
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// RunMigrations menerapkan skema scheduler.
func (r *Repository) RunMigrations() error {
	_, err := r.db.Exec(Migrations)
	return err
}
