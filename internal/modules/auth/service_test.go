package auth

import (
	"bytes"
	"database/sql"
	"errors"
	"log"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	if err := tasks.NewRepository(db).RunMigrations(); err != nil {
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

func TestOTPLoginCreatesPasswordlessUserAndSession(t *testing.T) {
	sent := stubOTPSender(t, false)
	db := testDB(t)
	service := NewService(NewRepository(db), "test-secret")

	devCode, retryAfter, err := service.RequestOTP(" Joni@Example.com ", "id")
	if err != nil || retryAfter != 0 {
		t.Fatalf("request OTP: code=%q retry=%d err=%v", devCode, retryAfter, err)
	}
	code := sent["joni@example.com"]
	if len(code) != 6 || devCode != "" {
		t.Fatalf("OTP yang dikirim tidak valid: sent=%q dev=%q", code, devCode)
	}

	res, err := service.VerifyOTPAndLogin("JONI@example.com", code, "id")
	if err != nil {
		t.Fatalf("verifikasi: %v", err)
	}
	if res.User.Email != "joni@example.com" || res.User.ID == "" || res.Token == "" {
		t.Fatalf("respons auth tidak lengkap: %+v", res)
	}
	if _, err := db.Exec(`SELECT password_hash FROM users WHERE id = ?`, res.User.ID); err == nil {
		t.Fatal("skema users masih menyimpan password_hash")
	}
	initialTasks, err := tasks.NewRepository(db).ListTasks(res.User.ID)
	if err != nil || len(initialTasks) != 10 {
		t.Fatalf("starter tasks = %d, err=%v; want 10", len(initialTasks), err)
	}
	if initialTasks[0].Title != "Rencanakan prioritas minggu ini" {
		t.Fatalf("first Indonesian starter title = %q", initialTasks[0].Title)
	}
	if _, err := service.VerifyOTPAndLogin("joni@example.com", code, "id"); !errors.Is(err, ErrOTPExpired) {
		t.Fatalf("OTP kedua kali = %v, harap ErrOTPExpired", err)
	}
}

func TestOTPLoginDoesNotSeedTasksForExistingUser(t *testing.T) {
	sent := stubOTPSender(t, false)
	db := testDB(t)
	repo := NewRepository(db)
	if _, err := db.Exec(
		`INSERT INTO users (id, email, created_at) VALUES (?, ?, ?)`,
		"existing-user", "existing@example.com", time.Now().UTC().Format(time.RFC3339),
	); err != nil {
		t.Fatal(err)
	}
	service := NewService(repo, "test-secret")
	if _, _, err := service.RequestOTP("existing@example.com", "id"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.VerifyOTPAndLogin("existing@example.com", sent["existing@example.com"], "id"); err != nil {
		t.Fatal(err)
	}

	initialTasks, err := tasks.NewRepository(db).ListTasks("existing-user")
	if err != nil || len(initialTasks) != 0 {
		t.Fatalf("existing user's tasks = %d, err=%v; want no seeded tasks", len(initialTasks), err)
	}
}

func TestNewUserAndStarterTasksRollbackTogether(t *testing.T) {
	sent := stubOTPSender(t, false)
	db := testDB(t)
	if _, err := db.Exec(`DROP TABLE tasks`); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)
	service := NewService(repo, "test-secret")
	email := "rollback@example.com"
	if _, _, err := service.RequestOTP(email, "id"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.VerifyOTPAndLogin(email, sent[email], "id"); err == nil {
		t.Fatal("login succeeded without the tasks table")
	}
	user, err := repo.GetUserByEmail(email)
	if err != nil || user != nil {
		t.Fatalf("user after failed starter-task seed = %+v, err=%v; want no account", user, err)
	}
}

func TestOTPResendCooldownAndAttemptLock(t *testing.T) {
	sent := stubOTPSender(t, false)
	t.Setenv("OTP_MAX_ATTEMPTS", "2")
	service := NewService(NewRepository(testDB(t)), "test-secret")
	email := "otp@example.com"

	_, _, err := service.RequestOTP(email, "en")
	if err != nil {
		t.Fatalf("request OTP: %v", err)
	}
	if _, retryAfter, err := service.RequestOTP(email, "en"); !errors.Is(err, ErrOTPTooFrequent) || retryAfter <= 0 {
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
	if _, err := service.VerifyOTPAndLogin(email, wrong, "id"); !errors.Is(err, ErrOTPInvalid) {
		t.Fatalf("tebakan salah pertama = %v", err)
	}
	if _, err := service.VerifyOTPAndLogin(email, secondWrong, "id"); !errors.Is(err, ErrOTPLocked) {
		t.Fatalf("tebakan salah kedua = %v", err)
	}
	if _, err := service.VerifyOTPAndLogin(email, code, "id"); !errors.Is(err, ErrOTPExpired) {
		t.Fatalf("kode setelah terkunci = %v, harap ErrOTPExpired", err)
	}
}

func TestOTPExpiryAndDeliveryFailure(t *testing.T) {
	t.Run("expired", func(t *testing.T) {
		sent := stubOTPSender(t, false)
		t.Setenv("OTP_TTL", "1ms")
		service := NewService(NewRepository(testDB(t)), "test-secret")
		email := "expired@example.com"
		if _, _, err := service.RequestOTP(email, "id"); err != nil {
			t.Fatalf("request OTP: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
		if _, err := service.VerifyOTPAndLogin(email, sent[email], "id"); !errors.Is(err, ErrOTPExpired) {
			t.Fatalf("verify expired = %v", err)
		}
	})

	t.Run("email gagal dikirim", func(t *testing.T) {
		stubOTPSender(t, true)
		repo := NewRepository(testDB(t))
		service := NewService(repo, "test-secret")
		if _, _, err := service.RequestOTP("fail@example.com", "id"); !errors.Is(err, ErrOTPSendFailed) {
			t.Fatalf("request OTP = %v, harap ErrOTPSendFailed", err)
		}
		if _, _, _, err := repo.GetOTP("fail@example.com"); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("OTP setelah email gagal = %v, harap tidak tersimpan", err)
		}
	})
}

func TestOTPRejectsInvalidEmail(t *testing.T) {
	service := NewService(NewRepository(testDB(t)), "test-secret")
	if _, _, err := service.RequestOTP("bukan-email", "id"); !errors.Is(err, ErrInvalidEmail) {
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

	service := NewService(NewRepository(testDB(t)), "test-secret")
	devCode, _, err := service.RequestOTP("production@example.com", "id")
	if !errors.Is(err, ErrOTPSendFailed) || devCode != "" {
		t.Fatalf("request tanpa SMTP di production: code=%q err=%v", devCode, err)
	}
}

func TestDevelopmentOTPLogsCodeWithoutSendingEmail(t *testing.T) {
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
		return errors.New("should not send email in development")
	}
	t.Cleanup(func() { sendOTPEmail = previousSender })

	var output bytes.Buffer
	previousOutput := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(previousOutput) })

	service := NewService(NewRepository(testDB(t)), "test-secret")
	code, retryAfter, err := service.RequestOTP("dev@example.com", "id")
	if err != nil || retryAfter != 0 {
		t.Fatalf("request OTP: code=%q retry=%d err=%v", code, retryAfter, err)
	}
	if sent {
		t.Fatal("OTP email sender dipanggil saat development")
	}
	if len(code) != 6 || !strings.Contains(output.String(), "dev@example.com: "+code) {
		t.Fatalf("OTP tidak tercetak di log: code=%q log=%q", code, output.String())
	}
}

func TestLegacyPasswordColumnIsRemovedDuringMigration(t *testing.T) {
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
	if err != nil || user == nil || user.ID != "legacy-user" {
		t.Fatalf("user lama tidak dipertahankan: user=%+v err=%v", user, err)
	}
	var sessionUserID string
	if err := db.QueryRow(`SELECT user_id FROM sessions WHERE id = 'legacy-session'`).Scan(&sessionUserID); err != nil || sessionUserID != user.ID {
		t.Fatalf("sesi lama tidak dipertahankan: user_id=%q err=%v", sessionUserID, err)
	}
	if _, err := db.Exec(`INSERT INTO sessions (id, user_id) VALUES ('orphan-session', 'missing-user')`); err == nil {
		t.Fatal("foreign key sesi tidak lagi mengacu ke tabel users")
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

func TestJWTValidationAcrossServiceInstances(t *testing.T) {
	sent := stubOTPSender(t, false)
	db := testDB(t)
	signer := NewService(NewRepository(db), "shared-secret")
	verifier := NewService(NewRepository(db), "shared-secret")

	_, _, err := signer.RequestOTP("jwt@example.com", "id")
	if err != nil {
		t.Fatal(err)
	}
	res, err := signer.VerifyOTPAndLogin("jwt@example.com", sent["jwt@example.com"], "id")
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
