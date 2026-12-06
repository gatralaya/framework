package auth

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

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
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func stubOTPSender(t *testing.T, fail bool) map[string]string {
	t.Helper()
	t.Setenv("APP_ENV", "development")
	t.Setenv("GATRA_DEV", "1")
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
	if len(code) != 6 || code != devCode {
		t.Fatalf("OTP yang dikirim tidak valid: sent=%q dev=%q", code, devCode)
	}

	res, err := service.VerifyOTPAndLogin("JONI@example.com", code)
	if err != nil {
		t.Fatalf("verifikasi: %v", err)
	}
	if res.User.Email != "joni@example.com" || res.User.ID == "" || res.Token == "" {
		t.Fatalf("respons auth tidak lengkap: %+v", res)
	}
	if _, err := db.Exec(`SELECT password_hash FROM users WHERE id = ?`, res.User.ID); err == nil {
		t.Fatal("skema users masih menyimpan password_hash")
	}
	if _, err := service.VerifyOTPAndLogin("joni@example.com", code); !errors.Is(err, ErrOTPExpired) {
		t.Fatalf("OTP kedua kali = %v, harap ErrOTPExpired", err)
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
	if _, err := service.VerifyOTPAndLogin(email, wrong); !errors.Is(err, ErrOTPInvalid) {
		t.Fatalf("tebakan salah pertama = %v", err)
	}
	if _, err := service.VerifyOTPAndLogin(email, secondWrong); !errors.Is(err, ErrOTPLocked) {
		t.Fatalf("tebakan salah kedua = %v", err)
	}
	if _, err := service.VerifyOTPAndLogin(email, code); !errors.Is(err, ErrOTPExpired) {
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
		if _, err := service.VerifyOTPAndLogin(email, sent[email]); !errors.Is(err, ErrOTPExpired) {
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
	res, err := signer.VerifyOTPAndLogin("jwt@example.com", sent["jwt@example.com"])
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
