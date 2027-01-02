// Package auth menyediakan autentikasi tanpa kata sandi melalui OTP email dan sesi cookie.
package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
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
	jobs.RegisterHandler("auth.set_display_name", func(ctx context.Context, payload []byte) error {
		var p struct {
			UserID      string `json:"user_id"`
			DisplayName string `json:"display_name"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return err
		}
		return repo.SetDisplayName(p.UserID, p.DisplayName)
	})
	jobs.RegisterHandler("auth.update_user_email", func(ctx context.Context, payload []byte) error {
		var p struct {
			UserID string `json:"user_id"`
			Email  string `json:"email"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return err
		}
		return repo.UpdateUserEmail(p.UserID, p.Email)
	})
	jobs.RegisterHandler("auth.store_user_identifiers", func(ctx context.Context, payload []byte) error {
		var p struct {
			UserID   string `json:"user_id"`
			Username string `json:"username"`
			Phone    string `json:"phone"`
			Email    string `json:"email"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return err
		}
		return repo.StoreUserIdentifiers(p.UserID, p.Username, p.Phone, p.Email)
	})
	jobs.RegisterHandler("auth.insert_user_identifier", func(ctx context.Context, payload []byte) error {
		var p struct {
			UserID     string `json:"user_id"`
			Kind       string `json:"kind"`
			Identifier string `json:"identifier"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return err
		}
		return repo.InsertUserIdentifier(p.UserID, p.Kind, p.Identifier)
	})
	jobs.RegisterHandler("auth.ensure_user", func(ctx context.Context, payload []byte) error {
		var p struct {
			ID        string `json:"id"`
			Email     string `json:"email"`
			CreatedAt string `json:"created_at"`
			Now       string `json:"now"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return err
		}
		now, err := time.Parse(time.RFC3339, p.Now)
		if err != nil {
			now = time.Now().UTC()
		}
		_, err = repo.EnsureUserWithProvisioning(p.ID, p.Email, p.CreatedAt, now)
		return err
	})
	jobs.RegisterHandler("auth.create_otp", func(ctx context.Context, payload []byte) error {
		var p struct {
			Identifier string `json:"identifier"`
			Email      string `json:"email"`
			Phone      string `json:"phone"`
			Code       string `json:"code"`
			CodeHash   string `json:"code_hash"`
			Lang       string `json:"lang"`
			Now        string `json:"now"`
			ExpiresAt  string `json:"expires_at"`
			Cooldown   int64  `json:"cooldown"`
			DedupeKey  string `json:"dedupe_key"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return err
		}
		if p.Identifier == "" {
			p.Identifier = p.Email
		}
		now, err := time.Parse(time.RFC3339, p.Now)
		if err != nil {
			now = time.Now().UTC()
		}
		expiresAt, err := time.Parse(time.RFC3339, p.ExpiresAt)
		if err != nil {
			expiresAt = now.Add(time.Minute)
		}
		cooldown := time.Duration(p.Cooldown)
		retryAfter, err := repo.CreateOTP(p.Identifier, p.CodeHash, now, expiresAt, cooldown)
		if err != nil {
			return err
		}
		result := map[string]any{
			"retry_after": retryAfter,
		}
		devMode := developmentOTPEnabled()
		if retryAfter > 0 {
			// Terlalu sering: laporkan cooldown, jangan kirim.
			_ = jobs.SetJobResult(ctx, result)
			return nil
		}

		// Kirim WhatsApp bila ada phone.
		if p.Phone != "" {
			if delivered := deliverWhatsAppOTP(p.Phone, p.Code, expiresAt, p.Lang); !delivered && !devMode {
				if deleteErr := repo.DeleteOTP(p.Identifier, p.CodeHash); deleteErr != nil {
					log.Printf("auth: remove undelivered OTP: %v", deleteErr)
				}
				_ = jobs.SetJobResult(ctx, result)
				return fmt.Errorf("%w: WhatsApp", ErrOTPSendFailed)
			}
		}

		// Kirim email bila ada.
		if p.Email != "" {
			if !enqueueOTPDelivery("email", p.Email, p.Code, expiresAt, p.Lang) {
				if devMode {
					if !smtpConfigured() {
						log.Printf("auth: development OTP untuk %s dikirim via fallback", p.Email)
					} else if err := sendOTPEmail(p.Email, p.Code, p.Lang); err != nil {
						log.Printf("auth: development OTP untuk %s gagal dikirim (%v); memakai dev code", p.Email, err)
						otpDeliveryFallbackTotal.With("email", "failure").Inc()
					} else {
						otpDeliveryFallbackTotal.With("email", "success").Inc()
					}
				} else if err := sendOTPEmail(p.Email, p.Code, p.Lang); err != nil {
					if deleteErr := repo.DeleteOTP(p.Identifier, p.CodeHash); deleteErr != nil {
						log.Printf("auth: remove undelivered OTP: %v", deleteErr)
					}
					otpDeliveryFallbackTotal.With("email", "failure").Inc()
					_ = jobs.SetJobResult(ctx, result)
					return fmt.Errorf("%w: %v", ErrOTPSendFailed, err)
				} else {
					otpDeliveryFallbackTotal.With("email", "success").Inc()
				}
			}
		}

		if devMode {
			result["dev_code"] = p.Code
		}
		_ = jobs.SetJobResult(ctx, result)
		return nil
	})
	jobs.RegisterHandler("auth.delete_otp", func(ctx context.Context, payload []byte) error {
		var p struct {
			Email    string `json:"email"`
			CodeHash string `json:"code_hash"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return err
		}
		return repo.DeleteOTP(p.Email, p.CodeHash)
	})
	jobs.RegisterHandler("auth.consume_otp", func(ctx context.Context, payload []byte) error {
		var p struct {
			Email     string `json:"email"`
			CodeHash  string `json:"code_hash"`
			Now       string `json:"now"`
			DedupeKey string `json:"dedupe_key"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return err
		}
		now, err := time.Parse(time.RFC3339, p.Now)
		if err != nil {
			now = time.Now().UTC()
		}
		_, err = repo.ConsumeOTP(p.Email, p.CodeHash, now)
		return err
	})
	jobs.RegisterHandler("auth.mark_provisioning_step", func(ctx context.Context, payload []byte) error {
		var p struct {
			UserID    string `json:"user_id"`
			Step      string `json:"step"`
			Status    string `json:"status"`
			LastError string `json:"last_error"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return err
		}
		return repo.markProvisioningStep(p.UserID, p.Step, p.Status, p.LastError)
	})
	jobs.RegisterHandler("auth.increment_otp_attempts", func(ctx context.Context, payload []byte) error {
		var p struct {
			Email     string `json:"email"`
			CodeHash  string `json:"code_hash"`
			DedupeKey string `json:"dedupe_key"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return err
		}
		_, err := repo.IncrementOTPAttempts(p.Email, p.CodeHash)
		return err
	})
	if err := repo.RunMigrations(); err != nil {
		panic("auth migrations: " + err.Error())
	}

	service := NewService(repo, a.Config().SessionSecret)
	service.SetTenantDatabaseResolver(a.TenantDatabases())
	service.SetAdmissionChecker(a.AdmissionFull)

	// Job provisioning dijalankan di worker; FE polling statusnya.
	jobs.RegisterHandler("auth.provision_setup", func(ctx context.Context, payload []byte) error {
		var p struct {
			Username string `json:"username"`
			Phone    string `json:"phone"`
			Email    string `json:"email"`
			Lang     string `json:"lang"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return err
		}
		resp, err := service.ProvisionSetupUser(p.Username, p.Phone, p.Email, p.Lang)
		if err != nil {
			return err
		}
		result := map[string]any{
			"user_id": resp.User.ID,
			"token":   resp.Token,
		}
		return jobs.SetJobResult(ctx, result)
	})

	handler := NewHandler(service).WithBaseURL(a.Config().BaseURL)

	// Hubungkan resolver sesi ke verifikasi JWT plus keberadaan akun.
	// Cookie valid tetapi akun sudah dihapus tetap dianggap sesi tidak valid.
	framework.ResolveCurrentUser = func(r *http.Request) (string, bool, error) {
		user, err := service.CurrentUserByToken(requestToken(r))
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
		user, err := service.CurrentUserByToken(requestToken(r))
		if err != nil || user == nil {
			return ""
		}
		return user.DisplayName
	}
	framework.CurrentUserUsername = func(r *http.Request) string {
		user, err := service.CurrentUserByToken(requestToken(r))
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

func bearerToken(r *http.Request) string {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if auth == "" {
		return ""
	}
	fields := strings.Fields(auth)
	if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(fields[1])
}

func requestToken(r *http.Request) string {
	if token := cookieToken(r); token != "" {
		return token
	}
	return bearerToken(r)
}
