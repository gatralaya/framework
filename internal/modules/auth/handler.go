// Package auth — handler HTTP untuk autentikasi.
package auth

import (
	"encoding/json"
	"errors"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/jobs"
)

// Handler menangani permintaan auth.
type Handler struct {
	service *Service
	page    *template.Template
	baseURL string
}

// NewHandler membuat handler auth.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service, page: parsePage()}
}

// WithBaseURL configures absolute URLs used by rendered page metadata.
func (h *Handler) WithBaseURL(baseURL string) *Handler {
	h.baseURL = baseURL
	return h
}

// authPage menampilkan halaman auth (view/pages/auth.gohtml) untuk pengguna yang sudah login.
func (h *Handler) authPage(w http.ResponseWriter, r *http.Request) {
	userID, ok, err := framework.ResolveCurrentUser(r)
	if err != nil {
		log.Printf("auth page session validation: %v", err)
		http.Error(w, framework.T(framework.Resolve(r), "err.user_failed"), http.StatusInternalServerError)
		return
	}
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	lang := framework.Resolve(r)
	data, _ := json.Marshal(map[string]any{
		"path":  r.URL.RequestURI(),
		"lang":  lang,
		"menu":  framework.MenuForUser(userID),
		"brand": framework.Brand(),
	})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	page := struct {
		InitialData template.JS
		OGImage     string
		framework.PageData
	}{
		InitialData: template.JS(data),
		OGImage:     framework.OGImageURL(h.baseURL),
		PageData:    framework.PageData{Lang: lang},
	}
	if err := h.page.ExecuteTemplate(w, "auth.gohtml", page); err != nil {
		log.Printf("render auth page: %v", err)
	}
}

// loginPage menampilkan halaman masuk mandiri (view/pages/login.gohtml).
func (h *Handler) loginPage(w http.ResponseWriter, r *http.Request) {
	lang := framework.Resolve(r)
	data, _ := json.Marshal(map[string]string{
		"path": "/login",
		"lang": lang,
	})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	page := struct {
		InitialData template.JS
		OGImage     string
		framework.PageData
	}{
		InitialData: template.JS(data),
		OGImage:     framework.OGImageURL(h.baseURL),
		PageData:    framework.PageData{Lang: lang},
	}
	if err := h.page.ExecuteTemplate(w, "login.gohtml", page); err != nil {
		log.Printf("render login page: %v", err)
	}
}

func otpIdentifier(req OTPRequest) string {
	for _, candidate := range []string{req.Email, req.Phone, req.Username} {
		if value := strings.TrimSpace(candidate); value != "" {
			return value
		}
	}
	return ""
}

func writeOTPError(w http.ResponseWriter, lang string, err error, retryAfter int) {
	switch {
	case errors.Is(err, ErrCapacityFull):
		writeCapacityFull(w, lang)
	case errors.Is(err, ErrInvalidEmail), errors.Is(err, ErrInvalidPhone), errors.Is(err, ErrInvalidUsername):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.invalid_contact"))
	case errors.Is(err, ErrIdentifierTaken):
		framework.ErrorJSON(w, http.StatusConflict, framework.T(lang, "err.identifier_taken"))
	case errors.Is(err, ErrUserNotRegistered), errors.Is(err, ErrSetupRequired):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.user_not_registered"))
	case errors.Is(err, ErrWhatsAppUnavailable):
		framework.ErrorJSON(w, http.StatusServiceUnavailable, framework.T(lang, "err.whatsapp_unavailable"))
	case errors.Is(err, ErrOTPTooFrequent):
		if retryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
		}
		framework.ErrorJSON(w, http.StatusTooManyRequests, framework.T(lang, "err.otp_too_frequent"))
	case errors.Is(err, ErrOTPExpired):
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(lang, "err.otp_expired"))
	case errors.Is(err, ErrOTPLocked):
		framework.ErrorJSON(w, http.StatusTooManyRequests, framework.T(lang, "err.otp_locked"))
	case errors.Is(err, ErrOTPInvalid):
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(lang, "err.otp_invalid"))
	case errors.Is(err, ErrOTPSendFailed):
		log.Printf("auth OTP: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.otp_send_failed"))
	default:
		log.Printf("auth OTP: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.login_failed"))
	}
}

func writeOTPResponse(w http.ResponseWriter, devCode string) {
	response := map[string]any{"ok": true}
	if devCode != "" {
		response["dev_code"] = devCode
	}
	framework.JSON(w, http.StatusOK, response)
}

func (h *Handler) requestOTP(w http.ResponseWriter, r *http.Request) {
	lang := framework.Resolve(r)
	if h.service != nil && h.service.AdmissionFull() {
		writeCapacityFull(w, lang)
		return
	}
	var req OTPRequest
	if err := decodeBody(w, r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.invalid_body"))
		return
	}
	identifier := otpIdentifier(req)
	if identifier == "" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.required_otp_fields"))
		return
	}

	jobID, devCode, retryAfter, err := h.service.RequestOTP(identifier, lang)
	if err != nil {
		writeOTPError(w, lang, err, retryAfter)
		return
	}
	if jobID != "" {
		framework.JSON(w, http.StatusAccepted, map[string]any{"job_id": jobID})
		return
	}
	writeOTPResponse(w, devCode)
}

func (h *Handler) setup(w http.ResponseWriter, r *http.Request) {
	lang := framework.Resolve(r)
	if h.service != nil && h.service.AdmissionFull() {
		writeCapacityFull(w, lang)
		return
	}
	var req SetupRequest
	if err := decodeBody(w, r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.invalid_body"))
		return
	}
	jobID, devCode, retryAfter, err := h.service.Setup(req, lang)
	if err != nil {
		writeOTPError(w, lang, err, retryAfter)
		return
	}
	if jobID != "" {
		framework.JSON(w, http.StatusAccepted, map[string]any{"job_id": jobID})
		return
	}
	// Sesi dibuat hanya setelah kode OTP diverifikasi.
	writeOTPResponse(w, devCode)
}

func (h *Handler) verifyOTP(w http.ResponseWriter, r *http.Request) {
	lang := framework.Resolve(r)
	if h.service != nil && h.service.AdmissionFull() {
		writeCapacityFull(w, lang)
		return
	}
	var req OTPVerifyRequest
	if err := decodeBody(w, r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.invalid_body"))
		return
	}
	identifier := otpIdentifier(OTPRequest{
		Email: req.Email, Phone: req.Phone, Username: req.Username,
	})
	if identifier == "" || strings.TrimSpace(req.Code) == "" {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.required_otp_fields"))
		return
	}

	jobID, res, err := h.service.VerifyOTPAndLogin(identifier, req.Code, lang)
	if err != nil {
		writeOTPError(w, lang, err, 0)
		return
	}
	if jobID != "" {
		framework.JSON(w, http.StatusAccepted, map[string]any{"job_id": jobID})
		return
	}

	setSessionCookie(w, res.Token)
	framework.JSON(w, http.StatusOK, map[string]any{"user": res.User})
}

func (h *Handler) finalizeProvision(w http.ResponseWriter, r *http.Request) {
	lang := framework.Resolve(r)
	var req struct {
		JobID string `json:"job_id"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.invalid_body"))
		return
	}
	job, err := jobs.Get(r.Context(), req.JobID)
	if err != nil {
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(lang, "err.user_failed"))
		return
	}
	if job.Status != "done" {
		framework.ErrorJSON(w, http.StatusAccepted, framework.T(lang, "err.user_failed"))
		return
	}
	result := job.Result
	token, _ := result["token"].(string)
	userID, _ := result["user_id"].(string)
	if token == "" || userID == "" {
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.user_failed"))
		return
	}
	setSessionCookie(w, token)
	user, err := h.service.CurrentUserByToken(token)
	if err != nil || user == nil {
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.user_failed"))
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"ok": true, "user": user})
}

func (h *Handler) regenerateToken(w http.ResponseWriter, r *http.Request) {
	lang := framework.Resolve(r)
	userID, ok, err := framework.ResolveCurrentUser(r)
	if err != nil {
		log.Printf("regenerate token session validation: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.user_failed"))
		return
	}
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(lang, "err.unauthorized"))
		return
	}
	user, err := h.service.getUserByID(userID)
	if err != nil || user == nil {
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.user_failed"))
		return
	}
	if _, err := h.service.IncrementTokenVersion(userID); err != nil {
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.user_failed"))
		return
	}
	resp, err := h.service.createSession(user)
	if err != nil {
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.user_failed"))
		return
	}
	setSessionCookie(w, resp.Token)
	framework.JSON(w, http.StatusOK, map[string]string{"token": resp.Token})
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	// JWT stateless: logout cukup menghapus cookie di klien. Tidak ada sesi
	// di database yang perlu dihapus.
	clearSessionCookie(w)
	framework.JSON(w, http.StatusOK, map[string]string{"status": framework.T(framework.Resolve(r), "err.logged_out")})
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	lang := framework.Resolve(r)
	_, ok, err := framework.ResolveCurrentUser(r)
	if err != nil {
		log.Printf("me session validation: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.user_failed"))
		return
	}
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(lang, "err.unauthorized"))
		return
	}
	user, err := h.service.CurrentUserByToken(sessionToken(r))
	if err != nil {
		log.Printf("me: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.user_failed"))
		return
	}
	if user == nil {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(lang, "err.invalid_session"))
		return
	}
	contactEmail := ""
	if ids, err := h.service.UserIdentifiers(user.ID); err == nil && ids != nil {
		contactEmail = ids["email"]
	}
	framework.JSON(w, http.StatusOK, map[string]any{"user": map[string]string{"id": user.ID, "email": user.Email, "username": user.Username, "phone": user.Phone, "contact_email": contactEmail, "display_name": user.DisplayName}})
}

func (h *Handler) updateDisplayName(w http.ResponseWriter, r *http.Request) {
	lang := framework.Resolve(r)
	userID, ok, err := framework.ResolveCurrentUser(r)
	if err != nil {
		log.Printf("update display name session validation: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.user_failed"))
		return
	}
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(lang, "err.unauthorized"))
		return
	}
	var req struct {
		DisplayName string `json:"display_name"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.invalid_body"))
		return
	}
	jobID, err := h.service.UpdateDisplayName(userID, req.DisplayName)
	if err != nil {
		if errors.Is(err, ErrInvalidDisplayName) {
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.invalid_display_name"))
			return
		}
		log.Printf("update display name: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.user_failed"))
		return
	}
	if jobID != "" {
		framework.JSON(w, http.StatusAccepted, map[string]any{"job_id": jobID})
		return
	}
	user, err := h.service.CurrentUserByToken(sessionToken(r))
	if err != nil || user == nil {
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.user_failed"))
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"user": map[string]string{"id": user.ID, "email": user.Email, "username": user.Username, "display_name": user.DisplayName}})
}

func (h *Handler) updateSettings(w http.ResponseWriter, r *http.Request) {
	lang := framework.Resolve(r)
	userID, ok, err := framework.ResolveCurrentUser(r)
	if err != nil {
		log.Printf("update settings session validation: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.user_failed"))
		return
	}
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(lang, "err.unauthorized"))
		return
	}
	var req struct {
		Username    string `json:"username"`
		Phone       string `json:"phone"`
		Email       string `json:"email"`
		DisplayName string `json:"display_name"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.invalid_body"))
		return
	}
	jobIDs := []string{}
	if req.DisplayName != "" {
		if id, err := h.service.UpdateDisplayName(userID, req.DisplayName); err != nil {
			if errors.Is(err, ErrInvalidDisplayName) {
				framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.invalid_display_name"))
				return
			}
			log.Printf("update display name: %v", err)
			framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.user_failed"))
			return
		} else if id != "" {
			jobIDs = append(jobIDs, id)
		}
	}
	if ids, err := h.service.UpdateSettings(userID, req.Username, req.Phone, req.Email); err != nil {
		switch {
		case errors.Is(err, ErrInvalidUsername), errors.Is(err, ErrInvalidPhone), errors.Is(err, ErrInvalidEmail):
			framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.invalid_contact"))
		case errors.Is(err, ErrIdentifierTaken):
			framework.ErrorJSON(w, http.StatusConflict, framework.T(lang, "err.identifier_taken"))
		default:
			log.Printf("update settings: %v", err)
			framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.user_failed"))
		}
		return
	} else {
		jobIDs = append(jobIDs, ids...)
	}
	if len(jobIDs) > 0 {
		framework.JSON(w, http.StatusAccepted, map[string]any{"job_ids": jobIDs})
		return
	}
	user, err := h.service.CurrentUserByToken(sessionToken(r))
	if err != nil || user == nil {
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.user_failed"))
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"user": map[string]string{"id": user.ID, "email": user.Email, "username": user.Username, "display_name": user.DisplayName}})
}

func decodeBody(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	return json.NewDecoder(r.Body).Decode(v)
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

func writeCapacityFull(w http.ResponseWriter, lang string) {
	framework.JSON(w, http.StatusServiceUnavailable, map[string]string{
		"code":  "CAPACITY_FULL",
		"error": framework.T(lang, "err.capacity_full"),
	})
}
