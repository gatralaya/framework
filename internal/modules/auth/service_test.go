package auth

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log"
	"path/filepath"
	"testing"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/modules/tasks"
	_ "modernc.org/sqlite"
)

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatalf("buka db: %v", err)
	}
	if err := NewRepository(db).RunMigrations(); err != nil {
		t.Fatalf("migrasi: %v", err)
	}
	if err := tasks.NewRepository(db).EnsureCollections(); err != nil {
		t.Fatalf("migrasi tasks: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func stubOTPSender(t *testing.T, fail bool) map[string]string {
	t.Helper()
	t.Setenv("APP_ENV", "development")
	t.Setenv("GATRA_DEV", "")
	t.Setenv("MAILER_ENABLED", "false")
	t.Setenv("MAILER_PROVIDER", "log")
	sent := make(map[string]string)
	previous := sendOTPEmail
	sendOTPEmail = func(to, code, _ string) error {
		if fail {
			return errors.New("SMTP unavailable")
		}
		sent[to] = code
		return nil
	}
	t.Cleanup(func() { sendOTPEmail = previous })
	return sent
}

func TestCapacityRefusalHasNoOTPAccountOrSessionSideEffects(t *testing.T) {
	sent := stubOTPSender(t, false)
	db := testDB(t)
	service := NewService(NewRepository(db), "test-secret")
	service.SetAdmissionChecker(func() bool { return true })

	if _, _, _, err := service.RequestOTP("blocked@example.com", "id"); !errors.Is(err, ErrCapacityFull) {
		t.Fatalf("RequestOTP capacity err = %v, want ErrCapacityFull", err)
	}
	if sent["blocked@example.com"] != "" {
		t.Fatal("capacity refusal still sent an OTP")
	}

	if _, _, err := service.VerifyOTPAndLogin("blocked@example.com", "123456", "id"); !errors.Is(err, ErrCapacityFull) {
		t.Fatalf("VerifyOTPAndLogin capacity err = %v, want ErrCapacityFull", err)
	}
	user, err := NewRepository(db).GetUserByEmail("blocked@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if user != nil {
		t.Fatal("capacity refusal created or changed an account")
	}
}

func TestOTPLoginCreatesPasswordlessUserAndSession(t *testing.T) {
	sent := stubOTPSender(t, false)
	db := testDB(t)
	if err := NewRepository(db).CreateUserFromStore("joni-id", "joni@example.com"); err != nil {
		t.Fatalf("daftar user: %v", err)
	}
	service := NewService(NewRepository(db), "test-secret")

	_, devCode, retryAfter, err := service.RequestOTP(" Joni@Example.com ", "id")
	if err != nil || retryAfter != 0 {
		t.Fatalf("request OTP: code=%q retry=%d err=%v", devCode, retryAfter, err)
	}
	code := sent["joni@example.com"]
	if len(code) != 6 || devCode != "" {
		t.Fatalf("OTP yang dikirim tidak valid: sent=%q dev=%q", code, devCode)
	}

	_, res, err := service.VerifyOTPAndLogin("JONI@example.com", code, "id")
	if err != nil {
		t.Fatalf("verifikasi: %v", err)
	}
	if res.User.Email != "joni@example.com" || res.User.ID == "" || res.Token == "" {
		t.Fatalf("respons auth tidak lengkap: %+v", res)
	}
	if _, err := db.Exec(`SELECT password_hash FROM users WHERE id = ?`, res.User.ID); err == nil {
		t.Fatal("skema users masih menyimpan password_hash")
	}
	if _, _, err := service.VerifyOTPAndLogin("joni@example.com", code, "id"); !errors.Is(err, ErrOTPExpired) {
		t.Fatalf("OTP kedua kali = %v, harap ErrOTPExpired", err)
	}
}

func TestOTPLoginDoesNotAutoSetDisplayNameFromEmail(t *testing.T) {
	sent := stubOTPSender(t, false)
	db := testDB(t)
	if err := NewRepository(db).CreateUserFromStore("joni-id", "joni@example.com"); err != nil {
		t.Fatalf("daftar user: %v", err)
	}
	service := NewService(NewRepository(db), "test-secret")

	if _, _, _, err := service.RequestOTP("Joni@Example.com", "id"); err != nil {
		t.Fatalf("request OTP: %v", err)
	}
	code := sent["joni@example.com"]

	_, res, err := service.VerifyOTPAndLogin("JONI@example.com", code, "id")
	if err != nil {
		t.Fatalf("verifikasi: %v", err)
	}

	if res.User.DisplayName != "" {
		t.Fatalf("display name tidak boleh di-set otomatis dari email setelah login: got %q, want empty", res.User.DisplayName)
	}
}

func TestOTPLoginDoesNotSeedTasksForExistingUser(t *testing.T) {
	sent := stubOTPSender(t, false)
	db := testDB(t)
	existingTask, err := tasks.NewService(tasks.NewRepository(db)).CreateTask("existing-user", "Existing work")
	if err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)
	store := collectionstore.New(db)
	if _, err := store.Insert(context.Background(), collectionstore.UsersCollection, collectionstore.Document{
		ID: "existing-user", Payload: []byte("existing@example.com"), ContentType: "text/plain",
		Metadata: map[string]any{"email": "existing@example.com", "email_norm": "existing@example.com"},
	}); err != nil {
		t.Fatal(err)
	}
	service := NewService(repo, "test-secret")
	if _, _, _, err := service.RequestOTP("existing@example.com", "id"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := service.VerifyOTPAndLogin("existing@example.com", sent["existing@example.com"], "id"); err != nil {
		t.Fatal(err)
	}

	initialTasks, err := tasks.NewRepository(db).ListTasks("existing-user")
	if err != nil || len(initialTasks) != 1 {
		t.Fatalf("existing user's tasks = %d, err=%v; want only the existing task", len(initialTasks), err)
	}
	if initialTasks[0].ID != existingTask.ID || initialTasks[0].Title != existingTask.Title ||
		initialTasks[0].Status != existingTask.Status {
		t.Fatalf("existing user's task changed during login: got %+v, want %+v", initialTasks[0], existingTask)
	}
	processed, err := tasks.ProcessStatusOutboxBatch(context.Background(), db, 50)
	if err != nil {
		t.Fatal(err)
	}
	if processed != 0 {
		t.Fatalf("existing account produced %d synthetic status events; want none", processed)
	}
}

func TestOTPResendCooldownAndAttemptLock(t *testing.T) {
	sent := stubOTPSender(t, false)
	t.Setenv("OTP_MAX_ATTEMPTS", "2")
	db := testDB(t)
	if err := NewRepository(db).CreateUserFromStore("otp-id", "otp@example.com"); err != nil {
		t.Fatalf("daftar user: %v", err)
	}
	service := NewService(NewRepository(db), "test-secret")
	email := "otp@example.com"

	_, _, _, err := service.RequestOTP(email, "en")
	if err != nil {
		t.Fatalf("request OTP: %v", err)
	}
	if _, _, retryAfter, err := service.RequestOTP(email, "en"); !errors.Is(err, ErrOTPTooFrequent) || retryAfter <= 0 {
		t.Fatalf("request kedua: retry=%d err=%v", retryAfter, err)
	}

	code := sent[email]
	wrong := "000000"
	if code == wrong {
		wrong = "000001"
	}
	secondWrong := "000002"
	if code == secondWrong {
		secondWrong = "000003"
	}
	if _, _, err := service.VerifyOTPAndLogin(email, wrong, "id"); !errors.Is(err, ErrOTPInvalid) {
		t.Fatalf("tebakan salah pertama = %v", err)
	}
	if _, _, err := service.VerifyOTPAndLogin(email, secondWrong, "id"); !errors.Is(err, ErrOTPLocked) {
		t.Fatalf("tebakan salah kedua = %v", err)
	}
	if _, _, err := service.VerifyOTPAndLogin(email, code, "id"); !errors.Is(err, ErrOTPExpired) {
		t.Fatalf("kode setelah terkunci = %v, harap ErrOTPExpired", err)
	}
}

func TestOTPExpiryAndDeliveryFailure(t *testing.T) {
	t.Run("expired", func(t *testing.T) {
		sent := stubOTPSender(t, false)
		t.Setenv("OTP_TTL", "1ms")
		db := testDB(t)
		if err := NewRepository(db).CreateUserFromStore("expired-id", "expired@example.com"); err != nil {
			t.Fatalf("daftar user: %v", err)
		}
		service := NewService(NewRepository(db), "test-secret")
		email := "expired@example.com"
		if _, _, _, err := service.RequestOTP(email, "id"); err != nil {
			t.Fatalf("request OTP: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
		if _, _, err := service.VerifyOTPAndLogin(email, sent[email], "id"); !errors.Is(err, ErrOTPExpired) {
			t.Fatalf("verify expired = %v", err)
		}
	})

	t.Run("email gagal dikirim", func(t *testing.T) {
		stubOTPSender(t, true)
		db := testDB(t)
		if err := NewRepository(db).CreateUserFromStore("fail-id", "fail@example.com"); err != nil {
			t.Fatalf("daftar user: %v", err)
		}
		repo := NewRepository(db)
		service := NewService(repo, "test-secret")
		if _, _, _, err := service.RequestOTP("fail@example.com", "id"); !errors.Is(err, ErrOTPSendFailed) {
			t.Fatalf("request OTP = %v, harap ErrOTPSendFailed", err)
		}
		if _, _, _, err := repo.GetOTP("fail@example.com"); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("OTP setelah email gagal = %v, harap tidak tersimpan", err)
		}
	})
}

func TestOTPRejectsInvalidEmail(t *testing.T) {
	service := NewService(NewRepository(testDB(t)), "test-secret")
	if _, _, _, err := service.RequestOTP("bukan-email", "id"); !errors.Is(err, ErrUserNotRegistered) {
		t.Fatalf("request email invalid = %v", err)
	}
}

func TestOTPRequiresSMTPWithoutExplicitDevMode(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("GATRA_DEV", "")
	t.Setenv("MAILER_ENABLED", "false")
	t.Setenv("MAILER_PROVIDER", "log")
	t.Setenv("MAILER_SMTP_HOST", "")
	t.Setenv("MAILER_SMTP_USER", "")
	t.Setenv("MAILER_SMTP_PASS", "")
	previous := sendOTPEmail
	sendOTPEmail = sendOTPEmailSMTP
	t.Cleanup(func() { sendOTPEmail = previous })

	db := testDB(t)
	if err := NewRepository(db).CreateUserFromStore("production-id", "production@example.com"); err != nil {
		t.Fatalf("daftar user: %v", err)
	}
	service := NewService(NewRepository(db), "test-secret")
	_, devCode, _, err := service.RequestOTP("production@example.com", "id")
	if !errors.Is(err, ErrOTPSendFailed) || devCode != "" {
		t.Fatalf("request tanpa SMTP di production: code=%q err=%v", devCode, err)
	}
}

func TestNormalizeSMTPPasswordRemovesAppPasswordSpaces(t *testing.T) {
	if got := normalizeSMTPPassword("ippl wcne\tdewx rsoe"); got != "ipplwcnedewxrsoe" {
		t.Fatalf("password normalized = %q", got)
	}
}

func TestDevelopmentOTPWithSMTPSendsEmail(t *testing.T) {
	t.Setenv("GATRA_DEV", "1")
	t.Setenv("MAILER_ENABLED", "true")
	t.Setenv("MAILER_PROVIDER", "smtp")
	t.Setenv("MAILER_SMTP_HOST", "smtp.example.com")
	t.Setenv("MAILER_SMTP_USER", "mailer@example.com")
	t.Setenv("MAILER_SMTP_PASS", "password")

	sent := false
	previousSender := sendOTPEmail
	sendOTPEmail = func(string, string, string) error {
		sent = true
		return nil
	}
	t.Cleanup(func() { sendOTPEmail = previousSender })

	var output bytes.Buffer
	previousOutput := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(previousOutput) })

	db := testDB(t)
	if err := NewRepository(db).CreateUserFromStore("dev-id", "dev@example.com"); err != nil {
		t.Fatalf("daftar user: %v", err)
	}
	service := NewService(NewRepository(db), "test-secret")
	_, code, retryAfter, err := service.RequestOTP("dev@example.com", "id")
	if err != nil || retryAfter != 0 {
		t.Fatalf("request OTP: code=%q retry=%d err=%v", code, retryAfter, err)
	}
	if !sent {
		t.Fatal("OTP email sender tidak dipanggil meski SMTP dikonfigurasi")
	}
	if len(code) != 6 {
		t.Fatalf("development code harus tetap dikembalikan saat SMTP aktif: %q", code)
	}
}

func TestDevelopmentOTPEmailFailureFallsBackToDevCode(t *testing.T) {
	t.Setenv("GATRA_DEV", "1")
	t.Setenv("MAILER_ENABLED", "true")
	t.Setenv("MAILER_PROVIDER", "smtp")
	t.Setenv("MAILER_SMTP_HOST", "smtp.example.com")
	t.Setenv("MAILER_SMTP_USER", "mailer@example.com")
	t.Setenv("MAILER_SMTP_PASS", "password")

	previousSender := sendOTPEmail
	sendOTPEmail = func(string, string, string) error {
		return errors.New("mock SMTP daily sending limit exceeded")
	}
	t.Cleanup(func() { sendOTPEmail = previousSender })

	db := testDB(t)
	if err := NewRepository(db).CreateUserFromStore("dev-id", "dev@example.com"); err != nil {
		t.Fatalf("daftar user: %v", err)
	}
	service := NewService(NewRepository(db), "test-secret")
	_, code, retryAfter, err := service.RequestOTP("dev@example.com", "id")
	if err != nil || retryAfter != 0 {
		t.Fatalf("request OTP: code=%q retry=%d err=%v", code, retryAfter, err)
	}
	if len(code) != 6 {
		t.Fatalf("dev code harus tetap dikembalikan saat SMTP gagal: %q", code)
	}
	if _, _, err := service.VerifyOTPAndLogin("dev@example.com", code, "id"); err != nil {
		t.Fatalf("dev code harus tetap valid setelah email gagal: %v", err)
	}
}

func TestLegacyTablesAreReplacedWithoutDataMigration(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "legacy.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`CREATE TABLE users (
		id TEXT PRIMARY KEY, email TEXT UNIQUE NOT NULL, password_hash TEXT NOT NULL, created_at TEXT NOT NULL
	);
	CREATE TABLE sessions (
		id TEXT PRIMARY KEY, user_id TEXT NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);
	INSERT INTO users (id, email, password_hash, created_at)
	VALUES ('legacy-user', 'legacy@example.com', 'old-hash', '2025-01-01T00:00:00Z');
	INSERT INTO sessions (id, user_id) VALUES ('legacy-session', 'legacy-user')`)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db)
	if err := repo.RunMigrations(); err != nil {
		t.Fatalf("migrasi legacy: %v", err)
	}
	user, err := repo.GetUserByEmail("LEGACY@example.com")
	if err != nil {
		t.Fatalf("lookup collection users: %v", err)
	}
	if user != nil {
		t.Fatal("data legacy seharusnya tidak dipertahankan")
	}
	rows, err := db.Query(`PRAGMA table_info(users)`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var cid, notNull, primaryKey int
		var name, columnType string
		var defaultValue sql.NullString
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			t.Fatal(err)
		}
		if name == "password_hash" {
			t.Fatal("migrasi tidak menghapus kolom password_hash")
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRunMigrationsPreservesCurrentAuthCollections(t *testing.T) {
	db := testDB(t)
	repo := NewRepository(db)
	user := &User{ID: "persisted-user", Email: "persisted@example.com"}
	if err := repo.CreateUserFromStore(user.ID, user.Email); err != nil {
		t.Fatal(err)
	}
	service := NewService(repo, "shared-secret")
	session, err := service.createSession(user)
	if err != nil {
		t.Fatal(err)
	}
	_, err = repo.store.Insert(context.Background(), collectionstore.OTPCollection, collectionstore.Document{
		ID:          user.Email,
		Payload:     []byte("otp-hash"),
		ContentType: "text/plain",
		Metadata: map[string]any{
			"code_hash":    "otp-hash",
			"expires_at":   time.Now().Add(time.Minute).UnixNano(),
			"requested_at": time.Now().UnixNano(),
			"attempts":     int64(0),
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := repo.RunMigrations(); err != nil {
		t.Fatalf("re-run auth migrations: %v", err)
	}
	resolved, err := service.CurrentUserByToken(session.Token)
	if err != nil || resolved == nil || resolved.ID != user.ID {
		t.Fatalf("session after migration = %+v, err=%v; want persisted user", resolved, err)
	}
	if _, _, _, err := repo.GetOTP(user.Email); err != nil {
		t.Fatalf("OTP after migration: %v", err)
	}
}

func TestJWTValidationAcrossServiceInstances(t *testing.T) {
	sent := stubOTPSender(t, false)
	db := testDB(t)
	signer := NewService(NewRepository(db), "shared-secret")
	verifier := NewService(NewRepository(db), "shared-secret")

	if err := NewRepository(db).CreateUserFromStore("jwt-id", "jwt@example.com"); err != nil {
		t.Fatalf("daftar user: %v", err)
	}

	_, _, _, err := signer.RequestOTP("jwt@example.com", "id")
	if err != nil {
		t.Fatal(err)
	}

	_, res, err := signer.VerifyOTPAndLogin("jwt@example.com", sent["jwt@example.com"], "id")
	if err != nil {
		t.Fatal(err)
	}
	id, err := verifier.UserIDFromToken(res.Token)
	if err != nil || id != res.User.ID {
		t.Fatalf("verifikasi token antar-instance = %q, %v", id, err)
	}
	if id, err := NewService(NewRepository(db), "different-secret").UserIDFromToken(res.Token); err != nil || id != "" {
		t.Fatalf("token dengan secret berbeda diterima: %q, %v", id, err)
	}
}

func TestDeletedAccountInvalidatesExistingCookie(t *testing.T) {
	sent := stubOTPSender(t, false)
	db := testDB(t)
	service := NewService(NewRepository(db), "shared-secret")

	if err := NewRepository(db).CreateUserFromStore("deleted-id", "deleted@example.com"); err != nil {
		t.Fatalf("daftar user: %v", err)
	}

	_, code, _, err := service.RequestOTP("deleted@example.com", "id")
	if err != nil {
		t.Fatal(err)
	}
	if code == "" {
		code = sent["deleted@example.com"]
	}
	_, res, err := service.VerifyOTPAndLogin("deleted@example.com", code, "id")
	if err != nil {
		t.Fatal(err)
	}
	if err := service.repo.DeleteUser(res.User.ID); err != nil {
		t.Fatal(err)
	}
	user, err := service.CurrentUserByToken(res.Token)
	if err != nil {
		t.Fatal(err)
	}
	if user != nil {
		t.Fatal("cookie JWT milik akun yang sudah dihapus masih diterima")
	}
}
