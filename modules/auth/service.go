// Package auth — logika bisnis autentikasi dan manajemen sesi.
package auth

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"log"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Service mengkoordinasikan repository dan kebijakan auth.
type Service struct {
	repo          *Repository
	tokenTTL      time.Duration
	bcryptCost    int
	sessionCookie string
}

// NewService membuat service auth.
func NewService(repo *Repository) *Service {
	return &Service{
		repo:          repo,
		tokenTTL:      24 * time.Hour,
		bcryptCost:    bcrypt.DefaultCost,
		sessionCookie: "gatra_session",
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

// GenerateToken membuat token sesi acak aman.
func (s *Service) GenerateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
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

func (s *Service) createSession(user *User) (*AuthResponse, error) {
	token, err := s.GenerateToken()
	if err != nil {
		return nil, err
	}
	expires := time.Now().UTC().Add(s.tokenTTL).Format(time.RFC3339)
	id := mustID()
	if err := s.repo.CreateSession(id, user.ID, token, expires); err != nil {
		return nil, err
	}
	return &AuthResponse{User: User{ID: user.ID, Email: user.Email, CreatedAt: user.CreatedAt}, Token: token}, nil
}

// Logout menghapus sesi berdasarkan token.
func (s *Service) Logout(token string) error {
	return s.repo.DeleteSession(token)
}

// CurrentUserByToken mengembalikan pengguna yang terkait dengan token sesi yang valid.
func (s *Service) CurrentUserByToken(token string) (*User, error) {
	sess, err := s.repo.GetSessionByToken(token, Now())
	if err != nil {
		return nil, err
	}
	if sess == nil {
		return nil, nil
	}
	return s.getUserByID(sess.UserID)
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
