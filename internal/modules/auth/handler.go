// Package auth — handler HTTP untuk autentikasi.
package auth

import (
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gatralaya/framework/internal/core/middleware"
)

// Handler menangani permintaan auth.
type Handler struct {
	service *Service
	page    *template.Template
}

// NewHandler membuat handler auth.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service, page: parsePage()}
}

// loginPage menampilkan wrapper halaman login (page/login.gohtml); UI diisi React lewat auth.js.
func (h *Handler) loginPage(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(map[string]any{"path": "/login"})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.page.ExecuteTemplate(w, "login.gohtml", map[string]any{"InitialData": template.JS(data)}); err != nil {
		log.Printf("render login page: %v", err)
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

	res, err := h.service.RegisterAndLogin(req.Email, req.Password)
	if err != nil {
		if errors.Is(err, ErrEmailExists) {
			middleware.ErrorJSON(w, http.StatusConflict, err.Error())
			return
		}
		log.Printf("register: %v", err)
		middleware.ErrorJSON(w, http.StatusInternalServerError, "gagal mendaftar")
		return
	}
	setSessionCookie(w, res.Token)
	middleware.JSON(w, http.StatusCreated, map[string]any{"user": res.User})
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
