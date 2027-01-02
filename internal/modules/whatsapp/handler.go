package whatsapp

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/pkg/collectionstore"
)

type Handler struct {
	service   *Service
	controlDB *sql.DB
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) WithControlDB(db *sql.DB) *Handler {
	h.controlDB = db
	return h
}

func (h *Handler) status(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.service.Status())
}

func (h *Handler) statusStream(w http.ResponseWriter, r *http.Request) {
	log.Printf("statusStream called path=%s", r.URL.Path)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	if data, err := json.Marshal(h.service.Status()); err == nil {
		_, _ = fmt.Fprintf(w, "data: %s\n\n", data)
	}
	if rc := http.NewResponseController(w); rc != nil {
		_ = rc.Flush()
	}
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	flush := func() {
		if rc := http.NewResponseController(w); rc != nil {
			_ = rc.Flush()
		}
	}
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			data, err := json.Marshal(h.service.Status())
			if err != nil {
				continue
			}
			_, _ = fmt.Fprintf(w, "data: %s\n\n", data)
			flush()
		}
	}
}

func (h *Handler) qr(w http.ResponseWriter, r *http.Request) {
	png, ok := h.service.QRCodePNG()
	if !ok {
		http.Error(w, "qr not available", http.StatusNotFound)
		return
	}
	data, err := base64.StdEncoding.DecodeString(png)
	if err != nil {
		http.Error(w, "invalid qr", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	_, _ = w.Write(data)
}

func (h *Handler) sendOTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Phone    string `json:"phone"`
		DeviceID string `json:"device_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if !h.service.AllowRateLimit(req.Phone, r.RemoteAddr) {
		http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
		return
	}
	code, err := h.service.CreateOTP(req.Phone)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.service.SendOTP(r.Context(), req.Phone, code, req.DeviceID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "sent"})
}

func (h *Handler) verifyOTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Phone string `json:"phone"`
		Code  string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if !h.service.VerifyOTP(req.Phone, req.Code) {
		http.Error(w, "invalid or expired code", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "verified"})
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	h.service.Logout()
	writeJSON(w, http.StatusOK, h.service.Status())
}

// platformAdminEmails membaca allowlist operator platform; bila kosong,
// tetap mengakui root@gatralaya.com untuk kompatibilitas instalasi lama.
func platformAdminEmails() []string {
	raw := os.Getenv("PLATFORM_ADMIN_EMAILS")
	if strings.TrimSpace(raw) == "" {
		raw = "root@gatralaya.com"
	}
	return strings.Split(raw, ",")
}

func (h *Handler) isRoot(r *http.Request, userID string) bool {
	if strings.EqualFold(userID, "root") {
		return true
	}
	if h.controlDB == nil {
		return false
	}
	store := collectionstore.New(h.controlDB)
	record, err := store.Get(r.Context(), collectionstore.UsersCollection, userID)
	if err != nil {
		return false
	}
	email, _ := record.Metadata["email"].(string)
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return false
	}
	for _, admin := range platformAdminEmails() {
		if strings.EqualFold(strings.TrimSpace(admin), email) {
			return true
		}
	}
	return false
}

func (h *Handler) listDevices(w http.ResponseWriter, r *http.Request) {
	userID, _ := framework.CurrentUser(r)
	writeJSON(w, http.StatusOK, map[string]any{"devices": h.service.ListDevices(userID)})
}

func (h *Handler) createDevice(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Label string `json:"label"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	userID, _ := framework.CurrentUser(r)
	id, err := h.service.CreateDevice(req.Label, userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	st, _ := h.service.DeviceStatus(id, userID)
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "device": st})
}

func (h *Handler) deviceStatus(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	userID, _ := framework.CurrentUser(r)
	st, ok := h.service.DeviceStatus(id, userID)
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *Handler) deviceQR(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	userID, _ := framework.CurrentUser(r)
	png, ok := h.service.DeviceQRCodePNG(id, userID)
	if !ok {
		http.Error(w, "qr not available", http.StatusNotFound)
		return
	}
	data, err := base64.StdEncoding.DecodeString(png)
	if err != nil {
		http.Error(w, "invalid qr", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	_, _ = w.Write(data)
}

func (h *Handler) deleteDevice(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	userID, _ := framework.CurrentUser(r)
	if err := h.service.DeleteDevice(r.Context(), id, userID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
