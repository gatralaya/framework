// Package auth menyediakan autentikasi tanpa kata sandi melalui OTP email dan sesi cookie.
package auth

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/jobs"
	"github.com/gatralaya/framework/internal/modules/scheduler"
)

const otpCleanupJob = "auth.otp.cleanup"
const otpDeliveryJob = "auth.otp.send"

var cleanupRepository *Repository

func init() {
	framework.RegisterModuleNamed("auth", Register)

	// Pembersihan OTP kedaluwarsa berada di luar jalur request. Job dijalankan
	// scheduler dengan batch terbatas; kegagalan hanya dilaporkan, tidak
	// menggagalkan penerbitan kode baru.
	jobs.RegisterHandler(otpDeliveryJob, func(ctx context.Context, payload []byte) error {
		return handleOTPDelivery(ctx, payload)
	})
	jobs.SetEnqueueOutcomeCallback(func(channel, result string) {
		if channel == "" {
			return
		}
		otpDeliveryEnqueueTotal.With(channel, result).Inc()
	})
	jobs.SetWorkerOutcomeCallback(func(channel, result string) {
		if channel == "" {
			return
		}
		otpDeliveryWorkerTotal.With(channel, result).Inc()
	})

	jobs.RegisterHandler(otpCleanupJob, func(ctx context.Context, _ []byte) error {
		if cleanupRepository == nil {
			return nil
		}
		removed, err := cleanupRepository.DeleteExpiredOTPs(ctx, 100, 10)
		if err != nil {
			otpCleanupTotal.With("error").Inc()
			log.Printf("auth: cleanup OTP kedaluwarsa gagal: %v", err)
			return err
		}
		otpCleanupTotal.With("success").Inc()
		if removed > 0 {
			log.Printf("auth: cleanup OTP kedaluwarsa menghapus %d record", removed)
		}
		return nil
	})
	scheduler.RegisterSchedule(scheduler.Schedule{
		Name:    otpCleanupJob,
		Every:   time.Hour,
		JobName: otpCleanupJob,
	})
}

// Register memasang rute auth, menjalankan migrasi, dan menghubungkan middleware sesi.
func Register(a *framework.App) {
	repo := NewRepository(a.DB().DB)
	cleanupRepository = repo
	if err := repo.RunMigrations(); err != nil {
		panic("auth migrations: " + err.Error())
	}

	service := NewService(repo, a.Config().SessionSecret)
	service.SetTenantDatabaseResolver(a.TenantDatabases())
	service.SetAdmissionChecker(a.AdmissionFull)
	handler := NewHandler(service).WithBaseURL(a.Config().BaseURL)

	// Hubungkan resolver sesi ke verifikasi JWT plus keberadaan akun.
	// Cookie valid tetapi akun sudah dihapus tetap dianggap sesi tidak valid.
	framework.ResolveCurrentUser = func(r *http.Request) (string, bool, error) {
		user, err := service.CurrentUserByToken(cookieToken(r))
		if err != nil {
			return "", false, err
		}
		if user == nil || user.ID == "" {
			return "", false, nil
		}
		return user.ID, true, nil
	}
	framework.CurrentUser = func(r *http.Request) (string, bool) {
		userID, ok, err := framework.ResolveCurrentUser(r)
		return userID, ok && err == nil
	}
	framework.CurrentUserDisplayName = func(r *http.Request) string {
		user, err := service.CurrentUserByToken(cookieToken(r))
		if err != nil || user == nil {
			return ""
		}
		return user.DisplayName
	}
	framework.CurrentUserUsername = func(r *http.Request) string {
		user, err := service.CurrentUserByToken(cookieToken(r))
		if err != nil || user == nil {
			return ""
		}
		return user.Username
	}

	// Daftarkan fitur ke navigasi /app (otomatis dari nama modul).
	framework.RegisterMenu(framework.MenuItem{
		Key:      "auth",
		Href:     "/auth",
		LabelKey: "app.menu.auth",
		DescKey:  "app.dashboard.auth_desc",
	})

	a.RegisterMount(framework.Group{
		Prefix: "",
		Routes: routes(handler),
	})
	a.RegisterUserMount(framework.Group{
		Prefix: "/{username}",
		Routes: routes(handler),
	})

	// Operator platform dari PLATFORM_ADMIN_EMAILS tersedia sejak aplikasi
	// dinyalakan (username "admin"), tanpa perlu daftar manual lewat OTP.
	if err := service.SeedPlatformAdmins(); err != nil {
		log.Printf("auth: seed operator platform gagal: %v", err)
	}
}

func cookieToken(r *http.Request) string {
	c, err := r.Cookie("gatra_session")
	if err != nil {
		return ""
	}
	return c.Value
}
