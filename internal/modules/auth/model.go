// Package auth menyediakan autentikasi berbasis email dan kata sandi dengan sesi cookie.
package auth

// User merekam akun pengguna.
type User struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Password  string `json:"-"` // never serialized
	CreatedAt string `json:"created_at"`
}

// Session merekam sesi login aktif.
type Session struct {
	ID        string `json:"id"`
	UserID    string `json:"-"`
	Token     string `json:"-"`
	ExpiresAt string `json:"-"`
}

// RegisterRequest adalah body pendaftaran.
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginRequest adalah body masuk.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthResponse adalah respons auth yang umum.
type AuthResponse struct {
	User  User   `json:"user"`
	Token string `json:"token"`
}
