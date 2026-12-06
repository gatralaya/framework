// Package auth — lapisan penyimpanan SQLite untuk users.
package auth

import (
	"database/sql"
	"errors"
	"time"
)

// Migrations membuat tabel pengguna dan kode OTP. Sesi tetap berupa JWT stateless.
const Migrations = `
CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    email TEXT UNIQUE NOT NULL,
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS auth_otps (
    email TEXT PRIMARY KEY,
    code_hash TEXT NOT NULL,
    expires_at INTEGER NOT NULL,
    requested_at INTEGER NOT NULL,
    attempts INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_auth_otps_expires_at ON auth_otps(expires_at);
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
	if _, err := r.db.Exec(Migrations); err != nil {
		return err
	}

	rows, err := r.db.Query(`PRAGMA table_info(users)`)
	if err != nil {
		return err
	}
	hasPasswordHash := false
	for rows.Next() {
		var cid, notNull, primaryKey int
		var name, columnType string
		var defaultValue sql.NullString
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			_ = rows.Close()
			return err
		}
		if name == "password_hash" {
			hasPasswordHash = true
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if !hasPasswordHash {
		return nil
	}

	_, err = r.db.Exec(`ALTER TABLE users DROP COLUMN password_hash`)
	return err
}

// CreateUser menyimpan akun pengguna passwordless dalam transaksi.
func (r *Repository) CreateUser(tx *sql.Tx, id, email, createdAt string) error {
	_, err := tx.Exec(
		`INSERT INTO users (id, email, created_at) VALUES (?, ?, ?)`,
		id, email, createdAt,
	)
	return err
}

// GetUserByEmail mencari pengguna berdasarkan email.
func (r *Repository) GetUserByEmail(email string) (*User, error) {
	row := r.db.QueryRow(`SELECT id, email, created_at FROM users WHERE email = ? COLLATE NOCASE`, email)
	u := &User{}
	if err := row.Scan(&u.ID, &u.Email, &u.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return u, nil
}

// CreateOTP menyimpan kode baru bila cooldown untuk alamat tersebut sudah lewat.
func (r *Repository) CreateOTP(email, codeHash string, now, expiresAt time.Time, cooldown time.Duration) (int, error) {
	if _, err := r.db.Exec(`DELETE FROM auth_otps WHERE expires_at <= ?`, now.UnixNano()); err != nil {
		return 0, err
	}
	cutoff := now.Add(-cooldown).UnixNano()
	result, err := r.db.Exec(
		`INSERT INTO auth_otps (email, code_hash, expires_at, requested_at, attempts)
		 VALUES (?, ?, ?, ?, 0)
		 ON CONFLICT(email) DO UPDATE SET
		   code_hash = excluded.code_hash,
		   expires_at = excluded.expires_at,
		   requested_at = excluded.requested_at,
		   attempts = 0
		 WHERE auth_otps.requested_at <= ?`,
		email, codeHash, expiresAt.UnixNano(), now.UnixNano(), cutoff,
	)
	if err != nil {
		return 0, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if affected > 0 {
		return 0, nil
	}

	var requestedAt int64
	if err := r.db.QueryRow(`SELECT requested_at FROM auth_otps WHERE email = ?`, email).Scan(&requestedAt); err != nil {
		return 0, err
	}
	remaining := time.Duration(requestedAt + cooldown.Nanoseconds() - now.UnixNano()).Seconds()
	return int(remaining) + 1, nil
}

// GetOTP mengambil hash dan status percobaan kode yang masih tersimpan.
func (r *Repository) GetOTP(email string) (string, time.Time, int, error) {
	var codeHash string
	var expiresAt int64
	var attempts int
	err := r.db.QueryRow(
		`SELECT code_hash, expires_at, attempts FROM auth_otps WHERE email = ?`,
		email,
	).Scan(&codeHash, &expiresAt, &attempts)
	if err != nil {
		return "", time.Time{}, 0, err
	}
	return codeHash, time.Unix(0, expiresAt).UTC(), attempts, nil
}

// IncrementOTPAttempts mencatat tebakan salah bila kode belum diganti atau dipakai.
func (r *Repository) IncrementOTPAttempts(email, codeHash string) (int, error) {
	result, err := r.db.Exec(
		`UPDATE auth_otps SET attempts = attempts + 1 WHERE email = ? AND code_hash = ?`,
		email, codeHash,
	)
	if err != nil {
		return 0, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if affected == 0 {
		return 0, sql.ErrNoRows
	}
	var attempts int
	err = r.db.QueryRow(`SELECT attempts FROM auth_otps WHERE email = ? AND code_hash = ?`, email, codeHash).Scan(&attempts)
	return attempts, err
}

// ConsumeOTP menghapus kode setelah berhasil diverifikasi.
func (r *Repository) ConsumeOTP(email, codeHash string, now time.Time) (bool, error) {
	result, err := r.db.Exec(
		`DELETE FROM auth_otps WHERE email = ? AND code_hash = ? AND expires_at > ?`,
		email, codeHash, now.UnixNano(),
	)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	return affected > 0, err
}

// DeleteOTP menghapus kode yang gagal dikirim atau sudah dikunci.
func (r *Repository) DeleteOTP(email, codeHash string) error {
	_, err := r.db.Exec(`DELETE FROM auth_otps WHERE email = ? AND code_hash = ?`, email, codeHash)
	return err
}

func isMissingOTP(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}
