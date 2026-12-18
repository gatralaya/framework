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
	"github.com/gatralaya/framework/internal/modules/sprints"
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

func TestProvisioningRetryAfterSeedFailureDoesNotDuplicateProjections(t *testing.T) {
	log := stubConcurrentSender(t)
	t.Setenv("APP_ENV", "production")
	t.Setenv("GATRA_DEV", "")
	t.Setenv("OTP_RESEND_COOLDOWN", "1ns")
	db := concurrentTestDB(t)
	root := t.TempDir()
	service := NewService(NewRepository(db.DB), "test-secret")
	service.SetTenantDatabaseResolver(framework.NewTenantDatabaseResolver(
		filepath.Join(t.TempDir(), "control.db"),
		root,
	))

	previousProvisionedHook := framework.UserProvisionedHook
	t.Cleanup(func() { framework.UserProvisionedHook = previousProvisionedHook })
	failedOnce := false
	framework.UserProvisionedHook = func(context.Context, string) error {
		if !failedOnce {
			failedOnce = true
			return errors.New("injected post-seed failure")
		}
		return nil
	}

	email := "partial-retry@example.com"
	if _, _, err := service.RequestOTP(email, "en"); err != nil {
		t.Fatalf("request OTP before partial failure: %v", err)
	}
	if _, err := service.VerifyOTPAndLogin(email, log.code(t, email), "en"); err == nil {
		t.Fatal("signup should fail after seed when the provisioned hook fails")
	}
	user, err := service.repo.GetUserByEmail(email)
	if err != nil || user == nil {
		t.Fatalf("user missing after partial provisioning: user=%+v err=%v", user, err)
	}
	state, err := service.repo.GetProvisioning(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if state == nil || state.Status != ProvisionStatusFailed {
		t.Fatalf("provisioning state after injected failure = %+v, want failed", state)
	}

	tenant := mustOpenTenant(t, root, user.ID)
	taskRepo := tasks.NewRepository(tenant)
	seededTasks, err := taskRepo.ListTasks(user.ID)
	if err != nil || len(seededTasks) != 20 {
		t.Fatalf("partially seeded active tasks = %d err=%v; want 20", len(seededTasks), err)
	}
	personal, err := tasks.NewService(taskRepo).PersonalWorkspace(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	seededSprints, err := sprints.NewRepository(tenant).List(context.Background(), personal.ID)
	if err != nil || len(seededSprints) != 5 {
		t.Fatalf("partially seeded sprints = %d err=%v; want 5", len(seededSprints), err)
	}
	countDocuments := func(collection string) int {
		t.Helper()
		result, err := collectionstore.New(tenant).Search(context.Background(), collection, collectionstore.SearchOptions{Limit: 100})
		if err != nil {
			t.Fatalf("count %s: %v", collection, err)
		}
		return len(result.Documents)
	}
	statusOutboxCount := countDocuments("task_status_outbox")
	sprintOutboxCount := countDocuments("task_sprint_burndown_outbox")
	if statusOutboxCount != 14 || sprintOutboxCount == 0 {
		t.Fatalf("seed outbox counts = status:%d sprint:%d; want 14 and >0", statusOutboxCount, sprintOutboxCount)
	}

	editedTitle := "Edited before provisioning retry"
	edited, err := tasks.NewService(taskRepo).UpdateTask(seededTasks[0].ID, user.ID, tasks.UpdateRequest{
		Title:       &editedTitle,
		WorkspaceID: &personal.ID,
	})
	if err != nil || edited == nil || edited.Title != editedTitle {
		t.Fatalf("edit seed before retry: task=%+v err=%v", edited, err)
	}

	statusEvents, err := tasks.ProcessStatusOutboxBatch(context.Background(), tenant, 100)
	if err != nil || statusEvents == 0 {
		t.Fatalf("process status outbox before retry: processed=%d err=%v", statusEvents, err)
	}
	sprintEvents, err := tasks.ProcessSprintBurndownOutboxBatch(context.Background(), tenant, 100)
	if err != nil || sprintEvents != 0 {
		t.Fatalf("sprint seed projections should already be caught up before retry: processed=%d err=%v", sprintEvents, err)
	}

	if _, _, err := service.RequestOTP(email, "en"); err != nil {
		t.Fatalf("request retry OTP: %v", err)
	}
	if _, err := service.VerifyOTPAndLogin(email, log.code(t, email), "en"); err != nil {
		t.Fatalf("retry provisioning after partial seed: %v", err)
	}
	state, err = service.repo.GetProvisioning(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if state == nil || state.Status != ProvisionStatusComplete || state.Step != ProvisionStepSeeded {
		t.Fatalf("provisioning state after retry = %+v, want complete/seeded", state)
	}

	seededTasks, err = taskRepo.ListTasks(user.ID)
	if err != nil || len(seededTasks) != 20 {
		t.Fatalf("active tasks after retry = %d err=%v; want 20", len(seededTasks), err)
	}
	editedPreserved := false
	for _, task := range seededTasks {
		if task.ID == edited.ID && task.Title == editedTitle {
			editedPreserved = true
		}
	}
	if !editedPreserved {
		t.Fatal("retry replaced the user edit made after partial seeding")
	}
	seededSprints, err = sprints.NewRepository(tenant).List(context.Background(), personal.ID)
	if err != nil || len(seededSprints) != 5 {
		t.Fatalf("sprints after retry = %d err=%v; want 5", len(seededSprints), err)
	}
	if got := countDocuments("task_status_outbox"); got != statusOutboxCount {
		t.Fatalf("status outbox count after retry = %d, want unchanged %d", got, statusOutboxCount)
	}
	if got := countDocuments("task_sprint_burndown_outbox"); got != sprintOutboxCount {
		t.Fatalf("sprint outbox count after retry = %d, want unchanged %d", got, sprintOutboxCount)
	}
	statusEvents, err = tasks.ProcessStatusOutboxBatch(context.Background(), tenant, 100)
	if err != nil || statusEvents != statusOutboxCount {
		t.Fatalf("retry changed status event delivery count: processed=%d err=%v", statusEvents, err)
	}
	sprintEvents, err = tasks.ProcessSprintBurndownOutboxBatch(context.Background(), tenant, 100)
	if err != nil || sprintEvents != 0 {
		t.Fatalf("retry created duplicate sprint projections: processed=%d err=%v", sprintEvents, err)
	}
	if got := countDocuments("task_status_processed"); got != statusOutboxCount {
		t.Fatalf("status projection count after retry = %d, want %d", got, statusOutboxCount)
	}
	if got := countDocuments("task_sprint_burndown_processed"); got != sprintOutboxCount {
		t.Fatalf("sprint projection count after retry = %d, want %d", got, sprintOutboxCount)
	}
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
