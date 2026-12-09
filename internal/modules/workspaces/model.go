// Package workspaces menyediakan workspace bersama, anggota, dan undangan.
package workspaces

const (
	// WorkspaceTypePersonal menandai workspace pribadi yang tidak dapat dibagikan.
	WorkspaceTypePersonal = "personal"
	// WorkspaceTypeShared menandai workspace bersama yang dapat memiliki anggota.
	WorkspaceTypeShared = "shared"
)

const (
	// RoleOwner memberi akses penuh atas workspace.
	RoleOwner = "owner"
	// RoleMember memberi akses kerja pada task tanpa akses administratif.
	RoleMember = "member"
)

const (
	// InvitationPending menandai undangan yang belum diterima.
	InvitationPending = "pending"
	// InvitationAccepted menandai undangan yang sudah diterima.
	InvitationAccepted = "accepted"
	// InvitationRevoked menandai undangan yang dibatalkan owner.
	InvitationRevoked = "revoked"
	// InvitationExpired menandai undangan yang melewati masa berlaku.
	InvitationExpired = "expired"
)

// UserRef adalah identitas minimum pengguna pada response.
type UserRef struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

// Workspace adalah batas data kolaboratif beserta anggotanya.
type Workspace struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Role        string `json:"role,omitempty"`
	CreatedByID string `json:"-"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// WorkspaceMember adalah anggota aktif sebuah workspace.
type WorkspaceMember struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	JoinedAt string `json:"joined_at"`
}

// WorkspaceInvitation merekam undangan anggota workspace.
type WorkspaceInvitation struct {
	ID          string   `json:"id"`
	WorkspaceID string   `json:"workspace_id"`
	Email       string   `json:"email"`
	InvitedByID string   `json:"-"`
	TokenHash   string   `json:"-"`
	InvitedBy   *UserRef `json:"invited_by,omitempty"`
	Status      string   `json:"status"`
	ExpiresAt   string   `json:"expires_at"`
	CreatedAt   string   `json:"created_at"`
	// Token hanya dikembalikan sekali saat undangan dibuat/dikirim ulang.
	Token string `json:"token,omitempty"`
}

// InvitationDetails adalah pratinjau undangan sebelum diterima.
type InvitationDetails struct {
	ID            string   `json:"id"`
	WorkspaceID   string   `json:"workspace_id"`
	WorkspaceName string   `json:"workspace_name"`
	Email         string   `json:"email"`
	Status        string   `json:"status"`
	ExpiresAt     string   `json:"expires_at"`
	InvitedBy     *UserRef `json:"invited_by"`
}

// CreateWorkspaceRequest adalah body pembuatan workspace bersama.
type CreateWorkspaceRequest struct {
	Name string `json:"name"`
}

// UpdateWorkspaceRequest adalah body perubahan nama workspace.
type UpdateWorkspaceRequest struct {
	Name *string `json:"name"`
}

// InviteMemberRequest adalah body pengiriman undangan.
type InviteMemberRequest struct {
	Email string `json:"email"`
}

// AcceptInvitationRequest adalah body penerimaan undangan.
type AcceptInvitationRequest struct {
	Token string `json:"token"`
}

// TransferOwnershipRequest adalah body transfer kepemilikan workspace.
type TransferOwnershipRequest struct {
	UserID string `json:"user_id"`
}
