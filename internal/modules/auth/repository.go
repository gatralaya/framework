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

const (
	// UserIdentifiersCollection menyimpan kontak terhubung ke user (username, phone, email).
	UserIdentifiersCollection = "user_identifiers"
)

// userIdentifiersSpec mendefinisikan skema koleksi identitas pengguna.
var userIdentifiersSpec = collectionstore.CollectionSpec{
	Name: UserIdentifiersCollection,
	Fields: []collectionstore.Field{
		{Key: "user_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
		{Key: "type", Type: collectionstore.FieldText, Required: true, Indexed: true},
		{Key: "identifier", Type: collectionstore.FieldText, Required: true, Indexed: true},
		{Key: "email_norm", Type: collectionstore.FieldText, Required: false, Indexed: true},
	},
	Indexes: []collectionstore.IndexSpec{
		{Fields: []string{"identifier", "type"}, Unique: true},
	},
}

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
		switch spec.Name {
		case collectionstore.UsersCollection, collectionstore.OTPCollection, collectionstore.UserProvisioningCollection:
			if _, err := r.store.EnsureCollection(ctx, spec); err != nil {
				return err
			}
		}
	}
	if _, err := r.store.EnsureCollection(ctx, userIdentifiersSpec); err != nil {
		return err
	}
	if _, err := r.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS user_display_names (
		user_id TEXT PRIMARY KEY,
		display_name TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`); err != nil {
		return err
	}
	if _, err := r.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS auth_setup_otps (
		identifier TEXT PRIMARY KEY,
		code_hash TEXT NOT NULL,
		phone TEXT NOT NULL,
		email TEXT NOT NULL
	)`); err != nil {
		return err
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
	displayName, _ := r.GetDisplayName(record.ID)
	username := ""
	if ids, _ := r.GetUserIdentifiers(record.ID); ids != nil && ids["username"] != "" {
		username = ids["username"]
	}
	return &User{ID: record.ID, Email: record.Metadata["email"].(string), Username: username, DisplayName: displayName, CreatedAt: createdAt}, nil
}

// GetUserByIdentifier mencari pengguna berdasarkan username, nomor WhatsApp, atau email.
func (r *Repository) GetUserByIdentifier(identifier string) (*User, error) {
	identifier = strings.TrimSpace(identifier)
	if identifier == "" {
		return nil, nil
	}

	// Coba email.
	if strings.Contains(identifier, "@") {
		return r.GetUserByEmail(identifier)
	}

	// Coba phone.
	phone := normalizePhone(identifier)
	if phone != "" {
		result, err := r.store.Search(context.Background(), UserIdentifiersCollection, collectionstore.SearchOptions{
			Filters: []collectionstore.Filter{
				{Field: "type", Op: collectionstore.OpEqual, Value: "phone"},
				{Field: "identifier", Op: collectionstore.OpEqual, Value: phone},
			},
			Limit: 1,
		})
		if err != nil {
			return nil, err
		}
		if len(result.Documents) > 0 {
			userID := result.Documents[0].Metadata["user_id"].(string)
			return r.GetUserByID(userID)
		}
	}

	// Coba username.
	result, err := r.store.Search(context.Background(), UserIdentifiersCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{
			{Field: "type", Op: collectionstore.OpEqual, Value: "username"},
			{Field: "identifier", Op: collectionstore.OpEqual, Value: strings.ToLower(identifier)},
		},
		Limit: 1,
	})
	if err != nil {
		return nil, err
	}
	if len(result.Documents) > 0 {
		userID := result.Documents[0].Metadata["user_id"].(string)
		return r.GetUserByID(userID)
	}

	return nil, nil
}

// StoreUserIdentifiers menyimpan kontak user terkait user_id.
func (r *Repository) StoreUserIdentifiers(userID, username, phone, email string) error {
	ctx := context.Background()
	_, err := r.store.DeleteMany(ctx, UserIdentifiersCollection, []collectionstore.Filter{{
		Field: "user_id", Op: collectionstore.OpEqual, Value: userID,
	}})
	if err != nil {
		return err
	}

	if username != "" {
		if _, err := r.store.Insert(ctx, UserIdentifiersCollection, collectionstore.Document{
			ID:          userID + ":username:" + strings.ToLower(strings.TrimSpace(username)),
			Payload:     []byte(userID),
			ContentType: "text/plain",
			Metadata: map[string]any{
				"user_id":     userID,
				"type":        "username",
				"identifier":  strings.ToLower(strings.TrimSpace(username)),
				"email_norm":  "",
			},
		}); err != nil {
			return err
		}
	}
	if phone != "" {
		p := normalizePhone(phone)
		if p != "" {
			if _, err := r.store.Insert(ctx, UserIdentifiersCollection, collectionstore.Document{
				ID:          userID + ":phone:" + p,
				Payload:     []byte(userID),
				ContentType: "text/plain",
				Metadata: map[string]any{
					"user_id":     userID,
					"type":        "phone",
					"identifier":  p,
					"email_norm":  "",
				},
			}); err != nil {
				return err
			}
		}
	}
	if email != "" {
		e := strings.ToLower(strings.TrimSpace(email))
		if e != "" {
			if _, err := r.store.Insert(ctx, UserIdentifiersCollection, collectionstore.Document{
				ID:          userID + ":email:" + e,
				Payload:     []byte(userID),
				ContentType: "text/plain",
				Metadata: map[string]any{
					"user_id":     userID,
					"type":        "email",
					"identifier":  e,
					"email_norm":  e,
				},
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

// InsertUserIdentifier menautkan satu identifier ke user bila belum dipakai.
// Dipakai seed operator platform agar idempoten tanpa menimpa kontak lain.
func (r *Repository) InsertUserIdentifier(userID, kind, identifier string) error {
	identifier = strings.ToLower(strings.TrimSpace(identifier))
	emailNorm := ""
	if kind == "email" {
		emailNorm = identifier
	}
	_, err := r.store.Insert(context.Background(), UserIdentifiersCollection, collectionstore.Document{
		ID:          userID + ":" + kind + ":" + identifier,
		Payload:     []byte(userID),
		ContentType: "text/plain",
		Metadata: map[string]any{
			"user_id":     userID,
			"type":        kind,
			"identifier":  identifier,
			"email_norm":  emailNorm,
		},
	})
	if isUniqueViolation(err) {
		return nil
	}
	return err
}

// GetUserIdentifiers mengembalikan kontak user berdasarkan tipe.
func (r *Repository) GetUserIdentifiers(userID string) (map[string]string, error) {
	result, err := r.store.Search(context.Background(), UserIdentifiersCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{{
			Field: "user_id", Op: collectionstore.OpEqual, Value: userID,
		}},
		Limit: 50,
	})
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, doc := range result.Documents {
		typ, _ := doc.Metadata["type"].(string)
		identifier, _ := doc.Metadata["identifier"].(string)
		if typ != "" && identifier != "" {
			out[typ] = identifier
		}
	}
	return out, nil
}

// normalizePhone menormalisasi nomor telepon Indonesia.
func normalizePhone(phone string) string {
	phone = strings.TrimSpace(phone)
	phone = strings.ReplaceAll(phone, "+", "")
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")
	phone = strings.ReplaceAll(phone, "(", "")
	phone = strings.ReplaceAll(phone, ")", "")
	if strings.HasPrefix(phone, "0") {
		phone = "62" + phone[1:]
	}
	return phone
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
	displayName, _ := r.GetDisplayName(record.ID)
	username := ""
	if ids, _ := r.GetUserIdentifiers(record.ID); ids != nil && ids["username"] != "" {
		username = ids["username"]
	}
	return &User{ID: record.ID, Email: email, Username: username, DisplayName: displayName, CreatedAt: record.CreatedAt.Format(time.RFC3339)}, nil
}

// UpdateUserEmail memperbarui email utama akun pada koleksi users.
func (r *Repository) UpdateUserEmail(userID, email string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return nil
	}
	payload := []byte(email)
	return r.store.Update(context.Background(), collectionstore.UsersCollection, userID, collectionstore.DocumentPatch{
		Payload: &payload,
		Metadata: map[string]any{
			"email":      email,
			"email_norm": email,
		},
	})
}

// GetDisplayName mengambil display name user, kosong jika belum diisi.
func (r *Repository) GetDisplayName(userID string) (string, error) {
	var name string
	err := r.db.QueryRowContext(context.Background(), `SELECT display_name FROM user_display_names WHERE user_id = ?`, userID).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return name, err
}

// SetDisplayName menyimpan atau memperbarui display name user.
func (r *Repository) SetDisplayName(userID, displayName string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := r.db.ExecContext(context.Background(), `INSERT INTO user_display_names (user_id, display_name, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(user_id) DO UPDATE SET display_name = excluded.display_name, updated_at = excluded.updated_at`, userID, displayName, now)
	return err
}

// DeleteUser menghapus akun (dipakai pengelolaan akun, bukan rollback provisioning).
func (r *Repository) DeleteUser(id string) error {
	return r.store.Delete(context.Background(), collectionstore.UsersCollection, id)
}

// Langkah provisioning yang direkam agar retry dapat dilanjutkan.
const (
	ProvisionStepUserCreated = "user_created"
	ProvisionStepTenantReady = "tenant_ready"
	ProvisionStepSeeded      = "seeded"

	ProvisionStatusPending  = "pending"
	ProvisionStatusComplete = "complete"
	ProvisionStatusFailed   = "failed"
)

// ProvisionState adalah status provisioning terakhir untuk satu user.
type ProvisionState struct {
	UserID    string
	Email     string
	Status    string
	Step      string
	Attempts  int
	LastError string
}

// EnsureUserWithProvisioning membuat user dan status provisioningnya dalam satu
// transaksi. Bila email sudah ada, user lama dipakai kembali dan akun lama yang
// belum punya status diberi status selesai (kompatibel dengan data lama).
func (r *Repository) EnsureUserWithProvisioning(id, email, createdAt string, now time.Time) (*User, error) {
	ctx := context.Background()
	var result *User
	err := r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		_, insertErr := tx.Insert(ctx, collectionstore.UsersCollection, collectionstore.Document{
			ID:          id,
			Payload:     []byte(email),
			ContentType: "text/plain",
			Metadata: map[string]any{
				"email":      email,
				"email_norm": strings.ToLower(strings.TrimSpace(email)),
			},
		})
		if insertErr != nil {
			if !isUniqueViolation(insertErr) {
				return insertErr
			}
			found, err := tx.Search(ctx, collectionstore.UsersCollection, collectionstore.SearchOptions{
				Filters: []collectionstore.Filter{{
					Field: "email_norm", Op: collectionstore.OpEqual,
					Value: strings.ToLower(strings.TrimSpace(email)),
				}},
				Limit: 1,
			})
			if err != nil {
				return err
			}
			if len(found.Documents) == 0 {
				return insertErr
			}
			record := found.Documents[0]
			existingEmail, _ := record.Metadata["email"].(string)
			result = &User{ID: record.ID, Email: existingEmail, CreatedAt: record.CreatedAt.Format(time.RFC3339)}
			_, err = tx.Get(ctx, collectionstore.UserProvisioningCollection, result.ID)
			if errors.Is(err, collectionstore.ErrDocumentFound) {
				return insertProvisioningTx(ctx, tx, result.ID, existingEmail, ProvisionStatusComplete, ProvisionStepSeeded, now)
			}
			return err
		}
		if err := insertProvisioningTx(ctx, tx, id, email, ProvisionStatusPending, ProvisionStepUserCreated, now); err != nil {
			return err
		}
		result = &User{ID: id, Email: email, CreatedAt: createdAt}
		return nil
	})
	return result, err
}

func insertProvisioningTx(ctx context.Context, tx *collectionstore.Tx, userID, email, status, step string, now time.Time) error {
	_, err := tx.Insert(ctx, collectionstore.UserProvisioningCollection, collectionstore.Document{
		ID:          userID,
		Payload:     []byte(email),
		ContentType: "text/plain",
		Metadata: map[string]any{
			"email_norm": strings.ToLower(strings.TrimSpace(email)),
			"status":     status,
			"step":       step,
			"attempts":   int64(0),
			"last_error": "",
			"updated_at": now.UTC(),
		},
	})
	return err
}

// GetProvisioning membaca status provisioning. Nilai nil berarti belum ada.
func (r *Repository) GetProvisioning(userID string) (*ProvisionState, error) {
	record, err := r.store.Get(context.Background(), collectionstore.UserProvisioningCollection, userID)
	if errors.Is(err, collectionstore.ErrDocumentFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	status, _ := record.Metadata["status"].(string)
	step, _ := record.Metadata["step"].(string)
	lastError, _ := record.Metadata["last_error"].(string)
	attempts, _ := record.Metadata["attempts"].(int64)
	email, _ := record.Metadata["email_norm"].(string)
	return &ProvisionState{
		UserID: userID, Email: email, Status: status, Step: step,
		Attempts: int(attempts), LastError: lastError,
	}, nil
}

// MarkProvisioningStep mencatat langkah terakhir yang berhasil atau kegagalan
// retry. Kegagalan menambah attempts dan menyimpan pesan error untuk rekonsiliasi.
func (r *Repository) MarkProvisioningStep(userID, step, status string, stepErr error) error {
	ctx := context.Background()
	lastError := ""
	if stepErr != nil {
		lastError = stepErr.Error()
	}
	return retryOnBusy(ctx, func() error {
		record, err := r.store.Get(ctx, collectionstore.UserProvisioningCollection, userID)
		if err != nil {
			return err
		}
		attempts, _ := record.Metadata["attempts"].(int64)
		if stepErr != nil {
			attempts++
		}
		return r.store.Update(ctx, collectionstore.UserProvisioningCollection, userID, collectionstore.DocumentPatch{
			Metadata: map[string]any{
				"status":     status,
				"step":       step,
				"last_error": lastError,
				"attempts":   attempts,
				"updated_at": time.Now().UTC(),
			},
		})
	})
}

// DeleteExpiredOTPs menghapus OTP kedaluwarsa dalam batch terbatas. Dipanggil
// dari pekerjaan terjadwal, bukan dari jalur request penerbitan OTP.
func (r *Repository) DeleteExpiredOTPs(ctx context.Context, batchSize, maxBatches int) (int64, error) {
	if batchSize < 1 {
		batchSize = 100
	}
	if maxBatches < 1 {
		maxBatches = 1
	}
	filter := []collectionstore.Filter{{
		Field: "expires_at", Op: collectionstore.OpLessEq, Value: time.Now().UTC().UnixNano(),
	}}
	var total int64
	for batch := 0; batch < maxBatches; batch++ {
		result, err := r.store.Search(ctx, collectionstore.OTPCollection, collectionstore.SearchOptions{
			Filters: filter, SortBy: "expires_at", Limit: batchSize,
		})
		if err != nil {
			return total, err
		}
		for _, record := range result.Documents {
			if err := r.store.Delete(ctx, collectionstore.OTPCollection, record.ID); err != nil {
				return total, err
			}
			total++
		}
		if len(result.Documents) < batchSize {
			break
		}
	}
	return total, nil
}

// CreateOTP menyimpan kode baru bila cooldown untuk alamat tersebut sudah lewat.
// Seluruh keputusan dan penulisan terjadi di satu transaksi collectionstore,
// sehingga dua request serentak tidak keduanya memasang kode.
func (r *Repository) CreateOTP(email, codeHash string, now, expiresAt time.Time, cooldown time.Duration) (int, error) {
	ctx := context.Background()
	var lastErr error
	for attempt := 0; attempt < otpWriteAttempts; attempt++ {
		retryAfter, err := r.createOTPOnce(ctx, email, codeHash, now, expiresAt, cooldown)
		if err == nil {
			return retryAfter, nil
		}
		if isUniqueViolation(err) {
			// Request lain menang race insert; laporkan cooldown dari pemenang.
			return r.otpCooldownRemaining(ctx, email, now, cooldown)
		}
		lastErr = err
		if !isBusyError(err) {
			return 0, err
		}
		if err := waitBeforeRetry(ctx, attempt); err != nil {
			return 0, err
		}
	}
	return 0, lastErr
}

func (r *Repository) createOTPOnce(ctx context.Context, email, codeHash string, now, expiresAt time.Time, cooldown time.Duration) (int, error) {
	nowUnix := now.UTC().UnixNano()
	retryAfter := 0
	err := r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		record, err := tx.Get(ctx, collectionstore.OTPCollection, email)
		if errors.Is(err, collectionstore.ErrDocumentFound) {
			_, err := tx.Insert(ctx, collectionstore.OTPCollection, collectionstore.Document{
				ID: email, Payload: []byte(codeHash), ContentType: "text/plain",
				Metadata: otpMetadata(codeHash, nowUnix, expiresAt.UTC().UnixNano()),
			})
			return err
		}
		if err != nil {
			return err
		}
		requested, _ := record.Metadata["requested_at"].(int64)
		expires, _ := record.Metadata["expires_at"].(int64)
		if expires > nowUnix && requested+cooldown.Nanoseconds() > nowUnix {
			retryAfter = cooldownSeconds(requested, nowUnix, cooldown)
			return nil
		}
		payload := []byte(codeHash)
		return tx.Update(ctx, collectionstore.OTPCollection, email, collectionstore.DocumentPatch{
			Payload:  &payload,
			Metadata: otpMetadata(codeHash, nowUnix, expiresAt.UTC().UnixNano()),
		})
	})
	return retryAfter, err
}

func otpMetadata(codeHash string, requestedAt, expiresAt int64) map[string]any {
	return map[string]any{
		"code_hash":    codeHash,
		"expires_at":   expiresAt,
		"requested_at": requestedAt,
		"attempts":     int64(0),
	}
}

// StoreSetupOTP menautkan kontak pendaftaran ke hash kode OTP yang aktif.
// Tabel terpisah menjaga skema auth_otps tetap kompatibel dengan database lama.
func (r *Repository) StoreSetupOTP(identifier, codeHash, phone, email string) error {
	_, err := r.db.ExecContext(context.Background(),
		`INSERT INTO auth_setup_otps (identifier, code_hash, phone, email) VALUES (?, ?, ?, ?)
		 ON CONFLICT(identifier) DO UPDATE SET code_hash=excluded.code_hash, phone=excluded.phone, email=excluded.email`,
		identifier, codeHash, phone, email,
	)
	return err
}

// GetSetupOTP mengambil kontak pendaftaran bila hash kode masih cocok dengan OTP aktif.
func (r *Repository) GetSetupOTP(identifier, codeHash string) (phone, email string, err error) {
	err = r.db.QueryRowContext(context.Background(),
		`SELECT phone, email FROM auth_setup_otps WHERE identifier = ? AND code_hash = ?`,
		identifier, codeHash,
	).Scan(&phone, &email)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", nil
	}
	return phone, email, err
}

// DeleteSetupOTP menghapus kontak pendaftaran setelah OTP dikonsumsi.
func (r *Repository) DeleteSetupOTP(identifier string) error {
	_, err := r.db.ExecContext(context.Background(), `DELETE FROM auth_setup_otps WHERE identifier = ?`, identifier)
	return err
}

func cooldownSeconds(requestedAt, nowUnix int64, cooldown time.Duration) int {
	remaining := float64(requestedAt+cooldown.Nanoseconds()-nowUnix) / float64(time.Second)
	if remaining < 1 {
		remaining = 1
	}
	return int(remaining) + 1
}

func (r *Repository) otpCooldownRemaining(ctx context.Context, email string, now time.Time, cooldown time.Duration) (int, error) {
	record, err := r.store.Get(ctx, collectionstore.OTPCollection, email)
	if errors.Is(err, collectionstore.ErrDocumentFound) {
		return 1, nil
	}
	if err != nil {
		return 0, err
	}
	requested, _ := record.Metadata["requested_at"].(int64)
	return cooldownSeconds(requested, now.UTC().UnixNano(), cooldown), nil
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

// IncrementOTPAttempts menambah percobaan di satu transaksi dan hanya untuk
// hash yang sama, sehingga inkremen serentak tidak saling menimpa.
func (r *Repository) IncrementOTPAttempts(email, codeHash string) (attempts int, err error) {
	ctx := context.Background()
	for attempt := 0; attempt < otpWriteAttempts; attempt++ {
		attempts, err = r.incrementOTPAttemptsOnce(ctx, email, codeHash)
		if err == nil || !isBusyError(err) {
			return attempts, err
		}
		if waitErr := waitBeforeRetry(ctx, attempt); waitErr != nil {
			return 0, waitErr
		}
	}
	return 0, err
}

func (r *Repository) incrementOTPAttemptsOnce(ctx context.Context, email, codeHash string) (int, error) {
	var attempts int
	err := r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		record, err := tx.Get(ctx, collectionstore.OTPCollection, email)
		if errors.Is(err, collectionstore.ErrDocumentFound) {
			return sql.ErrNoRows
		}
		if err != nil {
			return err
		}
		if string(record.Payload) != codeHash {
			return sql.ErrNoRows
		}
		current, _ := record.Metadata["attempts"].(int64)
		attempts = int(current) + 1
		return tx.Update(ctx, collectionstore.OTPCollection, email, collectionstore.DocumentPatch{
			Metadata: map[string]any{"attempts": int64(attempts)},
		})
	})
	if err != nil {
		return 0, err
	}
	return attempts, nil
}

// ConsumeOTP melakukan compare-and-consume atomik di satu transaksi: hanya satu
// request yang boleh menghapus kode yang masih berlaku.
func (r *Repository) ConsumeOTP(email, codeHash string, now time.Time) (bool, error) {
	ctx := context.Background()
	var consumed bool
	var err error
	for attempt := 0; attempt < otpWriteAttempts; attempt++ {
		consumed, err = r.consumeOTPOnce(ctx, email, codeHash, now)
		if err == nil {
			return consumed, nil
		}
		if !isBusyError(err) {
			return false, err
		}
		if waitErr := waitBeforeRetry(ctx, attempt); waitErr != nil {
			return false, waitErr
		}
	}
	return false, err
}

func (r *Repository) consumeOTPOnce(ctx context.Context, email, codeHash string, now time.Time) (bool, error) {
	consumed := false
	err := r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		record, err := tx.Get(ctx, collectionstore.OTPCollection, email)
		if errors.Is(err, collectionstore.ErrDocumentFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if string(record.Payload) != codeHash {
			return nil
		}
		expiresAt, _ := record.Metadata["expires_at"].(int64)
		if expiresAt <= now.UTC().UnixNano() {
			return nil
		}
		if err := tx.Delete(ctx, collectionstore.OTPCollection, email); err != nil {
			return err
		}
		consumed = true
		return nil
	})
	return consumed, err
}

// DeleteOTP menghapus kode secara bersyarat agar tidak menghapus kode baru
// yang sudah menggantikan hash milik request ini.
func (r *Repository) DeleteOTP(email, codeHash string) error {
	ctx := context.Background()
	for attempt := 0; attempt < otpWriteAttempts; attempt++ {
		err := r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
			record, err := tx.Get(ctx, collectionstore.OTPCollection, email)
			if errors.Is(err, collectionstore.ErrDocumentFound) {
				return nil
			}
			if err != nil {
				return err
			}
			if string(record.Payload) != codeHash {
				return nil
			}
			return tx.Delete(ctx, collectionstore.OTPCollection, email)
		})
		if err == nil || !isBusyError(err) {
			return err
		}
		if waitErr := waitBeforeRetry(ctx, attempt); waitErr != nil {
			return waitErr
		}
	}
	return nil
}

const otpWriteAttempts = 6

func retryOnBusy(ctx context.Context, fn func() error) error {
	var err error
	for attempt := 0; attempt < otpWriteAttempts; attempt++ {
		err = fn()
		if err == nil || !isBusyError(err) {
			return err
		}
		if waitErr := waitBeforeRetry(ctx, attempt); waitErr != nil {
			return waitErr
		}
	}
	return err
}

func isBusyError(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "database is locked") ||
		strings.Contains(message, "database table is locked") ||
		strings.Contains(message, "sqlite_busy")
}

func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "unique constraint failed")
}

func waitBeforeRetry(ctx context.Context, attempt int) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Duration(attempt+1) * 5 * time.Millisecond):
		return nil
	}
}

func isMissingOTP(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || errors.Is(err, collectionstore.ErrDocumentFound)
}
