package workspaces

import "github.com/gatralaya/framework/internal/framework"

// routes mendefinisikan rute halaman dan API workspace.
// Path /api/workspaces dipertahankan agar modul lain dan klien lama tetap kompatibel.
func routes(h *Handler) []framework.Route {
	return []framework.Route{
		// Halaman bertugas redirect ke /login bila tanpa sesi.
		{Method: "GET", Path: "/workspaces", Handler: h.workspacesPage, Access: framework.AccessPublic},

		{Method: "GET", Path: "/api/workspaces", Handler: h.listWorkspaces, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/workspaces", Handler: h.createWorkspace, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/workspaces/{id}", Handler: h.getWorkspace, Access: framework.AccessPrivate},
		{Method: "PATCH", Path: "/api/workspaces/{id}", Handler: h.updateWorkspace, Access: framework.AccessPrivate},
		{Method: "DELETE", Path: "/api/workspaces/{id}", Handler: h.deleteWorkspace, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/workspaces/{id}/members", Handler: h.listMembers, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/workspaces/{id}/members/{user_id}/remove", Handler: h.removeMember, Access: framework.AccessPrivate},
		{Method: "DELETE", Path: "/api/workspaces/{id}/members/me", Handler: h.leaveWorkspace, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/workspaces/{id}/invitations", Handler: h.inviteMember, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/workspaces/{id}/invitations", Handler: h.listInvitations, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/workspaces/{id}/invitations/{invitation_id}/resend", Handler: h.resendInvitation, Access: framework.AccessPrivate},
		{Method: "DELETE", Path: "/api/workspaces/{id}/invitations/{invitation_id}", Handler: h.revokeInvitation, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/workspaces/{id}/transfer-ownership", Handler: h.transferOwnership, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/workspace-invitations/{id}", Handler: h.previewInvitation, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/workspace-invitations/{id}/accept", Handler: h.acceptInvitation, Access: framework.AccessPrivate},
	}
}
