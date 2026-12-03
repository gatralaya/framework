// Package auth — handler HTTP untuk autentikasi.
package auth

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gatralaya/gatra/core/middleware"
	"github.com/gatralaya/gatra/core/router"
)

// Handler menangani permintaan auth.
type Handler struct {
	service *Service
}

// NewHandler membuat handler auth.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Routes mengembalikan rute auth.
func (h *Handler) Routes() []router.Route {
	return []router.Route{
		{Method: "POST", Path: "/auth/register", Handler: h.register, Access: router.AccessPublic},
		{Method: "POST", Path: "/auth/login", Handler: h.login, Access: router.AccessPublic},
		{Method: "POST", Path: "/auth/logout", Handler: h.logout, Access: router.AccessPrivate},
		{Method: "GET", Path: "/auth/me", Handler: h.me, Access: router.AccessPrivate},
	}
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := decodeBody(r, &req); err != nil {
		middleware.ErrorJSON(w, http.StatusBadRequest, "body tidak valid")
		return
	}
	if req.Email == "" || req.Password == "" {
		middleware.ErrorJSON(w, http.StatusBadRequest, "email dan kata sandi wajib diisi")
		return
	}

	user, err := h.service.RegisterUser(req.Email, req.Password)
	if err != nil {
		if errors.Is(err, ErrEmailExists) {
			middleware.ErrorJSON(w, http.StatusConflict, err.Error())
			return
		}
		log.Printf("register: %v", err)
		middleware.ErrorJSON(w, http.StatusInternalServerError, "gagal mendaftar")
		return
	}
	middleware.JSON(w, http.StatusCreated, map[string]any{"user": user})
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := decodeBody(r, &req); err != nil {
		middleware.ErrorJSON(w, http.StatusBadRequest, "body tidak valid")
		return
	}

	res, err := h.service.Authenticate(req.Email, req.Password)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			middleware.ErrorJSON(w, http.StatusUnauthorized, err.Error())
			return
		}
		log.Printf("login: %v", err)
		middleware.ErrorJSON(w, http.StatusInternalServerError, "gagal masuk")
		return
	}

	setSessionCookie(w, res.Token)
	middleware.JSON(w, http.StatusOK, res)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	token := sessionToken(r)
	if token != "" {
		if err := h.service.Logout(token); err != nil {
			log.Printf("logout: %v", err)
		}
	}
	clearSessionCookie(w)
	middleware.JSON(w, http.StatusOK, map[string]string{"status": "logged out"})
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	_, ok := middleware.CurrentUser(r)
	if !ok {
		middleware.ErrorJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	user, err := h.service.CurrentUserByToken(sessionToken(r))
	if err != nil {
		log.Printf("me: %v", err)
		middleware.ErrorJSON(w, http.StatusInternalServerError, "gagal memuat pengguna")
		return
	}
	if user == nil {
		middleware.ErrorJSON(w, http.StatusUnauthorized, "sesi tidak valid")
		return
	}
	middleware.JSON(w, http.StatusOK, map[string]any{"user": map[string]string{"id": user.ID, "email": user.Email}})
}

func decodeBody(r *http.Request, v any) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, v)
}

func sessionToken(r *http.Request) string {
	c, err := r.Cookie("gatra_session")
	if err != nil {
		return ""
	}
	return c.Value
}

func setSessionCookie(w http.ResponseWriter, token string) {
	secure := os.Getenv("APP_ENV") == "production"
	http.SetCookie(w, &http.Cookie{
		Name:     "gatra_session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secure,
		MaxAge:   86400,
	})
}

func clearSessionCookie(w http.ResponseWriter) {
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
