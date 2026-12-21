// Package auth menyediakan autentikasi tanpa kata sandi melalui OTP email.
package auth

// User merekam akun pengguna.
type User struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	CreatedAt   string `json:"created_at"`
}

// OTPRequest adalah body permintaan kode masuk.
type OTPRequest struct {
	Email string `json:"email"`
}

// OTPVerifyRequest adalah body verifikasi kode masuk.
type OTPVerifyRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

// AuthResponse adalah respons setelah sesi berhasil dibuat.
type AuthResponse struct {
	User  User   `json:"user"`
	Token string `json:"token"`
}
