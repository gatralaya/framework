import { describe, expect, it, vi } from "vitest";
import {
  acceptWorkspaceInvitation,
  createWorkspace,
  deleteWorkspace,
  inviteWorkspaceMember,
  leaveWorkspace,
  listWorkspaceInvitations,
  listWorkspaceMembers,
  listWorkspaces,
  previewInvitation,
  removeWorkspaceMember,
  resendWorkspaceInvitation,
  revokeWorkspaceInvitation,
  transferWorkspaceOwnership,
  updateWorkspace,
} from "./api";

const USERNAME = "owner@example.com";

describe("workspaces api", () => {
  it("memakai endpoint workspace, anggota, dan undangan", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve({
          workspaces: [],
          members: [],
          invitations: [],
          workspace: { id: "ws-1", name: "Tim", type: "shared", role: "owner" },
          invitation: {
            id: "inv-1",
            workspace_id: "ws-1",
            email: "member@example.com",
            status: "pending",
            expires_at: "2026-12-14T00:00:00Z",
            created_at: "2026-12-07T00:00:00Z",
            token: "token-1",
          },
        }),
    });
    vi.stubGlobal("fetch", fetchMock);

    await listWorkspaces(USERNAME);
    await createWorkspace(USERNAME, "Tim");
    await updateWorkspace(USERNAME, "ws/1", "Tim Baru");
    await deleteWorkspace(USERNAME, "ws/1");
    await listWorkspaceMembers(USERNAME, "ws-1");
    await inviteWorkspaceMember(USERNAME, "ws-1", "member@example.com");
    await listWorkspaceInvitations(USERNAME, "ws-1");
    await resendWorkspaceInvitation(USERNAME, "ws-1", "inv-1");
    await revokeWorkspaceInvitation(USERNAME, "ws-1", "inv-1");
    await leaveWorkspace(USERNAME, "ws-1");
    await removeWorkspaceMember(USERNAME, "ws-1", "user/2");
    await transferWorkspaceOwnership(USERNAME, "ws-1", "user/2");
    await previewInvitation(USERNAME, "inv-1", "token 1");
    await acceptWorkspaceInvitation(USERNAME, "inv-1", "token-1");

    expect(fetchMock.mock.calls.map(([path]) => path)).toEqual([
      `/${USERNAME}/api/workspaces`,
      `/${USERNAME}/api/workspaces`,
      `/${USERNAME}/api/workspaces/ws%2F1`,
      `/${USERNAME}/api/workspaces/ws%2F1`,
      `/${USERNAME}/api/workspaces/ws-1/members`,
      `/${USERNAME}/api/workspaces/ws-1/invitations`,
      `/${USERNAME}/api/workspaces/ws-1/invitations`,
      `/${USERNAME}/api/workspaces/ws-1/invitations/inv-1/resend`,
      `/${USERNAME}/api/workspaces/ws-1/invitations/inv-1`,
      `/${USERNAME}/api/workspaces/ws-1/members/me`,
      `/${USERNAME}/api/workspaces/ws-1/members/user%2F2/remove`,
      `/${USERNAME}/api/workspaces/ws-1/transfer-ownership`,
      `/${USERNAME}/api/workspace-invitations/inv-1?token=token%201`,
      `/${USERNAME}/api/workspace-invitations/inv-1/accept`,
    ]);
    expect(
      JSON.parse((fetchMock.mock.calls[1]?.[1] as RequestInit).body as string),
    ).toEqual({ name: "Tim" });
    expect(
      JSON.parse((fetchMock.mock.calls[5]?.[1] as RequestInit).body as string),
    ).toEqual({ email: "member@example.com" });
    expect(
      JSON.parse((fetchMock.mock.calls[11]?.[1] as RequestInit).body as string),
    ).toEqual({ user_id: "user/2" });
    expect(
      JSON.parse((fetchMock.mock.calls[13]?.[1] as RequestInit).body as string),
    ).toEqual({ token: "token-1" });
    vi.unstubAllGlobals();
  });

  it("melempar error saat respons tidak ok", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        ok: false,
        json: () => Promise.resolve({ error: "wajib login" }),
      }),
    );
    await expect(listWorkspaces(USERNAME)).rejects.toThrow("wajib login");
    vi.unstubAllGlobals();
  });
});
