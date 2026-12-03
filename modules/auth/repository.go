// Package auth — lapisan penyimpanan SQLite untuk users dan sessions.
package auth

import (
	"database/sql"
)

// Migrations membuat tabel yang dibutuhkan modul auth.
const Migrations = `
CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    email TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS sessions (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    token TEXT UNIQUE NOT NULL,
    expires_at TEXT NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE INDEX IF NOT EXISTS idx_sessions_token ON sessions(token);
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);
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

// CreateSession menyimpan sesi baru.
func (r *Repository) CreateSession(id, userID, token, expiresAt string) error {
	_, err := r.db.Exec(
		`INSERT INTO sessions (id, user_id, token, expires_at) VALUES (?, ?, ?, ?)`,
		id, userID, token, expiresAt,
	)
	return err
}

// GetSessionByToken mencari sesi berdasarkan token dan memastikan belum kadaluarsa.
func (r *Repository) GetSessionByToken(token, now string) (*Session, error) {
	row := r.db.QueryRow(
		`SELECT id, user_id, token, expires_at FROM sessions WHERE token = ? AND expires_at > ?`,
		token, now,
	)
	s := &Session{}
	if err := row.Scan(&s.ID, &s.UserID, &s.Token, &s.ExpiresAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return s, nil
}

// DeleteSession menghapus sesi (logout).
func (r *Repository) DeleteSession(token string) error {
	_, err := r.db.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	return err
}
