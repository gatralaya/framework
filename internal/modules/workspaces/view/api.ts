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

function workspacesURL(username: string) {
  return `/${username}/api/workspaces`;
}

function invitationsURL(username: string) {
  return `/${username}/api/workspace-invitations`;
}

type WorkspaceListResponse = { workspaces: Workspace[] };
type WorkspaceResponse = { workspace: Workspace };
type WorkspaceMemberListResponse = { members: WorkspaceMember[] };
type WorkspaceInvitationListResponse = { invitations: WorkspaceInvitation[] };
type WorkspaceInvitationResponse = { invitation: WorkspaceInvitation };
type InvitationDetailsResponse = { invitation: InvitationDetails };

export async function listWorkspaces(
  username: string,
): Promise<WorkspaceListResponse> {
  return request(workspacesURL(username), { method: "GET" }) as Promise<WorkspaceListResponse>;
}

export async function createWorkspace(
  username: string,
  name: string,
): Promise<WorkspaceResponse> {
  return request(workspacesURL(username), {
    method: "POST",
    body: JSON.stringify({ name }),
  }) as Promise<WorkspaceResponse>;
}

export async function updateWorkspace(
  username: string,
  id: string,
  name: string,
): Promise<WorkspaceResponse> {
  return request(`${workspacesURL(username)}/${encodeURIComponent(id)}`, {
    method: "PATCH",
    body: JSON.stringify({ name }),
  }) as Promise<WorkspaceResponse>;
}

export async function deleteWorkspace(username: string, id: string) {
  return request(`${workspacesURL(username)}/${encodeURIComponent(id)}`, { method: "DELETE" });
}

export async function listWorkspaceMembers(
  username: string,
  workspaceID: string,
): Promise<WorkspaceMemberListResponse> {
  return request(`${workspacesURL(username)}/${encodeURIComponent(workspaceID)}/members`, {
    method: "GET",
  }) as Promise<WorkspaceMemberListResponse>;
}

export async function removeWorkspaceMember(
  username: string,
  workspaceID: string,
  userID: string,
) {
  return request(
    `${workspacesURL(username)}/${encodeURIComponent(workspaceID)}/members/${encodeURIComponent(userID)}/remove`,
    { method: "POST" },
  );
}

export async function leaveWorkspace(username: string, workspaceID: string) {
  return request(`${workspacesURL(username)}/${encodeURIComponent(workspaceID)}/members/me`, {
    method: "DELETE",
  });
}

export async function transferWorkspaceOwnership(
  username: string,
  workspaceID: string,
  userID: string,
) {
  return request(`${workspacesURL(username)}/${encodeURIComponent(workspaceID)}/transfer-ownership`, {
    method: "POST",
    body: JSON.stringify({ user_id: userID }),
  });
}

export async function listWorkspaceInvitations(
  username: string,
  workspaceID: string,
): Promise<WorkspaceInvitationListResponse> {
  return request(`${workspacesURL(username)}/${encodeURIComponent(workspaceID)}/invitations`, {
    method: "GET",
  }) as Promise<WorkspaceInvitationListResponse>;
}

export async function inviteWorkspaceMember(
  username: string,
  workspaceID: string,
  email: string,
): Promise<WorkspaceInvitationResponse> {
  return request(`${workspacesURL(username)}/${encodeURIComponent(workspaceID)}/invitations`, {
    method: "POST",
    body: JSON.stringify({ email }),
  }) as Promise<WorkspaceInvitationResponse>;
}

export async function resendWorkspaceInvitation(
  username: string,
  workspaceID: string,
  invitationID: string,
): Promise<WorkspaceInvitationResponse> {
  return request(
    `${workspacesURL(username)}/${encodeURIComponent(workspaceID)}/invitations/${encodeURIComponent(invitationID)}/resend`,
    { method: "POST" },
  ) as Promise<WorkspaceInvitationResponse>;
}

export async function revokeWorkspaceInvitation(
  username: string,
  workspaceID: string,
  invitationID: string,
) {
  return request(
    `${workspacesURL(username)}/${encodeURIComponent(workspaceID)}/invitations/${encodeURIComponent(invitationID)}`,
    { method: "DELETE" },
  );
}

export async function previewInvitation(
  username: string,
  invitationID: string,
  token: string,
): Promise<InvitationDetailsResponse> {
  return request(
    `${invitationsURL(username)}/${encodeURIComponent(invitationID)}?token=${encodeURIComponent(token)}`,
    { method: "GET" },
  ) as Promise<InvitationDetailsResponse>;
}

export async function acceptWorkspaceInvitation(
  username: string,
  invitationID: string,
  token: string,
): Promise<WorkspaceResponse> {
  return request(`${invitationsURL(username)}/${encodeURIComponent(invitationID)}/accept`, {
    method: "POST",
    body: JSON.stringify({ token }),
  }) as Promise<WorkspaceResponse>;
}
