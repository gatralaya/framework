export type UserRef = {
  id: string;
  email: string;
};

export type WorkspaceType = "personal" | "shared";
export type WorkspaceRole = "owner" | "member";

export type Workspace = {
  id: string;
  name: string;
  type: WorkspaceType;
  role: WorkspaceRole;
  created_at: string;
  updated_at: string;
};

export type WorkspaceMember = {
  id: string;
  email: string;
  role: WorkspaceRole;
  joined_at: string;
};

export type InvitationStatus = "pending" | "accepted" | "revoked" | "expired";

export type WorkspaceInvitation = {
  id: string;
  workspace_id: string;
  email: string;
  invited_by?: UserRef | null;
  status: InvitationStatus;
  expires_at: string;
  created_at: string;
  token?: string;
};

export type InvitationDetails = {
  id: string;
  workspace_id: string;
  workspace_name: string;
  email: string;
  status: InvitationStatus;
  expires_at: string;
  invited_by?: UserRef | null;
};
