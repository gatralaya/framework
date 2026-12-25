// Package messages — handler HTTP untuk pesan.
package messages

import (
	"database/sql"
	"encoding/json"
	"errors"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/framework/core"
)

type Handler struct {
	service     *Service
	page        *template.Template
	baseURL     string
	tenants     *framework.TenantDatabaseResolver
	controlDB   *sql.DB
	lookupUser  func(email string) (string, bool)
	lookupEmail func(userID string) (string, bool)
}

func NewHandler(service *Service, tenants ...*framework.TenantDatabaseResolver) *Handler {
	var resolver *framework.TenantDatabaseResolver
	if len(tenants) > 0 {
		resolver = tenants[0]
	}
	return &Handler{service: service, page: parsePage(), tenants: resolver}
}

func (h *Handler) WithBaseURL(baseURL string) *Handler {
	h.baseURL = baseURL
	return h
}

func (h *Handler) WithControlDB(db *sql.DB) *Handler {
	h.controlDB = db
	return h
}

func (h *Handler) resolveUserID(r *http.Request) (string, bool) {
	sessionUserID, ok := framework.CurrentUser(r)
	if !ok {
		return "", false
	}
	username := r.PathValue("username")
	if username == "" {
		return sessionUserID, true
	}
	email := strings.TrimPrefix(username, "@")
	if h.lookupUser != nil {
		if id, found := h.lookupUser(email); found && id == sessionUserID {
			return sessionUserID, true
		}
	}
	return "", false
}

func (h *Handler) serviceForUser(userID string) (*Service, error) {
	if h.tenants == nil {
		return h.service, nil
	}
	handle, err := h.tenants.Open(userID)
	if err != nil {
		return nil, err
	}
	repo := NewRepository(handle.DB).WithStore(handle.Store)
	if h.controlDB != nil {
		repo.WithUserDB(h.controlDB)
	}
	if err := repo.EnsureCollections(); err != nil {
		handle.Release()
		return nil, err
	}
	service := NewService(repo).WithTenants(h.tenants).WithControlStore(collectionStore(h.controlDB))
	service.release = handle.Release
	return service, nil
}

func collectionStore(db *sql.DB) *collectionstore.Store {
	if db == nil {
		return nil
	}
	return collectionstore.New(db)
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (h *Handler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, map[string]string{"error": message})
}

func (h *Handler) listSent(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		h.writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer service.Release()
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, next, err := service.ListSent(r.Context(), r.URL.Query().Get("cursor"), limit)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, SentListResponse{Messages: items, NextCursor: next})
}

func (h *Handler) searchUsers(w http.ResponseWriter, r *http.Request) {
	_, ok := h.resolveUserID(r)
	if !ok {
		h.writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if h.controlDB == nil {
		h.writeJSON(w, http.StatusOK, map[string]any{"users": []any{}})
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		h.writeJSON(w, http.StatusOK, map[string]any{"users": []any{}})
		return
	}
	store := collectionstore.New(h.controlDB)
	result, err := store.Search(r.Context(), collectionstore.UsersCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{{
			Field: "email_norm",
			Op:    collectionstore.OpPrefix,
			Value: strings.ToLower(query),
		}},
		Limit: 10,
	})
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	type userResult struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	}
	users := make([]userResult, 0, len(result.Documents))
	for _, doc := range result.Documents {
		email, _ := doc.Metadata["email"].(string)
		users = append(users, userResult{ID: doc.ID, Email: email})
	}
	h.writeJSON(w, http.StatusOK, map[string]any{"users": users})
}

func (h *Handler) searchMessages(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		h.writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer service.Release()
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	sent, err := service.SearchSent(r.Context(), query)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	received, err := service.SearchReceived(r.Context(), query)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if sent == nil {
		sent = []MessageSent{}
	}
	if received == nil {
		received = []MessageReceived{}
	}
	h.writeJSON(w, http.StatusOK, map[string]any{"sent": sent, "received": received})
}

func (h *Handler) unreadCount(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		h.writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer service.Release()
	count, err := service.CountUnreadReceived(r.Context())
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]int{"count": count})
}

func (h *Handler) listReceived(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		h.writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer service.Release()
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, next, err := service.ListReceived(r.Context(), r.URL.Query().Get("cursor"), limit)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, ReceivedListResponse{Messages: items, NextCursor: next})
}

func (h *Handler) send(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		h.writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req SendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer service.Release()
	msg, err := service.SendMessage(r.Context(), userID, req.Recipient, req.Body)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrRecipientNotFound) {
			status = http.StatusNotFound
		}
		h.writeError(w, status, err.Error())
		return
	}
	h.writeJSON(w, http.StatusCreated, MessageSentResponse{Message: *msg})
}

func (h *Handler) markRead(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		h.writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	messageID := r.PathValue("id")
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer service.Release()
	if err := service.MarkRead(r.Context(), userID, messageID); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrMessageNotFound) {
			status = http.StatusNotFound
		}
		h.writeError(w, status, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) messagesPage(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ExpireSessionCookie(w)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	lang := framework.Resolve(r)
	menu := framework.MenuForUser(userID)
	data, _ := json.Marshal(map[string]any{
		"path":  r.URL.RequestURI(),
		"lang":  lang,
		"menu":  menu,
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
	if err := h.page.ExecuteTemplate(w, "index.gohtml", page); err != nil {
		log.Printf("render messages page: %v", err)
	}
}

func (h *Handler) retry(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		h.writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	messageID := r.PathValue("id")
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer service.Release()
	if err := service.RetrySent(r.Context(), userID, messageID); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrMessageNotFound) {
			status = http.StatusNotFound
		}
		h.writeError(w, status, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
