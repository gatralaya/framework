package auth

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	framework "github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/tasks"
)

// senderLog merekam kode yang "dikirim" oleh stub SMTP dengan aman untuk goroutine.
type senderLog struct {
	mu        sync.Mutex
	codes     map[string]string
	delivered atomic.Int64
}

func (l *senderLog) record(to, code string) {
	l.mu.Lock()
	l.codes[to] = code
	l.mu.Unlock()
	l.delivered.Add(1)
}

func (l *senderLog) code(t *testing.T, email string) string {
	t.Helper()
	l.mu.Lock()
	defer l.mu.Unlock()
	code := l.codes[email]
	if len(code) != 6 {
		t.Fatalf("kode untuk %s tidak tercatat: %q", email, code)
	}
	return code
}

// concurrentTestDB membuka control DB dengan busy timeout yang berlaku untuk
// setiap koneksi dalam pool, supaya tes konkurensi mencerminkan produksi.
func concurrentTestDB(t *testing.T) *framework.DB {
	t.Helper()
	dsn := filepath.Join(t.TempDir(), "app.db") + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	db, err := framework.Open(dsn)
	if err != nil {
		t.Fatalf("buka db: %v", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	if err := NewRepository(db.DB).RunMigrations(); err != nil {
		t.Fatalf("migrasi auth: %v", err)
	}
	if err := tasks.NewRepository(db.DB).EnsureCollections(); err != nil {
		t.Fatalf("migrasi tasks: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func stubConcurrentSender(t *testing.T) *senderLog {
	t.Helper()
	t.Setenv("APP_ENV", "development")
	t.Setenv("GATRA_DEV", "")
	t.Setenv("MAILER_ENABLED", "false")
	t.Setenv("MAILER_PROVIDER", "log")
	log := &senderLog{codes: make(map[string]string)}
	previous := sendOTPEmail
	sendOTPEmail = func(to, code, _ string) error {
		log.record(to, code)
		return nil
	}
	t.Cleanup(func() { sendOTPEmail = previous })
	return log
}

func TestConcurrentVerifyConsumesOTPExactlyOnce(t *testing.T) {
	log := stubConcurrentSender(t)
	db := concurrentTestDB(t)
	service := NewService(NewRepository(db.DB), "test-secret")

	email := "race-verify@example.com"
	if err := NewRepository(db.DB).CreateUserFromStore("race-verify-id", email); err != nil {
		t.Fatalf("daftar user: %v", err)
	}
	if _, _, _, err := service.RequestOTP(email, "en"); err != nil {
		t.Fatalf("request OTP: %v", err)
	}
	code := log.code(t, email)

	const workers = 8
	var succeeded, failed atomic.Int64
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, _, err := service.VerifyOTPAndLogin(email, code, "en")
			switch {
			case err == nil:
				succeeded.Add(1)
			case errors.Is(err, ErrOTPExpired):
				failed.Add(1)
			default:
				t.Errorf("verifikasi serentak menghasilkan error tak terduga: %v", err)
			}
		}()
	}
	close(start)
	wg.Wait()

	if got := succeeded.Load(); got != 1 {
		t.Fatalf("verifikasi berhasil = %d, want 1", got)
	}
	if got := succeeded.Load() + failed.Load(); got != workers {
		t.Fatalf("verifikasi selesai = %d, want %d", got, workers)
	}
}

func TestConcurrentOTPRequestsRespectCooldown(t *testing.T) {
	log := stubConcurrentSender(t)
	db := concurrentTestDB(t)
	service := NewService(NewRepository(db.DB), "test-secret")

	email := "race-request@example.com"
	if err := NewRepository(db.DB).CreateUserFromStore("race-request-id", email); err != nil {
		t.Fatalf("daftar user: %v", err)
	}
	const workers = 8
	var accepted, rejected atomic.Int64
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, _, retryAfter, err := service.RequestOTP(email, "en")
			switch {
			case err == nil && retryAfter == 0:
				accepted.Add(1)
			case errors.Is(err, ErrOTPTooFrequent) && retryAfter > 0:
				rejected.Add(1)
			default:
				t.Errorf("request serentak ke-%d: retry=%d err=%v", i, retryAfter, err)
			}
		}(i)
	}
	close(start)
	wg.Wait()

	if got := accepted.Load(); got != 1 {
		t.Fatalf("request diterima = %d, want 1", got)
	}
	if got := rejected.Load(); got != workers-1 {
		t.Fatalf("request ditolak cooldown = %d, want %d", got, workers-1)
	}
	if got := log.delivered.Load(); got != 1 {
		t.Fatalf("email terkirim = %d, want 1", got)
	}
}

func TestConcurrentWrongAttemptsDoNotLoseIncrements(t *testing.T) {
	log := stubConcurrentSender(t)
	t.Setenv("OTP_MAX_ATTEMPTS", "10")
	db := concurrentTestDB(t)
	repo := NewRepository(db.DB)
	service := NewService(repo, "test-secret")

	email := "race-attempts@example.com"
	if err := NewRepository(db.DB).CreateUserFromStore("race-attempts-id", email); err != nil {
		t.Fatalf("daftar user: %v", err)
	}
	if _, _, _, err := service.RequestOTP(email, "en"); err != nil {
		t.Fatalf("request OTP: %v", err)
	}
	code := log.code(t, email)
	wrong := "000000"
	if code == wrong {
		wrong = "000001"
	}

	const workers = 6
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if _, _, err := service.VerifyOTPAndLogin(email, wrong, "en"); !errors.Is(err, ErrOTPInvalid) {
				t.Errorf("tebakan salah serentak: %v", err)
			}
		}()
	}
	close(start)
	wg.Wait()

	_, _, attempts, err := repo.GetOTP(email)
	if err != nil {
		t.Fatalf("baca attempts: %v", err)
	}
	if attempts != workers {
		t.Fatalf("attempts = %d, want %d", attempts, workers)
	}
}

func TestDeleteOTPDoesNotRemoveReplacingCode(t *testing.T) {
	db := concurrentTestDB(t)
	repo := NewRepository(db.DB)
	now := time.Now().UTC()
	first := "first-hash"
	second := "second-hash"

	if _, err := repo.CreateOTP("replace@example.com", first, now, now.Add(time.Minute), 0); err != nil {
		t.Fatalf("buat OTP pertama: %v", err)
	}
	if _, err := repo.CreateOTP("replace@example.com", second, now.Add(time.Second), now.Add(time.Minute+time.Second), 0); err != nil {
		t.Fatalf("ganti OTP: %v", err)
	}
	if err := repo.DeleteOTP("replace@example.com", first); err != nil {
		t.Fatalf("hapus OTP lama: %v", err)
	}
	stored, _, _, err := repo.GetOTP("replace@example.com")
	if err != nil {
		t.Fatalf("baca OTP: %v", err)
	}
	if stored != second {
		t.Fatalf("OTP tersimpan = %q, want %q", stored, second)
	}
	if _, err := collectionstore.New(db.DB).Get(context.Background(), collectionstore.OTPCollection, "replace@example.com"); err != nil {
		t.Fatalf("OTP baru ikut terhapus: %v", err)
	}
}
