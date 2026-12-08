// Package workspaces — handler HTTP untuk workspace, anggota, dan undangan.
package workspaces

import (
	"database/sql"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"log"
	"net/http"
	"net/url"

	"github.com/gatralaya/framework/internal/framework"
)

// Handler menangani permintaan workspace.
type Handler struct {
	service   *Service
	page      *template.Template
	baseURL   string
	tenants   *framework.TenantDatabaseResolver
	controlDB *sql.DB
}

// NewHandler membuat handler workspace.
func NewHandler(service *Service, baseURL string, tenants ...*framework.TenantDatabaseResolver) *Handler {
	var resolver *framework.TenantDatabaseResolver
	if len(tenants) > 0 {
		resolver = tenants[0]
	}
	return &Handler{service: service, page: parsePage(), baseURL: baseURL, tenants: resolver}
}

// WithControlDB mengatur database control sebagai sumber data pengguna (email).
func (h *Handler) WithControlDB(db *sql.DB) *Handler {
	h.controlDB = db
	return h
}

func (h *Handler) serviceForUser(userID string) (*Service, error) {
	if h.tenants == nil {
		return h.service, nil
	}
	db, err := h.tenants.Open(userID)
	if err != nil {
		return nil, err
	}
	repo := NewRepository(db.DB)
	if h.controlDB != nil {
		repo.WithUserDB(h.controlDB)
	}
	if err := repo.RunMigrations(); err != nil {
		return nil, err
	}
	return NewService(repo), nil
}

// workspacesPage menampilkan wrapper halaman workspace; UI diisi React lewat workspaces.js.
func (h *Handler) workspacesPage(w http.ResponseWriter, r *http.Request) {
	if _, ok := framework.CurrentUser(r); !ok {
		framework.ExpireSessionCookie(w)
		loginURL := "/login"
		if next := r.URL.RequestURI(); next != "" && next != "/workspaces" {
			loginURL += "?next=" + url.QueryEscape(next)
		}
		http.Redirect(w, r, loginURL, http.StatusSeeOther)
		return
	}
	lang := framework.Resolve(r)
	data, _ := json.Marshal(map[string]any{
		"path":  r.URL.RequestURI(),
		"lang":  lang,
		"menu":  framework.Menu(),
		"brand": framework.Brand(),
	})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	page := struct {
		InitialData template.JS
		framework.PageData
	}{
		InitialData: template.JS(data),
		PageData:    framework.PageData{Lang: lang},
	}
	if err := h.page.ExecuteTemplate(w, "index.gohtml", page); err != nil {
		log.Printf("render workspaces page: %v", err)
	}
}

func (h *Handler) listWorkspaces(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.workspace_failed"))
		return
	}
	items, err := service.ListWorkspaces(userID)
	if err != nil {
		log.Printf("list workspaces: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.workspace_failed"))
		return
	}
	if items == nil {
		items = []Workspace{}
	}
	framework.JSON(w, http.StatusOK, map[string]any{"workspaces": items})
}

func (h *Handler) createWorkspace(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	var req CreateWorkspaceRequest
	if err := decodeBody(r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	workspace, err := service.CreateWorkspace(userID, req.Name)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusCreated, map[string]any{"workspace": workspace})
}

func (h *Handler) getWorkspace(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	workspace, err := service.GetWorkspace(userID, r.PathValue("id"))
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"workspace": workspace})
}

func (h *Handler) updateWorkspace(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	var req UpdateWorkspaceRequest
	if err := decodeBody(r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	name := ""
	if req.Name != nil {
		name = *req.Name
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	workspace, err := service.UpdateWorkspace(userID, r.PathValue("id"), name)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"workspace": workspace})
}

func (h *Handler) deleteWorkspace(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	if err := service.DeleteWorkspace(userID, r.PathValue("id")); err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listMembers(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	members, err := service.ListWorkspaceMembers(userID, r.PathValue("id"))
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	if members == nil {
		members = []WorkspaceMember{}
	}
	framework.JSON(w, http.StatusOK, map[string]any{"members": members})
}

func (h *Handler) inviteMember(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	var req InviteMemberRequest
	if err := decodeBody(r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	invitation, err := service.InviteWorkspaceMember(userID, r.PathValue("id"), req.Email)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	if err := h.sendInvitation(r.Context(), framework.Resolve(r), invitation); err != nil {
		log.Printf("workspaces: kirim email undangan: %v", err)
		framework.ErrorJSON(w, http.StatusBadGateway, framework.T(framework.Resolve(r), "err.invitation_email_failed"))
		return
	}
	framework.JSON(w, http.StatusCreated, map[string]any{"invitation": invitation})
}

func (h *Handler) listInvitations(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	invitations, err := service.ListWorkspaceInvitations(userID, r.PathValue("id"))
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	if invitations == nil {
		invitations = []WorkspaceInvitation{}
	}
	framework.JSON(w, http.StatusOK, map[string]any{"invitations": invitations})
}

func (h *Handler) revokeInvitation(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	if err := service.RevokeWorkspaceInvitation(userID, r.PathValue("id"), r.PathValue("invitation_id")); err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) resendInvitation(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	invitation, err := service.ResendWorkspaceInvitation(userID, r.PathValue("id"), r.PathValue("invitation_id"))
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	if err := h.sendInvitation(r.Context(), framework.Resolve(r), invitation); err != nil {
		log.Printf("workspaces: kirim ulang email undangan: %v", err)
		framework.ErrorJSON(w, http.StatusBadGateway, framework.T(framework.Resolve(r), "err.invitation_email_failed"))
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"invitation": invitation})
}

func (h *Handler) previewInvitation(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	details, err := service.GetInvitationDetails(userID, r.PathValue("id"), r.URL.Query().Get("token"))
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"invitation": details})
}

func (h *Handler) acceptInvitation(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	var req AcceptInvitationRequest
	if err := decodeBody(r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	workspace, err := service.AcceptWorkspaceInvitation(userID, r.PathValue("id"), req.Token)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"workspace": workspace})
}

func (h *Handler) removeMember(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	if err := service.RemoveWorkspaceMember(userID, r.PathValue("id"), r.PathValue("user_id")); err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) leaveWorkspace(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	if err := service.LeaveWorkspace(userID, r.PathValue("id")); err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) transferOwnership(w http.ResponseWriter, r *http.Request) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	var req TransferOwnershipRequest
	if err := decodeBody(r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	if err := service.TransferWorkspaceOwnership(userID, r.PathValue("id"), req.UserID); err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) writeWorkspaceError(w http.ResponseWriter, r *http.Request, err error) {
	lang := framework.Resolve(r)
	switch {
	case errors.Is(err, ErrWorkspaceNotFound):
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(lang, "err.workspace_not_found"))
	case errors.Is(err, ErrEmptyWorkspaceName):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.workspace_empty_name"))
	case errors.Is(err, ErrWorkspaceNameTooLong):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.workspace_name_too_long"))
	case errors.Is(err, ErrPersonalWorkspaceLocked):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.workspace_personal_locked"))
	case errors.Is(err, ErrForbidden):
		framework.ErrorJSON(w, http.StatusForbidden, framework.T(lang, "err.forbidden"))
	case errors.Is(err, ErrMemberNotFound):
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(lang, "err.member_not_found"))
	case errors.Is(err, ErrCannotRemoveOwner):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.workspace_owner_locked"))
	case errors.Is(err, ErrInvalidTransferTarget):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.workspace_transfer_invalid"))
	case errors.Is(err, ErrInvalidInviteEmail):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.invite_email_invalid"))
	case errors.Is(err, ErrInvitationNotFound):
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(lang, "err.invitation_not_found"))
	case errors.Is(err, ErrInvitationExpired):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.invitation_expired"))
	case errors.Is(err, ErrInvitationNotPending):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.invitation_not_pending"))
	case errors.Is(err, ErrInvitationCooldown):
		framework.ErrorJSON(w, http.StatusTooManyRequests, framework.T(lang, "err.invitation_cooldown"))
	case errors.Is(err, ErrAlreadyMember):
		framework.ErrorJSON(w, http.StatusConflict, framework.T(lang, "err.workspace_already_member"))
	default:
		log.Printf("workspace operation: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.workspace_failed"))
	}
}

func decodeBody(r *http.Request, v any) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, v)
}
