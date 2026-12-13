package auth

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	framework "github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/tasks"
)

func countUsers(t *testing.T, db *sql.DB) int {
	t.Helper()
	result, err := collectionstore.New(db).Search(context.Background(), collectionstore.UsersCollection, collectionstore.SearchOptions{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	return len(result.Documents)
}

func TestProvisioningRetryContinuesWithoutDuplicateUser(t *testing.T) {
	log := stubConcurrentSender(t)
	t.Setenv("OTP_RESEND_COOLDOWN", "1ns")
	db := concurrentTestDB(t)
	repo := NewRepository(db.DB)
	service := NewService(repo, "test-secret")

	// Root yang bukan direktori membuat Open tenant gagal setelah user dibuat.
	badRoot := filepath.Join(t.TempDir(), "bukan-direktori")
	if err := os.WriteFile(badRoot, []byte("file"), 0o600); err != nil {
		t.Fatal(err)
	}
	service.SetTenantDatabaseResolver(framework.NewTenantDatabaseResolver("/tmp/control.db", badRoot))

	email := "retry@example.com"
	if _, _, err := service.RequestOTP(email, "en"); err != nil {
		t.Fatalf("request OTP pertama: %v", err)
	}
	if _, err := service.VerifyOTPAndLogin(email, log.code(t, email), "en"); err == nil {
		t.Fatal("verifikasi dengan tenant gagal seharusnya mengembalikan error")
	}
	if got := countUsers(t, db.DB); got != 1 {
		t.Fatalf("jumlah user setelah kegagalan = %d, want 1 (tidak dihapus)", got)
	}
	user, err := repo.GetUserByEmail(email)
	if err != nil || user == nil {
		t.Fatalf("user tidak ditemukan setelah kegagalan: %+v err=%v", user, err)
	}
	state, err := repo.GetProvisioning(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if state == nil || state.Status != ProvisionStatusFailed {
		t.Fatalf("status provisioning = %+v, want failed", state)
	}

	root := t.TempDir()
	service.SetTenantDatabaseResolver(framework.NewTenantDatabaseResolver("/tmp/control.db", root))
	if _, _, err := service.RequestOTP(email, "en"); err != nil {
		t.Fatalf("request OTP kedua: %v", err)
	}
	res, err := service.VerifyOTPAndLogin(email, log.code(t, email), "en")
	if err != nil {
		t.Fatalf("retry provisioning: %v", err)
	}
	if got := countUsers(t, db.DB); got != 1 {
		t.Fatalf("jumlah user setelah retry = %d, want 1", got)
	}
	state, err = repo.GetProvisioning(res.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	if state == nil || state.Status != ProvisionStatusComplete || state.Step != ProvisionStepSeeded {
		t.Fatalf("status provisioning akhir = %+v, want complete/seeded", state)
	}
	tasksInTenant, err := tasks.NewRepository(mustOpenTenant(t, root, res.User.ID)).ListTasks(res.User.ID)
	if err != nil || len(tasksInTenant) != 20 {
		t.Fatalf("active task tenant = %d, err=%v; want 20", len(tasksInTenant), err)
	}
	matches, err := filepath.Glob(filepath.Join(root, "*", "main.db"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 {
		t.Fatalf("jumlah database tenant = %d, want 1", len(matches))
	}
}

func mustOpenTenant(t *testing.T, root, userID string) *sql.DB {
	t.Helper()
	resolver := framework.NewTenantDatabaseResolver("/tmp/control.db", root)
	db, err := resolver.Open(userID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resolver.Close(t.Context()) })
	t.Cleanup(func() { db.Release() })
	return db.DB
}

func TestDeleteExpiredOTPIsBoundedAndLeavesValidOTP(t *testing.T) {
	db := concurrentTestDB(t)
	repo := NewRepository(db.DB)
	ctx := context.Background()
	now := time.Now().UTC()

	for i := 0; i < 3; i++ {
		email := "cleanup-" + string(rune('a'+i)) + "@example.com"
		when := now.Add(-time.Duration(i+1) * time.Hour)
		if _, err := repo.CreateOTP(email, "expired-hash", when, when.Add(time.Minute), 0); err != nil {
			t.Fatalf("buat OTP kedaluwarsa: %v", err)
		}
	}
	valid := now.Add(time.Minute)
	if _, err := repo.CreateOTP("valid@example.com", "valid-hash", now, valid, 0); err != nil {
		t.Fatalf("buat OTP valid: %v", err)
	}

	removed, err := repo.DeleteExpiredOTPs(ctx, 2, 1)
	if err != nil {
		t.Fatalf("batch pertama: %v", err)
	}
	if removed != 2 {
		t.Fatalf("hapus batch pertama = %d, want 2", removed)
	}
	removed, err = repo.DeleteExpiredOTPs(ctx, 2, 1)
	if err != nil {
		t.Fatalf("batch kedua: %v", err)
	}
	if removed != 1 {
		t.Fatalf("hapus batch kedua = %d, want 1", removed)
	}
	if _, _, _, err := repo.GetOTP("valid@example.com"); err != nil {
		t.Fatalf("OTP valid ikut terhapus: %v", err)
	}
	if _, _, _, err := repo.GetOTP("cleanup-a@example.com"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("OTP kedaluwarsa masih tersisa: %v", err)
	}
	if _, err := collectionstore.New(db.DB).Get(ctx, collectionstore.UserProvisioningCollection, "none"); err == nil {
		t.Fatal("record provisioning tidak diharapkan")
	}
}
