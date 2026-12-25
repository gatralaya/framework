// Package auth menyediakan autentikasi tanpa kata sandi melalui OTP WhatsApp atau email.
package auth

// User merekam akun pengguna.
type User struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Username    string `json:"username,omitempty"`
	Phone       string `json:"phone,omitempty"`
	DisplayName string `json:"display_name"`
	CreatedAt   string `json:"created_at"`
}

// OTPRequest adalah body permintaan kode masuk.
type OTPRequest struct {
	Email    string `json:"email"`
	Phone    string `json:"phone,omitempty"`
	Username string `json:"username,omitempty"`
}

// OTPVerifyRequest adalah body verifikasi kode masuk.
type OTPVerifyRequest struct {
	Email    string `json:"email"`
	Phone    string `json:"phone,omitempty"`
	Username string `json:"username,omitempty"`
	Code     string `json:"code"`
}

// SetupRequest adalah body pendaftaran kontak user (setup tab).
type SetupRequest struct {
	Username string `json:"username"`
	Phone    string `json:"phone"`
	Email    string `json:"email,omitempty"`
}

// AuthResponse adalah respons setelah sesi berhasil dibuat.
type AuthResponse struct {
	User  User   `json:"user"`
	Token string `json:"token"`
}

// IdentifierMatch adalah hasil pencarian user berdasarkan identifier.
type IdentifierMatch struct {
	UserID string `json:"user_id"`
	Email  string `json:"email,omitempty"`
	Phone  string `json:"phone,omitempty"`
}
