// Package auth — lapisan penyimpanan SQLite untuk users.
package auth

import (
	"database/sql"
)

// Migrations membuat tabel yang dibutuhkan modul auth. Sesi tidak disimpan
// di database: JWT stateless di cookie cukup untuk resolusi identitas.
const Migrations = `
CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    email TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TEXT NOT NULL
);
`

// Repository beroperasi pada database tunggal.
type Repository struct {
	db *sql.DB
}

// NewRepository membuat repository auth.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// RunMigrations menerapkan skema auth.
func (r *Repository) RunMigrations() error {
	_, err := r.db.Exec(Migrations)
	return err
}

// CreateUser menyimpan pengguna baru.
func (r *Repository) CreateUser(id, email, passwordHash, createdAt string) error {
	_, err := r.db.Exec(
		`INSERT INTO users (id, email, password_hash, created_at) VALUES (?, ?, ?, ?)`,
		id, email, passwordHash, createdAt,
	)
	return err
}

// GetUserByEmail mencari pengguna berdasarkan email.
func (r *Repository) GetUserByEmail(email string) (*User, error) {
	row := r.db.QueryRow(`SELECT id, email, password_hash, created_at FROM users WHERE email = ?`, email)
	u := &User{}
	var pw string
	if err := row.Scan(&u.ID, &u.Email, &pw, &u.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	u.Password = pw
	return u, nil
}
