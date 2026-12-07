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

    await listWorkspaces();
    await createWorkspace("Tim");
    await updateWorkspace("ws/1", "Tim Baru");
    await deleteWorkspace("ws/1");
    await listWorkspaceMembers("ws-1");
    await inviteWorkspaceMember("ws-1", "member@example.com");
    await listWorkspaceInvitations("ws-1");
    await resendWorkspaceInvitation("ws-1", "inv-1");
    await revokeWorkspaceInvitation("ws-1", "inv-1");
    await leaveWorkspace("ws-1");
    await removeWorkspaceMember("ws-1", "user/2");
    await transferWorkspaceOwnership("ws-1", "user/2");
    await previewInvitation("inv-1", "token 1");
    await acceptWorkspaceInvitation("inv-1", "token-1");

    expect(fetchMock.mock.calls.map(([path]) => path)).toEqual([
      "/api/workspaces",
      "/api/workspaces",
      "/api/workspaces/ws%2F1",
      "/api/workspaces/ws%2F1",
      "/api/workspaces/ws-1/members",
      "/api/workspaces/ws-1/invitations",
      "/api/workspaces/ws-1/invitations",
      "/api/workspaces/ws-1/invitations/inv-1/resend",
      "/api/workspaces/ws-1/invitations/inv-1",
      "/api/workspaces/ws-1/members/me",
      "/api/workspaces/ws-1/members/user%2F2/remove",
      "/api/workspaces/ws-1/transfer-ownership",
      "/api/workspace-invitations/inv-1?token=token%201",
      "/api/workspace-invitations/inv-1/accept",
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
    await expect(listWorkspaces()).rejects.toThrow("wajib login");
    vi.unstubAllGlobals();
  });
});
