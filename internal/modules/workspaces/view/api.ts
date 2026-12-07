import type {
  InvitationDetails,
  Workspace,
  WorkspaceInvitation,
  WorkspaceMember,
} from "./types";

async function request(path: string, opts: RequestInit = {}) {
  const res = await fetch(path, {
    ...opts,
    headers: { "Content-Type": "application/json", ...opts.headers },
    credentials: "include",
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || "permintaan gagal");
  return data;
}

const WORKSPACES = "/api/workspaces";

type WorkspaceListResponse = { workspaces: Workspace[] };
type WorkspaceResponse = { workspace: Workspace };
type WorkspaceMemberListResponse = { members: WorkspaceMember[] };
type WorkspaceInvitationListResponse = { invitations: WorkspaceInvitation[] };
type WorkspaceInvitationResponse = { invitation: WorkspaceInvitation };
type InvitationDetailsResponse = { invitation: InvitationDetails };

export async function listWorkspaces(): Promise<WorkspaceListResponse> {
  return request(WORKSPACES, { method: "GET" }) as Promise<WorkspaceListResponse>;
}

export async function createWorkspace(name: string): Promise<WorkspaceResponse> {
  return request(WORKSPACES, {
    method: "POST",
    body: JSON.stringify({ name }),
  }) as Promise<WorkspaceResponse>;
}

export async function updateWorkspace(
  id: string,
  name: string,
): Promise<WorkspaceResponse> {
  return request(`${WORKSPACES}/${encodeURIComponent(id)}`, {
    method: "PATCH",
    body: JSON.stringify({ name }),
  }) as Promise<WorkspaceResponse>;
}

export async function deleteWorkspace(id: string) {
  return request(`${WORKSPACES}/${encodeURIComponent(id)}`, { method: "DELETE" });
}

export async function listWorkspaceMembers(
  workspaceID: string,
): Promise<WorkspaceMemberListResponse> {
  return request(`${WORKSPACES}/${encodeURIComponent(workspaceID)}/members`, {
    method: "GET",
  }) as Promise<WorkspaceMemberListResponse>;
}

export async function removeWorkspaceMember(workspaceID: string, userID: string) {
  return request(
    `${WORKSPACES}/${encodeURIComponent(workspaceID)}/members/${encodeURIComponent(userID)}/remove`,
    { method: "POST" },
  );
}

export async function leaveWorkspace(workspaceID: string) {
  return request(`${WORKSPACES}/${encodeURIComponent(workspaceID)}/members/me`, {
    method: "DELETE",
  });
}

export async function transferWorkspaceOwnership(workspaceID: string, userID: string) {
  return request(`${WORKSPACES}/${encodeURIComponent(workspaceID)}/transfer-ownership`, {
    method: "POST",
    body: JSON.stringify({ user_id: userID }),
  });
}

export async function listWorkspaceInvitations(
  workspaceID: string,
): Promise<WorkspaceInvitationListResponse> {
  return request(`${WORKSPACES}/${encodeURIComponent(workspaceID)}/invitations`, {
    method: "GET",
  }) as Promise<WorkspaceInvitationListResponse>;
}

export async function inviteWorkspaceMember(
  workspaceID: string,
  email: string,
): Promise<WorkspaceInvitationResponse> {
  return request(`${WORKSPACES}/${encodeURIComponent(workspaceID)}/invitations`, {
    method: "POST",
    body: JSON.stringify({ email }),
  }) as Promise<WorkspaceInvitationResponse>;
}

export async function resendWorkspaceInvitation(
  workspaceID: string,
  invitationID: string,
): Promise<WorkspaceInvitationResponse> {
  return request(
    `${WORKSPACES}/${encodeURIComponent(workspaceID)}/invitations/${encodeURIComponent(invitationID)}/resend`,
    { method: "POST" },
  ) as Promise<WorkspaceInvitationResponse>;
}

export async function revokeWorkspaceInvitation(
  workspaceID: string,
  invitationID: string,
) {
  return request(
    `${WORKSPACES}/${encodeURIComponent(workspaceID)}/invitations/${encodeURIComponent(invitationID)}`,
    { method: "DELETE" },
  );
}

export async function previewInvitation(
  invitationID: string,
  token: string,
): Promise<InvitationDetailsResponse> {
  return request(
    `/api/workspace-invitations/${encodeURIComponent(invitationID)}?token=${encodeURIComponent(token)}`,
    { method: "GET" },
  ) as Promise<InvitationDetailsResponse>;
}

export async function acceptWorkspaceInvitation(
  invitationID: string,
  token: string,
): Promise<WorkspaceResponse> {
  return request(`/api/workspace-invitations/${encodeURIComponent(invitationID)}/accept`, {
    method: "POST",
    body: JSON.stringify({ token }),
  }) as Promise<WorkspaceResponse>;
}
