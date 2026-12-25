package framework

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

// Logging mencatat setiap permintaan HTTP.
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		requestID := w.Header().Get("X-Request-ID")
		if requestID == "" {
			requestID = "-"
		}
		cfRay := r.Header.Get("CF-Ray")
		if cfRay == "" {
			cfRay = "-"
		}
		log.Printf("%s %s %s request_id=%s cf_ray=%s %v", r.Method, r.URL.Path, r.RemoteAddr, requestID, cfRay, time.Since(start))
	})
}

// Recovery mencegah panic mematikan server.
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic: %v", rec)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// Security menambahkan header keamanan dasar.
func Security(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

// RequestID menambahkan header X-Request-ID ke setiap respons.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = genID()
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r)
	})
}

func genID() string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, 16)
	for i := range b {
		b[i] = chars[i%len(chars)]
	}
	return string(b)
}

// Private memerlukan sesi pengguna yang valid; jika tidak, mengembalikan 401.
func Private(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, ok, err := ResolveCurrentUser(r)
		if err != nil {
			log.Printf("verify session: %v", err)
			ErrorJSON(w, http.StatusInternalServerError, T(Resolve(r), "err.user_failed"))
			return
		}
		if !ok {
			ExpireSessionCookie(w)
			ErrorJSON(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// CurrentUser mengembalikan ID pengguna dari sesi (diimplementasikan oleh modul auth).
var CurrentUser = func(r *http.Request) (string, bool) {
	return "", false
}

// ResolveCurrentUser memisahkan sesi tidak valid dari kegagalan memeriksa sesi.
var ResolveCurrentUser = func(r *http.Request) (string, bool, error) {
	userID, ok := CurrentUser(r)
	return userID, ok, nil
}

// CurrentUserDisplayName mengembalikan nama tampilan pengguna dari sesi
// (diimplementasikan oleh modul auth).
var CurrentUserDisplayName = func(r *http.Request) string {
	return ""
}

// CurrentUserUsername mengembalikan username pengguna dari sesi
// (diimplementasikan oleh modul auth).
var CurrentUserUsername = func(r *http.Request) string {
	return ""
}

// JSON menulisi respons JSON.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// ErrorJSON menulisi respons kesalahan JSON.
func ErrorJSON(w http.ResponseWriter, status int, message string) {
	JSON(w, status, map[string]string{"error": message})
}

// ExpireSessionCookie menghapus cookie sesi yang sudah tidak valid.
func ExpireSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "gatra_session",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   os.Getenv("APP_ENV") == "production",
		MaxAge:   -1,
		Expires:  time.Now().Add(-time.Hour),
	})
}
