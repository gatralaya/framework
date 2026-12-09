// Package auth — lapisan penyimpanan SQLite untuk users.
package auth

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
)

// Migrations membuat tabel pengguna dan kode OTP. Sesi tetap berupa JWT stateless.
const Migrations = `SELECT 1;`

// Repository beroperasi pada database tunggal.
type Repository struct {
	db    *sql.DB
	store *collectionstore.Store
}

// NewRepository membuat repository auth.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db, store: collectionstore.New(db)}
}

// RunMigrations menerapkan skema auth.
func (r *Repository) RunMigrations() error {
	ctx := context.Background()
	legacyTables := []struct {
		name    string
		schemas [][]string
	}{
		{name: "sessions", schemas: [][]string{{"id", "user_id"}}},
		{name: collectionstore.OTPCollection, schemas: [][]string{{"email", "code_hash", "expires_at", "requested_at", "attempts"}}},
		{name: collectionstore.UsersCollection, schemas: [][]string{
			{"id", "email", "created_at"},
			{"id", "email", "password_hash", "created_at"},
		}},
	}
	for _, table := range legacyTables {
		if err := r.dropLegacyTable(ctx, table.name, table.schemas...); err != nil {
			return err
		}
	}
	for _, spec := range collectionstore.GlobalCollectionSpecs() {
		if spec.Name == collectionstore.UsersCollection || spec.Name == collectionstore.OTPCollection {
			if _, err := r.store.EnsureCollection(ctx, spec); err != nil {
				return err
			}
		}
	}
	return nil
}

// dropLegacyTable removes only known pre-collection auth schemas.
func (r *Repository) dropLegacyTable(ctx context.Context, name string, legacySchemas ...[]string) error {
	var exists bool
	if err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM sqlite_schema WHERE type = 'table' AND name = ? COLLATE NOCASE)`,
		name,
	).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return nil
	}

	rows, err := r.db.QueryContext(ctx, `PRAGMA table_info("`+name+`")`)
	if err != nil {
		return err
	}
	var columns []string
	for rows.Next() {
		var cid, notNull, primaryKey int
		var column, columnType string
		var defaultValue any
		if err := rows.Scan(&cid, &column, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			_ = rows.Close()
			return err
		}
		columns = append(columns, column)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}

	for _, schema := range legacySchemas {
		if len(columns) != len(schema) {
			continue
		}
		matches := true
		for i, column := range schema {
			if columns[i] != column {
				matches = false
				break
			}
		}
		if matches {
			_, err := r.db.ExecContext(ctx, `DROP TABLE "`+name+`"`)
			return err
		}
	}
	return nil
}

// CreateUser menyimpan akun pengguna passwordless dalam transaksi.
func (r *Repository) CreateUser(tx *sql.Tx, id, email, createdAt string) error {
	_ = tx
	_ = createdAt
	_, err := r.store.Insert(context.Background(), collectionstore.UsersCollection, collectionstore.Document{
		ID:          id,
		Payload:     []byte(email),
		ContentType: "text/plain",
		Metadata: map[string]any{
			"email":      email,
			"email_norm": strings.ToLower(strings.TrimSpace(email)),
		},
	})
	return err
}

// CreateUserFromStore membuat akun pada koleksi users tanpa mengubah database tenant.
func (r *Repository) CreateUserFromStore(id, email string) error {
	_, err := r.store.Insert(context.Background(), collectionstore.UsersCollection, collectionstore.Document{
		ID:          id,
		Payload:     []byte(email),
		ContentType: "text/plain",
		Metadata: map[string]any{
			"email":      email,
			"email_norm": strings.ToLower(strings.TrimSpace(email)),
		},
	})
	return err
}

// GetUserByEmail mencari pengguna berdasarkan email.
func (r *Repository) GetUserByEmail(email string) (*User, error) {
	result, err := r.store.Search(context.Background(), collectionstore.UsersCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{{
			Field: "email_norm",
			Op:    collectionstore.OpEqual,
			Value: strings.ToLower(strings.TrimSpace(email)),
		}},
		Limit: 1,
	})
	if err != nil {
		return nil, err
	}
	if len(result.Documents) == 0 {
		return nil, nil
	}
	record := result.Documents[0]
	createdAt := record.CreatedAt.Format(time.RFC3339)
	return &User{ID: record.ID, Email: record.Metadata["email"].(string), CreatedAt: createdAt}, nil
}

// GetUserByID mengambil pengguna dari koleksi users.
func (r *Repository) GetUserByID(id string) (*User, error) {
	record, err := r.store.Get(context.Background(), collectionstore.UsersCollection, id)
	if errors.Is(err, collectionstore.ErrDocumentFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	email, _ := record.Metadata["email"].(string)
	return &User{ID: record.ID, Email: email, CreatedAt: record.CreatedAt.Format(time.RFC3339)}, nil
}

// DeleteUser menghapus akun untuk rollback pemetaan transaksi.
func (r *Repository) DeleteUser(id string) error {
	return r.store.Delete(context.Background(), collectionstore.UsersCollection, id)
}

// CreateOTP menyimpan kode baru bila cooldown untuk alamat tersebut sudah lewat.
func (r *Repository) CreateOTP(email, codeHash string, now, expiresAt time.Time, cooldown time.Duration) (int, error) {
	ctx := context.Background()
	expired, err := r.store.Search(ctx, collectionstore.OTPCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{{Field: "expires_at", Op: collectionstore.OpLessEq, Value: now.UnixNano()}},
		Limit:   100,
	})
	if err != nil {
		return 0, err
	}
	for _, record := range expired.Documents {
		_ = r.store.Delete(ctx, collectionstore.OTPCollection, record.ID)
	}
	existing, err := r.store.Get(ctx, collectionstore.OTPCollection, email)
	if err == nil {
		requested, _ := existing.Metadata["requested_at"].(int64)
		if now.UnixNano()-requested < cooldown.Nanoseconds() {
			remaining := time.Duration(requested + cooldown.Nanoseconds() - now.UnixNano()).Seconds()
			return int(remaining) + 1, nil
		}
		payload := []byte(codeHash)
		_ = r.store.Update(ctx, collectionstore.OTPCollection, email, collectionstore.DocumentPatch{
			Payload: &payload,
			Metadata: map[string]any{
				"code_hash":    codeHash,
				"expires_at":   expiresAt.UnixNano(),
				"requested_at": now.UnixNano(),
				"attempts":     int64(0),
			},
		})
		return 0, nil
	}
	if !errors.Is(err, collectionstore.ErrDocumentFound) {
		return 0, err
	}
	_, err = r.store.Insert(ctx, collectionstore.OTPCollection, collectionstore.Document{
		ID:          email,
		Payload:     []byte(codeHash),
		ContentType: "text/plain",
		Metadata: map[string]any{
			"code_hash":    codeHash,
			"expires_at":   expiresAt.UnixNano(),
			"requested_at": now.UnixNano(),
			"attempts":     int64(0),
		},
	})
	return 0, err
}

// GetOTP mengambil hash dan status percobaan kode yang masih tersimpan.
func (r *Repository) GetOTP(email string) (string, time.Time, int, error) {
	record, err := r.store.Get(context.Background(), collectionstore.OTPCollection, email)
	if errors.Is(err, collectionstore.ErrDocumentFound) {
		return "", time.Time{}, 0, sql.ErrNoRows
	}
	if err != nil {
		return "", time.Time{}, 0, err
	}
	codeHash := string(record.Payload)
	expiresAt, _ := record.Metadata["expires_at"].(int64)
	attempts, _ := record.Metadata["attempts"].(int64)
	return codeHash, time.Unix(0, expiresAt).UTC(), int(attempts), nil
}

// IncrementOTPAttempts mencatat tebakan salah bila kode belum diganti atau dipakai.
func (r *Repository) IncrementOTPAttempts(email, codeHash string) (int, error) {
	ctx := context.Background()
	record, err := r.store.Get(ctx, collectionstore.OTPCollection, email)
	if errors.Is(err, collectionstore.ErrDocumentFound) {
		return 0, sql.ErrNoRows
	}
	if err != nil {
		return 0, err
	}
	if string(record.Payload) != codeHash {
		return 0, sql.ErrNoRows
	}
	attempts, _ := record.Metadata["attempts"].(int64)
	attempts++
	if err := r.store.Update(ctx, collectionstore.OTPCollection, email, collectionstore.DocumentPatch{
		Metadata: map[string]any{"attempts": attempts},
	}); err != nil {
		return 0, err
	}
	return int(attempts), nil
}

// ConsumeOTP menghapus kode setelah berhasil diverifikasi.
func (r *Repository) ConsumeOTP(email, codeHash string, now time.Time) (bool, error) {
	ctx := context.Background()
	record, err := r.store.Get(ctx, collectionstore.OTPCollection, email)
	if errors.Is(err, collectionstore.ErrDocumentFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if string(record.Payload) != codeHash {
		return false, nil
	}
	expiresAt, _ := record.Metadata["expires_at"].(int64)
	if expiresAt <= now.UnixNano() {
		return false, nil
	}
	return true, r.store.Delete(ctx, collectionstore.OTPCollection, email)
}

// DeleteOTP menghapus kode yang gagal dikirim atau sudah dikunci.
func (r *Repository) DeleteOTP(email, codeHash string) error {
	record, err := r.store.Get(context.Background(), collectionstore.OTPCollection, email)
	if errors.Is(err, collectionstore.ErrDocumentFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if string(record.Payload) != codeHash {
		return nil
	}
	return r.store.Delete(context.Background(), collectionstore.OTPCollection, email)
}

func isMissingOTP(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || errors.Is(err, collectionstore.ErrDocumentFound)
}
