// Package auth — logika bisnis autentikasi dan manajemen sesi.
package auth

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"log"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// Service mengkoordinasikan repository dan kebijakan auth.
type Service struct {
	repo          *Repository
	tokenTTL      time.Duration
	bcryptCost    int
	sessionCookie string
	signingKey    []byte
}

// NewService membuat service auth. Kunci penandatanganan JWT diambil dari
// SESSION_SECRET; wajib sama untuk semua instance agar cookie valid lintas
// instance (stateless, tanpa session store bersama).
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
		repo:          repo,
		tokenTTL:      24 * time.Hour,
		bcryptCost:    bcrypt.DefaultCost,
		sessionCookie: "gatra_session",
		signingKey:    []byte(secret),
	}
}

// HashPassword menghasilkan hash bcrypt dari kata sandi.
func (s *Service) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// VerifyPassword membandingkan kata sandi dengan hash.
func (s *Service) VerifyPassword(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// Now mengembalikan waktu UTC dalam format RFC3339 (dapat di-override untuk tes).
var Now = func() string { return time.Now().UTC().Format(time.RFC3339) }

// RegisterUser mendaftarkan pengguna baru. Mengembalikan ErrEmailExists bila email terdaftar.
func (s *Service) RegisterUser(email, password string) (*User, error) {
	exists, err := s.emailExists(email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrEmailExists
	}

	hash, err := s.HashPassword(password)
	if err != nil {
		return nil, err
	}

	id := mustID()
	now := Now()
	if err := s.repo.CreateUser(id, email, hash, now); err != nil {
		return nil, err
	}
	return &User{ID: id, Email: email, CreatedAt: now}, nil
}

// RegisterAndLogin mendaftarkan pengguna baru lalu langsung membuat sesi.
func (s *Service) RegisterAndLogin(email, password string) (*AuthResponse, error) {
	user, err := s.RegisterUser(email, password)
	if err != nil {
		return nil, err
	}
	return s.createSession(user)
}

// Authenticate memverifikasi kredensial dan membuat sesi. Mengembalikan user + token.
func (s *Service) Authenticate(email, password string) (*AuthResponse, error) {
	user, err := s.repo.GetUserByEmail(email)
	if err != nil {
		return nil, err
	}
	if user == nil || !s.VerifyPassword(password, user.Password) {
		return nil, ErrInvalidCredentials
	}
	return s.createSession(user)
}

// createSession membuat JWT stateless berisi ID pengguna dan masa berlaku.
// Tidak ada baris ditulis ke tabel sessions — cookie saja cukup untuk
// memverifikasi identitas di request berikutnya (tanpa query database).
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
	return &AuthResponse{User: User{ID: user.ID, Email: user.Email, CreatedAt: user.CreatedAt}, Token: signed}, nil
}

// CurrentUserByToken memverifikasi JWT (tanda tangan + exp) dan mengembalikan
// pengguna. Untuk user ID saja (dipakai framework.CurrentUser) gunakan
// UserIDFromToken yang benar-benar nol query DB. Fungsi ini tetap menyediakan
// data user lengkap untuk endpoint /api/auth/me.
func (s *Service) CurrentUserByToken(token string) (*User, error) {
	id, err := s.UserIDFromToken(token)
	if err != nil || id == "" {
		return nil, nil
	}
	return s.getUserByID(id)
}

// UserIDFromToken memverifikasi JWT dan mengembalikan user ID tanpa menyentuh
// database sama sekali — dipakai oleh framework.CurrentUser tiap request.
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
		return "", nil // token invalid/kedaluwarsa = tamu, bukan error
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return "", nil
	}
	sub, _ := claims["sub"].(string)
	return sub, nil
}

func (s *Service) getUserByID(id string) (*User, error) {
	row := s.repo.db.QueryRow(`SELECT id, email, password_hash, created_at FROM users WHERE id = ?`, id)
	u := &User{}
	var pw string
	if err := row.Scan(&u.ID, &u.Email, &pw, &u.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	u.Password = pw
	return u, nil
}

var (
	// ErrEmailExists dikembalikan saat email sudah terdaftar.
	ErrEmailExists = errors.New("email sudah terdaftar")
	// ErrInvalidCredentials dikembalikan saat email/kata sandi salah.
	ErrInvalidCredentials = errors.New("email atau kata sandi salah")
)

func (s *Service) emailExists(email string) (bool, error) {
	u, err := s.repo.GetUserByEmail(email)
	if err != nil {
		return false, err
	}
	return u != nil, nil
}

func mustID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		log.Printf("peringatan generate ID: %v", err)
	}
	return base64.URLEncoding.EncodeToString(b)
}
