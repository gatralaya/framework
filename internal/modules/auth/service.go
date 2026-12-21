// Package auth — logika bisnis autentikasi dan manajemen sesi.
package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/mail"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gatralaya/framework/internal/framework/core"
	appid "github.com/gatralaya/framework/internal/framework/id"
	"github.com/gatralaya/framework/internal/modules/jobs"
	"github.com/gatralaya/framework/internal/modules/messages"
	"github.com/gatralaya/framework/internal/modules/sprints"
	"github.com/gatralaya/framework/internal/modules/tasks"
	"github.com/gatralaya/framework/internal/modules/whatsapp"
	"github.com/gatralaya/framework/internal/modules/workspaces"
	"github.com/golang-jwt/jwt/v5"
)

// otpDeliveryPayload adalah payload job pengiriman OTP.
type otpDeliveryPayload struct {
	RequestID string `json:"request_id"`
	Channel   string `json:"channel"`
	To        string `json:"to"`
	Code      string `json:"code"`
	ExpiresAt string `json:"expires_at"`
	Lang      string `json:"lang"`
}

// Service mengkoordinasikan repository dan kebijakan auth.
type Service struct {
	repo          *Repository
	tokenTTL      time.Duration
	signingKey    []byte
	tenants       *framework.TenantDatabaseResolver
	admissionFull func() bool
}

// NewService membuat service auth dengan kunci JWT dari konfigurasi sesi.
func NewService(repo *Repository, secretOverride ...string) *Service {
	secret := ""
	if len(secretOverride) > 0 {
		secret = secretOverride[0]
	}

	if secret == "" {
		secret = os.Getenv("SESSION_SECRET")
	}
	if secret == "" {
		secret = "change-me-in-production"
	}
	return &Service{
		repo:       repo,
		tokenTTL:   24 * time.Hour,
		signingKey: []byte(secret),
	}
}

// SetTenantDatabaseResolver menghubungkan service auth dengan resolver database per user.
func (s *Service) SetTenantDatabaseResolver(resolver *framework.TenantDatabaseResolver) {
	s.tenants = resolver
}

// SetAdmissionChecker menghubungkan gate penerimaan dengan snapshot kapasitas inti.
func (s *Service) SetAdmissionChecker(checker func() bool) {
	s.admissionFull = checker
}

// AdmissionFull melaporkan apakah penerimaan autentikasi baru harus ditolak.
func (s *Service) AdmissionFull() bool {
	return s.admissionFull != nil && s.admissionFull()
}

var (
	// ErrInvalidEmail menunjukkan alamat email tidak valid.
	ErrInvalidEmail = errors.New("email tidak valid")
	// ErrInvalidPhone menunjukkan nomor WhatsApp tidak valid.
	ErrInvalidPhone = errors.New("nomor WhatsApp tidak valid")
	// ErrInvalidDisplayName menunjukkan nama tampilan tidak valid.
	ErrInvalidDisplayName = errors.New("nama tampilan tidak valid")
	// ErrOTPTooFrequent menunjukkan permintaan kode masih dalam cooldown.
	ErrOTPTooFrequent = errors.New("kode baru saja dikirim")
	// ErrOTPExpired menunjukkan kode tidak ada atau sudah kedaluwarsa.
	ErrOTPExpired = errors.New("kode kedaluwarsa atau belum diminta")
	// ErrOTPInvalid menunjukkan kode yang dimasukkan salah.
	ErrOTPInvalid = errors.New("kode salah")
	// ErrOTPLocked menunjukkan jumlah percobaan kode sudah habis.
	ErrOTPLocked = errors.New("terlalu banyak percobaan")
	// ErrOTPSendFailed menunjukkan kode tidak dapat dikirim.
	ErrOTPSendFailed = errors.New("gagal mengirim kode")
	// ErrCapacityFull menunjukkan penerimaan autentikasi baru ditolak karena kapasitas penuh.
	ErrCapacityFull = errors.New("kapasitas penuh")
)

// RequestOTP membuat kode sekali pakai dan mengirimkannya ke email atau WhatsApp.
func (s *Service) RequestOTP(identifier, lang string) (string, int, error) {
	if s.admissionFull != nil && s.admissionFull() {
		return "", 0, ErrCapacityFull
	}
	started := time.Now()
	var devCode string
	var retryAfter int
	var err error
	if strings.Contains(identifier, "@") {
		devCode, retryAfter, err = s.requestOTPEmail(identifier, lang)
	} else {
		devCode, retryAfter, err = s.requestOTPPhone(identifier, lang)
	}
	result := "success"
	if errors.Is(err, ErrOTPTooFrequent) {
		result = "cooldown"
	} else if err != nil {
		result = "error"
	}
	otpRequestTotal.With(result).Inc()
	recordDuration(otpRequestDuration, result, started)
	return devCode, retryAfter, err
}

func (s *Service) requestOTP(email, lang string) (devCode string, retryAfter int, err error) {
	return s.requestOTPEmail(email, lang)
}

func (s *Service) requestOTPEmail(email, lang string) (devCode string, retryAfter int, err error) {
	email, err = normalizeEmail(email)
	if err != nil {
		return "", 0, err
	}

	code, err := newOTPCode()
	if err != nil {
		return "", 0, err
	}
	now := time.Now().UTC()
	codeHash := s.hashOTP(code)
	retryAfter, err = s.repo.CreateOTP(email, codeHash, now, now.Add(otpTTL()), otpResendCooldown())
	if retryAfter > 0 {
		return "", retryAfter, ErrOTPTooFrequent
	}
	if err != nil {
		return "", 0, err
	}

	devMode := developmentOTPEnabled()

	// Enqueue bila jobs aktif.
	if !jobsEnabled() {
		otpDeliveryEnqueueTotal.With("email", "disabled").Inc()
	} else {
		requestID, idErr := mustID()
		if idErr != nil {
			requestID = email
		}
		payload := otpDeliveryPayload{
			RequestID: requestID,
			Channel:   "email",
			To:        email,
			Code:      code,
			ExpiresAt: now.Add(otpTTL()).Format(time.RFC3339),
			Lang:      lang,
		}
		data, merr := jobs.MarshalPayload(payload)
		if merr == nil {
			dedupeKey := "otp:email:" + requestID
			if _, enqErr := jobs.Enqueue(context.Background(), jobs.EnqueueRequest{
				Name:      otpDeliveryJob,
				Payload:   data,
				DedupeKey: dedupeKey,
			}); enqErr == nil {
				if devMode {
					return code, 0, nil
				}
				return "", 0, nil
			}
			// enqueue gagal -> fallback sinkron
		}
	}

	// Fallback sinkron (jobs nonaktif atau enqueue gagal).
	if devMode {
		if !smtpConfigured() {
			log.Printf("auth: development OTP untuk %s dikirim via fallback", email)
			return code, 0, nil
		}
		if err := sendOTPEmail(email, code, lang); err != nil {
			log.Printf("auth: development OTP untuk %s gagal dikirim (%v); memakai dev code", email, err)
			otpDeliveryFallbackTotal.With("email", "failure").Inc()
			return code, 0, nil
		}
		log.Printf("auth: development OTP untuk %s terkirim", email)
		otpDeliveryFallbackTotal.With("email", "success").Inc()
		return code, 0, nil
	}

	if err := sendOTPEmail(email, code, lang); err != nil {
		if deleteErr := s.repo.DeleteOTP(email, codeHash); deleteErr != nil {
			log.Printf("auth: remove undelivered OTP: %v", deleteErr)
		}
		otpDeliveryFallbackTotal.With("email", "failure").Inc()
		return "", 0, fmt.Errorf("%w: %v", ErrOTPSendFailed, err)
	}
	otpDeliveryFallbackTotal.With("email", "success").Inc()
	return "", 0, nil
}

// VerifyOTPAndLogin memverifikasi kode, membuat akun bila perlu, lalu membuat sesi.
func (s *Service) VerifyOTPAndLogin(identifier, code, lang string) (*AuthResponse, error) {
	if s.admissionFull != nil && s.admissionFull() {
		return nil, ErrCapacityFull
	}
	started := time.Now()
	var response *AuthResponse
	var err error
	if strings.Contains(identifier, "@") {
		response, err = s.verifyOTPEmailAndLogin(identifier, code, lang)
	} else {
		response, err = s.verifyOTPPhoneAndLogin(identifier, code, lang)
	}
	result := "success"
	if err != nil {
		switch {
		case errors.Is(err, ErrOTPInvalid):
			result = "invalid"
		case errors.Is(err, ErrOTPExpired):
			result = "expired"
		case errors.Is(err, ErrOTPLocked):
			result = "locked"
		default:
			result = "error"
		}
	}
	otpVerifyTotal.With(result).Inc()
	recordDuration(otpVerifyDuration, result, started)
	return response, err
}

func (s *Service) verifyOTPAndLogin(email, code, lang string) (*AuthResponse, error) {
	return s.verifyOTPEmailAndLogin(email, code, lang)
}

func (s *Service) verifyOTPEmailAndLogin(email, code, lang string) (*AuthResponse, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return nil, err
	}
	code = strings.TrimSpace(code)
	if len(code) != 6 || !digitsOnly(code) {
		return nil, ErrOTPInvalid
	}

	storedHash, expiresAt, attempts, err := s.repo.GetOTP(email)
	if isMissingOTP(err) {
		return nil, ErrOTPExpired
	}
	if err != nil {
		return nil, err
	}
	if time.Now().UTC().After(expiresAt) {
		if err := s.repo.DeleteOTP(email, storedHash); err != nil {
			return nil, err
		}
		return nil, ErrOTPExpired
	}
	if attempts >= otpMaxAttempts() {
		if err := s.repo.DeleteOTP(email, storedHash); err != nil {
			return nil, err
		}
		return nil, ErrOTPLocked
	}

	if !hmac.Equal([]byte(s.hashOTP(code)), []byte(storedHash)) {
		attempts, err := s.repo.IncrementOTPAttempts(email, storedHash)
		if isMissingOTP(err) {
			return nil, ErrOTPExpired
		}
		if err != nil {
			return nil, err
		}
		if attempts >= otpMaxAttempts() {
			if err := s.repo.DeleteOTP(email, storedHash); err != nil {
				return nil, err
			}
			return nil, ErrOTPLocked
		}
		return nil, ErrOTPInvalid
	}

	consumed, err := s.repo.ConsumeOTP(email, storedHash, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	if !consumed {
		return nil, ErrOTPExpired
	}

	user, err := s.ensureUserAndProvision(email, lang)
	if err != nil {
		return nil, err
	}
	// Pengguna yang masuk lewat email tidak perlu modal nama tampilan:
	// nama tampilan diambil dari bagian sebelum '@' pada email.
	if strings.TrimSpace(user.DisplayName) == "" {
		current, _ := s.repo.GetDisplayName(user.ID)
		if strings.TrimSpace(current) != "" {
			user.DisplayName = current
		} else {
			local := email
			if i := strings.IndexByte(local, '@'); i >= 0 {
				local = local[:i]
			}
			local = strings.TrimSpace(local)
			if len(local) > 50 {
				local = local[:50]
			}
			if local != "" {
				if err := s.repo.SetDisplayName(user.ID, local); err == nil {
					user.DisplayName = local
				}
			}
		}
	}
	return s.createSession(user)
}

func (s *Service) ensureUserAndProvision(email, lang string) (*User, error) {
	started := time.Now()
	user, err := s.provisionUser(email, lang)
	result := "success"
	if err != nil {
		result = "error"
	}
	provisioningTotal.With(result).Inc()
	recordDuration(provisioningDuration, result, started)
	return user, err
}

// provisionUser membuat akun secara idempoten lalu melanjutkan langkah
// provisioning yang belum selesai. Akun tidak dihapus sebagai rollback karena
// tenant mungkin sudah dibuat atau diisi; kegagalan dicatat untuk retry.
func (s *Service) provisionUser(email, lang string) (*User, error) {
	id, err := mustID()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	user, err := s.repo.EnsureUserWithProvisioning(id, email, now.Format(time.RFC3339), now)
	if err != nil {
		return nil, err
	}

	state, err := s.repo.GetProvisioning(user.ID)
	if err != nil {
		return nil, err
	}
	if state == nil {
		return nil, fmt.Errorf("status provisioning user %s tidak ditemukan", user.ID)
	}
	if state.Step == ProvisionStepSeeded && state.Status == ProvisionStatusComplete {
		return user, nil
	}

	step := state.Step
	if step != ProvisionStepTenantReady {
		step = ProvisionStepUserCreated
	}
	seedDB := s.repo.db
	if s.tenants != nil {
		tenantDB, err := s.tenants.Open(user.ID)
		if err != nil {
			if markErr := s.repo.MarkProvisioningStep(user.ID, step, ProvisionStatusFailed, err); markErr != nil {
				log.Printf("auth: catat kegagalan buka tenant %s: %v", user.ID, markErr)
			}
			return nil, fmt.Errorf("buka database tenant: %w", err)
		}
		defer tenantDB.Release()
		taskRepo := tasks.NewRepository(tenantDB.DB)
		if err := taskRepo.WithUserDB(s.repo.db).EnsureCollections(); err != nil {
			if markErr := s.repo.MarkProvisioningStep(user.ID, step, ProvisionStatusFailed, err); markErr != nil {
				log.Printf("auth: catat kegagalan schema tenant %s: %v", user.ID, markErr)
			}
			return nil, fmt.Errorf("siapkan schema tenant: %w", err)
		}
		if err := s.repo.MarkProvisioningStep(user.ID, ProvisionStepTenantReady, ProvisionStatusPending, nil); err != nil {
			return nil, err
		}
		seedDB = tenantDB.DB
	}
	starterSprints, err := sprints.SeedStarterSprints(seedDB, user.ID, user.CreatedAt)
	if err != nil {
		if markErr := s.repo.MarkProvisioningStep(user.ID, step, ProvisionStatusFailed, err); markErr != nil {
			log.Printf("auth: catat kegagalan seed sprint tenant %s: %v", user.ID, markErr)
		}
		return nil, fmt.Errorf("buat sprint awal: %w", err)
	}
	sprintIDs := make([]string, 0, len(starterSprints))
	for _, sprint := range starterSprints {
		sprintIDs = append(sprintIDs, sprint.ID)
	}
	if err := tasks.SeedStarterTasksWithStatusHistory(seedDB, user.ID, lang, user.CreatedAt, sprintIDs...); err != nil {
		if markErr := s.repo.MarkProvisioningStep(user.ID, step, ProvisionStatusFailed, err); markErr != nil {
			log.Printf("auth: catat kegagalan seed tenant %s: %v", user.ID, markErr)
		}
		return nil, fmt.Errorf("isi data awal tenant: %w", err)
	}
	if err := messages.SeedStarterMessages(seedDB, user.ID, lang, user.CreatedAt); err != nil {
		if markErr := s.repo.MarkProvisioningStep(user.ID, step, ProvisionStatusFailed, err); markErr != nil {
			log.Printf("auth: catat kegagalan seed pesan tenant %s: %v", user.ID, markErr)
		}
		return nil, fmt.Errorf("isi pesan awal: %w", err)
	}
	if captureSeedEnabled() {
		if err := workspaces.SeedStarterWorkspaces(seedDB, user.ID, user.CreatedAt); err != nil {
			log.Printf("auth: capture seed error: %v", err)
			if markErr := s.repo.MarkProvisioningStep(user.ID, step, ProvisionStatusFailed, err); markErr != nil {
				log.Printf("auth: catat kegagalan seed workspace tenant %s: %v", user.ID, markErr)
			}
			return nil, fmt.Errorf("isi workspace awal: %w", err)
		}
	}
	if _, err := tasks.ProcessStatusOutboxBatch(context.Background(), seedDB, 100); err != nil {
		if markErr := s.repo.MarkProvisioningStep(user.ID, step, ProvisionStatusFailed, err); markErr != nil {
			log.Printf("auth: catat kegagalan proyeksi status seed %s: %v", user.ID, markErr)
		}
		return nil, fmt.Errorf("proyeksikan status data awal: %w", err)
	}
	for {
		processed, err := tasks.ProcessSprintBurndownOutboxBatch(
			context.Background(), seedDB, 100,
		)
		if err != nil {
			if markErr := s.repo.MarkProvisioningStep(user.ID, step, ProvisionStatusFailed, err); markErr != nil {
				log.Printf("auth: catat kegagalan proyeksi sprint seed %s: %v", user.ID, markErr)
			}
			return nil, fmt.Errorf("proyeksikan chart data awal: %w", err)
		}
		if processed == 0 {
			break
		}
	}
	if framework.UserProvisionedHook != nil {
		if err := framework.UserProvisionedHook(context.Background(), user.ID); err != nil {
			if markErr := s.repo.MarkProvisioningStep(user.ID, step, ProvisionStatusFailed, err); markErr != nil {
				log.Printf("auth: catat kegagalan grant usage %s: %v", user.ID, markErr)
			}
			return nil, fmt.Errorf("beri grant usage awal: %w", err)
		}
	}
	if err := s.repo.MarkProvisioningStep(user.ID, ProvisionStepSeeded, ProvisionStatusComplete, nil); err != nil {
		return nil, err
	}
	return user, nil
}

// createSession membuat JWT stateless berisi ID pengguna dan masa berlaku.
func (s *Service) createSession(user *User) (*AuthResponse, error) {
	now := time.Now().UTC()
	claims := jwt.MapClaims{
		"sub": user.ID,
		"iat": now.Unix(),
		"exp": now.Add(s.tokenTTL).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.signingKey)
	if err != nil {
		return nil, err
	}
	return &AuthResponse{User: *user, Token: signed}, nil
}

// CurrentUserByToken memverifikasi JWT dan mengembalikan pengguna lengkap.
func (s *Service) CurrentUserByToken(token string) (*User, error) {
	id, err := s.UserIDFromToken(token)
	if err != nil || id == "" {
		return nil, nil
	}
	return s.getUserByID(id)
}

// UserIDFromToken memverifikasi JWT dan mengembalikan ID pengguna tanpa query DB.
func (s *Service) UserIDFromToken(token string) (string, error) {
	if token == "" {
		return "", nil
	}
	parsed, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("metode tanda tangan JWT tidak didukung")
		}
		return s.signingKey, nil
	})
	if err != nil || !parsed.Valid {
		return "", nil
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return "", nil
	}
	sub, _ := claims["sub"].(string)
	return sub, nil
}

func (s *Service) getUserByID(id string) (*User, error) {
	started := time.Now()
	user, err := s.repo.GetUserByID(id)
	result := "invalid"
	if err != nil {
		result = "error"
	} else if user != nil {
		result = "valid"
	}
	sessionLookupTotal.With(result).Inc()
	recordDuration(sessionLookupDuration, result, started)
	return user, err
}

// UpdateDisplayName menyimpan display name untuk user yang sedang login.
func (s *Service) UpdateDisplayName(userID, displayName string) error {
	displayName = strings.TrimSpace(displayName)
	if displayName == "" {
		return ErrInvalidDisplayName
	}
	if len(displayName) > 50 {
		return ErrInvalidDisplayName
	}
	return s.repo.SetDisplayName(userID, displayName)
}

func (s *Service) hashOTP(code string) string {
	mac := hmac.New(sha256.New, s.signingKey)
	_, _ = io.WriteString(mac, code)
	return hex.EncodeToString(mac.Sum(nil))
}

func normalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if len(email) > 254 {
		return "", ErrInvalidEmail
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || !strings.Contains(email, "@") {
		return "", ErrInvalidEmail
	}
	return email, nil
}

func newOTPCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func digitsOnly(value string) bool {
	for _, digit := range value {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	return true
}

func jobsEnabled() bool {
	v := os.Getenv("JOBS_ENABLED")
	if v == "" {
		return true
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return true
	}
	return b
}

func handleOTPDelivery(ctx context.Context, payload []byte) error {
	var p otpDeliveryPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	switch p.Channel {
	case "email":
		return sendOTPEmail(p.To, p.Code, p.Lang)
	case "whatsapp":
		if whatsapp.DefaultService == nil {
			return errors.New("whatsapp belum tersedia")
		}
		return whatsapp.DefaultService.SendOTP(ctx, p.To, p.Code)
	default:
		return fmt.Errorf("channel tidak dikenal: %s", p.Channel)
	}
}

func otpTTL() time.Duration {
	return durationEnv("OTP_TTL", 5*time.Minute)
}

func otpResendCooldown() time.Duration {
	return durationEnv("OTP_RESEND_COOLDOWN", time.Minute)
}

func otpMaxAttempts() int {
	value, err := strconv.Atoi(os.Getenv("OTP_MAX_ATTEMPTS"))
	if err != nil || value < 1 || value > 10 {
		return 5
	}
	return value
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	value, err := time.ParseDuration(os.Getenv(key))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func mustID() (string, error) {
	return appid.NewULID()
}

// captureSeedEnabled menentukan apakah seed workspace tambahan untuk capture/demo
// diaktifkan. Aktif pada mode development atau bila diminta eksplisit.
func captureSeedEnabled() bool {
	if os.Getenv("GATRA_SEED_WORKSPACES") == "1" {
		return true
	}
	if os.Getenv("GATRA_DEV") == "1" {
		return true
	}
	return os.Getenv("APP_ENV") == "development"
}

// requestOTPPhone mengirim kode OTP lewat WhatsApp.
func (s *Service) requestOTPPhone(phone, lang string) (string, int, error) {
	phone = whatsapp.NormalizePhone(phone)
	if phone == "" || !digitsOnly(phone) {
		return "", 0, ErrInvalidPhone
	}
	if whatsapp.DefaultService == nil {
		return "", 0, errors.New("whatsapp belum tersedia")
	}
	if !whatsapp.DefaultService.AllowRateLimit(phone, "") {
		return "", 0, ErrOTPTooFrequent
	}
	code, err := whatsapp.DefaultService.CreateOTP(phone)
	if err != nil {
		return "", 0, err
	}

	devMode := developmentOTPEnabled()
	now := time.Now().UTC()

	// Enqueue bila jobs aktif.
	if !jobsEnabled() {
		otpDeliveryEnqueueTotal.With("whatsapp", "disabled").Inc()
	} else {
		requestID, idErr := mustID()
		if idErr != nil {
			requestID = phone
		}
		payload := otpDeliveryPayload{
			RequestID: requestID,
			Channel:   "whatsapp",
			To:        phone,
			Code:      code,
			ExpiresAt: now.Add(5 * time.Minute).Format(time.RFC3339),
			Lang:      lang,
		}
		data, merr := jobs.MarshalPayload(payload)
		if merr == nil {
			dedupeKey := "otp:whatsapp:" + requestID
			if _, enqErr := jobs.Enqueue(context.Background(), jobs.EnqueueRequest{
				Name:      otpDeliveryJob,
				Payload:   data,
				DedupeKey: dedupeKey,
			}); enqErr == nil {
				if devMode {
					return code, 0, nil
				}
				return "", 0, nil
			}
			// enqueue gagal -> fallback sinkron
		}
	}

	// Fallback sinkron.
	if err := whatsapp.DefaultService.SendOTP(context.Background(), phone, code); err != nil {
		log.Printf("auth: gagal kirim OTP WhatsApp ke %s: %v", phone, err)
		otpDeliveryFallbackTotal.With("whatsapp", "failure").Inc()
	} else {
		otpDeliveryFallbackTotal.With("whatsapp", "success").Inc()
	}
	if devMode {
		return code, 0, nil
	}
	return "", 0, nil
}

// verifyOTPPhoneAndLogin memverifikasi kode WhatsApp lalu membuat sesi.
func (s *Service) verifyOTPPhoneAndLogin(phone, code, lang string) (*AuthResponse, error) {
	phone = whatsapp.NormalizePhone(phone)
	if phone == "" || !digitsOnly(phone) {
		return nil, ErrInvalidPhone
	}
	code = strings.TrimSpace(code)
	if len(code) != 6 || !digitsOnly(code) {
		return nil, ErrOTPInvalid
	}
	if whatsapp.DefaultService == nil {
		return nil, errors.New("whatsapp belum tersedia")
	}
	if !whatsapp.DefaultService.VerifyOTP(phone, code) {
		return nil, ErrOTPInvalid
	}
	user, err := s.ensureUserAndProvision(phone, lang)
	if err != nil {
		return nil, err
	}
	return s.createSession(user)
}
