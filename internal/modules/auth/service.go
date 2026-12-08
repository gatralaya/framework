// Package auth — logika bisnis autentikasi dan manajemen sesi.
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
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

	"github.com/gatralaya/framework/internal/framework"
	appid "github.com/gatralaya/framework/internal/framework/id"
	"github.com/gatralaya/framework/internal/modules/tasks"
	"github.com/golang-jwt/jwt/v5"
)

// Service mengkoordinasikan repository dan kebijakan auth.
type Service struct {
	repo       *Repository
	tokenTTL   time.Duration
	signingKey []byte
	tenants    *framework.TenantDatabaseResolver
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

var (
	// ErrInvalidEmail menunjukkan alamat email tidak valid.
	ErrInvalidEmail = errors.New("email tidak valid")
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
)

// RequestOTP membuat kode sekali pakai dan mengirimkannya ke email atau log development.
func (s *Service) RequestOTP(email, lang string) (devCode string, retryAfter int, err error) {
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

	if developmentOTPEnabled() {
		if !smtpConfigured() {
			log.Printf("auth: development OTP for %s: %s", email, code)
			return code, 0, nil
		}
		if err := sendOTPEmail(email, code, lang); err != nil {
			// Di development, kegagalan SMTP (mis. kuota Gmail habis) tidak
			// boleh mengunci pengguna: kode tetap bisa dipakai dari respons.
			log.Printf("auth: development OTP for %s gagal dikirim (%v); memakai dev code", email, err)
			return code, 0, nil
		}
		log.Printf("auth: development OTP for %s sent: %s", email, code)
		return code, 0, nil
	}

	if err := sendOTPEmail(email, code, lang); err != nil {
		if deleteErr := s.repo.DeleteOTP(email, codeHash); deleteErr != nil {
			log.Printf("auth: remove undelivered OTP: %v", deleteErr)
		}
		return "", 0, fmt.Errorf("%w: %v", ErrOTPSendFailed, err)
	}
	return "", 0, nil
}

// VerifyOTPAndLogin memverifikasi kode, membuat akun bila perlu, lalu membuat sesi.
func (s *Service) VerifyOTPAndLogin(email, code, lang string) (*AuthResponse, error) {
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

	user, err := s.repo.GetUserByEmail(email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		id, err := mustID()
		if err != nil {
			return nil, err
		}
		user = &User{ID: id, Email: email, CreatedAt: time.Now().UTC().Format(time.RFC3339)}
		if err := s.repo.CreateUserFromStore(user.ID, user.Email); err != nil {
			return nil, err
		}
		if s.tenants != nil {
			tenantDB, err := s.tenants.Open(user.ID)
			if err != nil {
				_ = s.repo.DeleteUser(user.ID)
				return nil, err
			}
			taskRepo := tasks.NewRepository(tenantDB.DB)
			if err := taskRepo.RunMigrations(); err != nil {
				_ = s.repo.DeleteUser(user.ID)
				return nil, err
			}
			tx, err := tenantDB.Begin()
			if err != nil {
				_ = s.repo.DeleteUser(user.ID)
				return nil, err
			}
			createErr := tasks.SeedStarterTasks(tx, user.ID, lang, user.CreatedAt)
			if createErr == nil {
				createErr = tx.Commit()
			} else {
				_ = tx.Rollback()
			}
			if createErr != nil {
				_ = s.repo.DeleteUser(user.ID)
				return nil, createErr
			}
		} else {
			tx, err := s.repo.db.Begin()
			if err != nil {
				_ = s.repo.DeleteUser(user.ID)
				return nil, err
			}
			createErr := tasks.SeedStarterTasks(tx, user.ID, lang, user.CreatedAt)
			if createErr == nil {
				createErr = tx.Commit()
			} else {
				_ = tx.Rollback()
			}
			if createErr != nil {
				_ = s.repo.DeleteUser(user.ID)
				return nil, createErr
			}
		}
	}
	return s.createSession(user)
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
	return s.repo.GetUserByID(id)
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
