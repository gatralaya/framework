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
	"strings"

	"github.com/gatralaya/framework/internal/framework/core"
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

func (h *Handler) resolveUserID(r *http.Request) (string, bool) {
	userID, ok := framework.CurrentUser(r)
	if !ok {
		return "", false
	}
	username := strings.TrimPrefix(r.PathValue("username"), "@")
	if username == "" {
		return userID, true
	}
	if h.controlDB == nil {
		return "", false
	}
	user, err := NewRepository(h.controlDB).UserByEmail(username)
	if err != nil || user == nil || user.ID != userID {
		return "", false
	}
	return userID, true
}

func (h *Handler) serviceForUser(userID string) (*Service, error) {
	if h.tenants == nil {
		return h.service, nil
	}
	repo, err := h.repositoryForUser(userID)
	if err != nil {
		return nil, err
	}
	return NewService(repo), nil
}

func (h *Handler) repositoryForUser(userID string) (*Repository, error) {
	if h.tenants == nil {
		return h.service.repo, nil
	}
	db, err := h.tenants.Open(userID)
	if err != nil {
		return nil, err
	}
	repo := NewRepository(db.DB).WithStore(db.Store)
	if h.controlDB != nil {
		repo.WithUserDB(h.controlDB)
	}
	if err := repo.EnsureCollections(); err != nil {
		db.Release()
		return nil, err
	}
	repo.release = db.Release
	return repo, nil
}

func (h *Handler) putWorkspaceRef(userID, ownerID, workspaceID string) error {
	repo, err := h.repositoryForUser(userID)
	if err != nil {
		return err
	}
	defer repo.Release()
	return repo.PutWorkspaceRef(userID, ownerID, workspaceID, Now())
}

func (h *Handler) removeWorkspaceRef(userID, workspaceID string) error {
	repo, err := h.repositoryForUser(userID)
	if err != nil {
		return err
	}
	defer repo.Release()
	return repo.RemoveWorkspaceRef(workspaceID)
}

func (h *Handler) serviceForWorkspace(userID, workspaceID string) (*Service, error) {
	if h.tenants == nil {
		return h.service, nil
	}
	ownerID, err := OwnerIDFromWorkspaceID(workspaceID)
	if err != nil {
		return nil, ErrWorkspaceNotFound
	}
	if h.controlDB == nil {
		return nil, errors.New("control database is unavailable")
	}
	owner, err := NewRepository(h.controlDB).UserByID(ownerID)
	if err != nil {
		return nil, err
	}
	if owner == nil {
		return nil, ErrWorkspaceNotFound
	}
	repo, err := h.repositoryForUser(ownerID)
	if err != nil {
		return nil, err
	}
	return NewService(repo), nil
}

// chargeWorkspace menjalankan charging boundary untuk request yang menargetkan
// satu workspace. Respons gagal sudah ditulis; handler bisnis tidak boleh jalan.
func (h *Handler) chargeWorkspace(w http.ResponseWriter, r *http.Request, userID, workspaceID string) bool {
	if err := framework.ChargeWorkspaceRequest(r.Context(), userID, workspaceID); err != nil {
		h.writeWorkspaceError(w, r, err)
		return false
	}
	return true
}

func (h *Handler) serviceForInvitation(invitationID string) (*Service, error) {
	if h.tenants == nil {
		return h.service, nil
	}
	ownerID, err := OwnerIDFromInvitationID(invitationID)
	if err != nil {
		return nil, ErrInvitationNotFound
	}
	if h.controlDB == nil {
		return nil, errors.New("control database is unavailable")
	}
	owner, err := NewRepository(h.controlDB).UserByID(ownerID)
	if err != nil {
		return nil, err
	}
	if owner == nil {
		return nil, ErrInvitationNotFound
	}
	repo, err := h.repositoryForUser(ownerID)
	if err != nil {
		return nil, err
	}
	return NewService(repo), nil
}

// workspacesPage menampilkan bootstrap App untuk halaman workspace.
func (h *Handler) workspacesPage(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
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
	if err := h.page.ExecuteTemplate(w, "index.gohtml", page); err != nil {
		log.Printf("render workspaces page: %v", err)
	}
}

func (h *Handler) listWorkspaces(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	service, err := h.serviceForUser(userID)
	if err != nil {
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.workspace_failed"))
		return
	}
	defer service.Release()
	items, err := service.ListWorkspaces(userID)
	if err != nil {
		log.Printf("list workspaces: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.workspace_failed"))
		return
	}
	if h.tenants != nil {
		repo, err := h.repositoryForUser(userID)
		if err != nil {
			h.writeWorkspaceError(w, r, err)
			return
		}
		defer repo.Release()
		refs, err := repo.ListWorkspaceRefs(userID)
		if err != nil {
			h.writeWorkspaceError(w, r, err)
			return
		}
		seen := make(map[string]bool, len(items)+len(refs))
		for _, item := range items {
			seen[item.ID] = true
		}
		for _, ref := range refs {
			ownerService, err := h.serviceForWorkspace(userID, ref.WorkspaceID)
			if err != nil {
				if errors.Is(err, ErrWorkspaceNotFound) {
					continue
				}
				h.writeWorkspaceError(w, r, err)
				return
			}
			defer ownerService.Release()
			workspace, err := ownerService.GetWorkspace(userID, ref.WorkspaceID)
			if errors.Is(err, ErrWorkspaceNotFound) {
				continue
			}
			if err != nil {
				h.writeWorkspaceError(w, r, err)
				return
			}
			if !seen[workspace.ID] {
				items = append(items, *workspace)
				seen[workspace.ID] = true
			}
		}
	}
	if items == nil {
		items = []Workspace{}
	}
	framework.JSON(w, http.StatusOK, map[string]any{"workspaces": items})
}

func (h *Handler) createWorkspace(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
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
	defer service.Release()
	workspace, err := service.CreateWorkspace(userID, req.Name)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusCreated, map[string]any{"workspace": workspace})
}

func (h *Handler) getWorkspace(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID := r.PathValue("id")
	if !h.chargeWorkspace(w, r, userID, workspaceID) {
		return
	}
	service, err := h.serviceForWorkspace(userID, workspaceID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	defer service.Release()
	workspace, err := service.GetWorkspace(userID, workspaceID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"workspace": workspace})
}

func (h *Handler) updateWorkspace(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID := r.PathValue("id")
	if !h.chargeWorkspace(w, r, userID, workspaceID) {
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
	service, err := h.serviceForWorkspace(userID, workspaceID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	defer service.Release()
	workspace, err := service.UpdateWorkspace(userID, workspaceID, name)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"workspace": workspace})
}

func (h *Handler) deleteWorkspace(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID := r.PathValue("id")
	if !h.chargeWorkspace(w, r, userID, workspaceID) {
		return
	}
	service, err := h.serviceForWorkspace(userID, workspaceID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	defer service.Release()
	members, err := service.ListWorkspaceMembers(userID, workspaceID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	if err := service.DeleteWorkspace(userID, workspaceID); err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	if framework.WorkspaceDeletedHook != nil {
		if err := framework.WorkspaceDeletedHook(r.Context(), workspaceID); err != nil {
			log.Printf("workspaces: bersihkan usage workspace %s: %v", workspaceID, err)
		}
	}
	if h.tenants != nil {
		for _, member := range members {
			if member.ID == userID {
				continue
			}
			if err := h.removeWorkspaceRef(member.ID, workspaceID); err != nil {
				log.Printf("remove workspace reference after delete: %v", err)
				framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.workspace_failed"))
				return
			}
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listMembers(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID := r.PathValue("id")
	if !h.chargeWorkspace(w, r, userID, workspaceID) {
		return
	}
	service, err := h.serviceForWorkspace(userID, workspaceID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	defer service.Release()
	members, err := service.ListWorkspaceMembers(userID, workspaceID)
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
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID := r.PathValue("id")
	if !h.chargeWorkspace(w, r, userID, workspaceID) {
		return
	}
	var req InviteMemberRequest
	if err := decodeBody(r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	service, err := h.serviceForWorkspace(userID, workspaceID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	defer service.Release()
	invitation, err := service.InviteWorkspaceMember(userID, workspaceID, req.Email)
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
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID := r.PathValue("id")
	if !h.chargeWorkspace(w, r, userID, workspaceID) {
		return
	}
	service, err := h.serviceForWorkspace(userID, workspaceID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	defer service.Release()
	invitations, err := service.ListWorkspaceInvitations(userID, workspaceID)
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
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID := r.PathValue("id")
	if !h.chargeWorkspace(w, r, userID, workspaceID) {
		return
	}
	service, err := h.serviceForWorkspace(userID, workspaceID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	defer service.Release()
	if err := service.RevokeWorkspaceInvitation(userID, workspaceID, r.PathValue("invitation_id")); err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) resendInvitation(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID := r.PathValue("id")
	if !h.chargeWorkspace(w, r, userID, workspaceID) {
		return
	}
	service, err := h.serviceForWorkspace(userID, workspaceID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	defer service.Release()
	invitation, err := service.ResendWorkspaceInvitation(userID, workspaceID, r.PathValue("invitation_id"))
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
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	service, err := h.serviceForInvitation(r.PathValue("id"))
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	defer service.Release()
	details, err := service.GetInvitationDetails(userID, r.PathValue("id"), r.URL.Query().Get("token"))
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusOK, map[string]any{"invitation": details})
}

func (h *Handler) acceptInvitation(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	var req AcceptInvitationRequest
	if err := decodeBody(r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	invitationID := r.PathValue("id")
	service, err := h.serviceForInvitation(invitationID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	defer service.Release()
	details, err := service.GetInvitationDetails(userID, invitationID, req.Token)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	workspace, err := service.AcceptWorkspaceInvitation(userID, invitationID, req.Token)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	if h.tenants != nil {
		ownerID, err := OwnerIDFromWorkspaceID(details.WorkspaceID)
		if err != nil {
			h.writeWorkspaceError(w, r, err)
			return
		}
		if err := h.putWorkspaceRef(userID, ownerID, details.WorkspaceID); err != nil {
			log.Printf("store workspace reference after invitation acceptance: %v", err)
			framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.workspace_failed"))
			return
		}
	}
	framework.JSON(w, http.StatusOK, map[string]any{"workspace": workspace})
}

func (h *Handler) removeMember(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID := r.PathValue("id")
	if !h.chargeWorkspace(w, r, userID, workspaceID) {
		return
	}
	service, err := h.serviceForWorkspace(userID, workspaceID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	defer service.Release()
	targetUserID := r.PathValue("user_id")
	if err := service.RemoveWorkspaceMember(userID, workspaceID, targetUserID); err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	if h.tenants != nil {
		if err := h.removeWorkspaceRef(targetUserID, workspaceID); err != nil {
			h.writeWorkspaceError(w, r, err)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) leaveWorkspace(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID := r.PathValue("id")
	if !h.chargeWorkspace(w, r, userID, workspaceID) {
		return
	}
	service, err := h.serviceForWorkspace(userID, workspaceID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	defer service.Release()
	if err := service.LeaveWorkspace(userID, workspaceID); err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	if h.tenants != nil {
		if err := h.removeWorkspaceRef(userID, workspaceID); err != nil {
			h.writeWorkspaceError(w, r, err)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) transferOwnership(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.resolveUserID(r)
	if !ok {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return
	}
	workspaceID := r.PathValue("id")
	if !h.chargeWorkspace(w, r, userID, workspaceID) {
		return
	}
	var req TransferOwnershipRequest
	if err := decodeBody(r, &req); err != nil {
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(framework.Resolve(r), "err.invalid_body"))
		return
	}
	service, err := h.serviceForWorkspace(userID, workspaceID)
	if err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	defer service.Release()
	if err := service.TransferWorkspaceOwnership(userID, workspaceID, req.UserID); err != nil {
		h.writeWorkspaceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) writeWorkspaceError(w http.ResponseWriter, r *http.Request, err error) {
	lang := framework.Resolve(r)
	if framework.IsChargeError(err) {
		framework.WriteChargeError(w, r, err)
		return
	}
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
