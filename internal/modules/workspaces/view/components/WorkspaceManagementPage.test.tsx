import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { t } from "../../../../modules/app/view/i18n";
import { WorkspaceManagementPage } from "./WorkspaceManagementPage";
import type { Workspace } from "../types";

const ownerWorkspace: Workspace = {
  id: "ws-1",
  name: "Tim Produk",
  type: "shared",
  role: "owner",
  created_at: "2026-12-01T00:00:00Z",
  updated_at: "2026-12-01T00:00:00Z",
};

const memberWorkspace: Workspace = { ...ownerWorkspace, role: "member" };

const members = [
  {
    id: "owner-1",
    email: "owner@example.com",
    role: "owner",
    joined_at: "2026-12-01T00:00:00Z",
  },
  {
    id: "member-1",
    email: "member@example.com",
    role: "member",
    joined_at: "2026-12-02T00:00:00Z",
  },
];

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function workspaceFetchMock() {
  return vi.fn((path: string, init?: RequestInit) => {
    if (path === "/owner@example.com/api/workspaces/ws-1/members") {
      return Promise.resolve({
        ok: true,
        json: async () => ({ members }),
      });
    }
    if (path === "/owner@example.com/api/workspaces/ws-1/invitations" && init?.method === "GET") {
      return Promise.resolve({
        ok: true,
        json: async () => ({
          invitations: [
            {
              id: "inv-1",
              workspace_id: "ws-1",
              email: "pending@example.com",
              status: "pending",
              expires_at: "2026-12-14T00:00:00Z",
              created_at: "2026-12-07T00:00:00Z",
            },
          ],
        }),
      });
    }
    if (
      path === "/owner@example.com/api/workspaces/ws-1/invitations" &&
      init?.method === "POST"
    ) {
      return Promise.resolve({
        ok: true,
        json: async () => ({
          invitation: {
            id: "inv-2",
            workspace_id: "ws-1",
            email: "baru@example.com",
            status: "pending",
            expires_at: "2026-12-14T00:00:00Z",
            created_at: "2026-12-07T00:00:00Z",
          },
        }),
      });
    }
    return Promise.resolve({ ok: true, json: async () => ({}) });
  });
}

async function openManagementPage(workspace: Workspace) {
  const onBack = vi.fn();
  const { container } = render(
    <WorkspaceManagementPage username="owner@example.com" workspace={workspace} onBack={onBack} />,
  );
  await screen.findByRole("heading", {
    name: t("tasks.workspace.manage_title", { workspace: workspace.name }),
  });
  return {
    page: container,
    onBack,
  };
}

describe("WorkspaceManagementPage", () => {
  it("renames a workspace with the shared edit form while keeping rename validation", async () => {
    const fetchMock = workspaceFetchMock();
    vi.stubGlobal("fetch", fetchMock);
    const { page } = await openManagementPage(ownerWorkspace);

    fireEvent.click(
      within(page).getByRole("tab", { name: t("tasks.workspace.tab_settings") }),
    );
    const form = within(page).getByRole("form", {
      name: t("tasks.workspace.rename"),
    });
    const name = within(form).getByRole("textbox", {
      name: t("tasks.workspace.rename"),
    });
    const save = within(form).getByRole("button", {
      name: t("tasks.workspace.rename"),
    });
    expect((name as HTMLInputElement).maxLength).toBe(80);
    expect((save as HTMLButtonElement).disabled).toBe(true);

    fireEvent.change(name, { target: { value: "Platform Team" } });
    expect((save as HTMLButtonElement).disabled).toBe(false);
    fireEvent.click(save);

    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        "/owner@example.com/api/workspaces/ws-1",
        expect.objectContaining({
          method: "PATCH",
          body: JSON.stringify({ name: "Platform Team" }),
        }),
      ),
    );
    expect(await within(page).findByText("Platform Team")).toBeTruthy();
  });

  it("owner dapat mengundang, mengelola undangan, dan mengelola anggota", async () => {
    const fetchMock = workspaceFetchMock();
    vi.stubGlobal("fetch", fetchMock);
    const { page } = await openManagementPage(ownerWorkspace);

    expect(
      within(page).getByText("owner@example.com"),
    ).toBeTruthy();
    expect(
      within(page).getByRole("button", {
        name: t("tasks.workspace.remove", { email: "member@example.com" }),
      }),
    ).toBeTruthy();
    expect(
      within(page).getByRole("button", { name: t("tasks.workspace.transfer") }),
    ).toBeTruthy();
    const membersTab = within(page).getByRole("tab", {
      name: t("tasks.workspace.tab_members"),
    });
    expect(membersTab.getAttribute("aria-selected")).toBe("true");
    expect(membersTab.className).toContain("rounded");

    fireEvent.click(
      within(page).getByRole("tab", {
        name: t("tasks.workspace.tab_invitations"),
      }),
    );
    expect(
      within(page).getByRole("textbox", { name: t("tasks.workspace.invite") }),
    ).toBeTruthy();
    expect(
      within(page).getByText(t("tasks.workspace.pending_invitations")),
    ).toBeTruthy();
    expect(within(page).getByText("pending@example.com")).toBeTruthy();
    fireEvent.change(
      within(page).getByRole("textbox", { name: t("tasks.workspace.invite") }),
      { target: { value: "baru@example.com" } },
    );
    fireEvent.click(
      within(page).getByRole("button", { name: t("tasks.workspace.invite") }),
    );

    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        "/owner@example.com/api/workspaces/ws-1/invitations",
        expect.objectContaining({
          method: "POST",
          body: JSON.stringify({ email: "baru@example.com" }),
        }),
      ),
    );
    expect(
      await within(page).findByText(
        t("tasks.workspace.invite_sent", { email: "baru@example.com" }),
      ),
    ).toBeTruthy();

    const invitationsTab = within(page).getByRole("tab", {
      name: t("tasks.workspace.tab_invitations"),
    });
    fireEvent.keyDown(invitationsTab, { key: "ArrowRight" });
    expect(
      within(page)
        .getByRole("tab", { name: t("tasks.workspace.tab_settings") })
        .getAttribute("aria-selected"),
    ).toBe("true");
    expect(
      within(page).getByRole("button", { name: t("tasks.workspace.rename") }),
    ).toBeTruthy();
    expect(
      within(page).getByRole("button", { name: t("tasks.workspace.delete") }),
    ).toBeTruthy();
    expect(
      within(page).queryByRole("textbox", { name: t("tasks.workspace.invite") }),
    ).toBeNull();
  });

  it("member hanya melihat anggota dan dapat keluar melalui pengaturan", async () => {
    const fetchMock = workspaceFetchMock();
    vi.stubGlobal("fetch", fetchMock);
    const { page } = await openManagementPage(memberWorkspace);

    expect(within(page).getByText("member@example.com")).toBeTruthy();
    expect(
      within(page).getByRole("tab", { name: t("tasks.workspace.tab_members") })
        .getAttribute("aria-selected"),
    ).toBe("true");
    expect(
      within(page).queryByRole("textbox", { name: t("tasks.workspace.invite") }),
    ).toBeNull();
    expect(
      within(page).queryByRole("button", { name: t("tasks.workspace.rename") }),
    ).toBeNull();
    expect(
      within(page).queryByRole("button", {
        name: t("tasks.workspace.remove", { email: "member@example.com" }),
      }),
    ).toBeNull();
    fireEvent.click(
      within(page).getByRole("tab", {
        name: t("tasks.workspace.tab_invitations"),
      }),
    );
    expect(
      within(page).getByText(t("tasks.workspace.owner_invite_only")),
    ).toBeTruthy();
    fireEvent.click(
      within(page).getByRole("tab", {
        name: t("tasks.workspace.tab_settings"),
      }),
    );
    expect(
      within(page).getByRole("button", { name: t("tasks.workspace.leave") }),
    ).toBeTruthy();
    expect(
      fetchMock.mock.calls.some(
        ([path, init]) =>
          path === "/owner@example.com/api/workspaces/ws-1/invitations" &&
          (init as RequestInit | undefined)?.method === "GET",
      ),
    ).toBe(false);
  });

  it("menampilkan error undangan tanpa meninggalkan halaman", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn((path: string, init?: RequestInit) => {
        if (path === "/owner@example.com/api/workspaces/ws-1/members") {
          return Promise.resolve({
            ok: true,
            json: async () => ({ members }),
          });
        }
        if (path === "/owner@example.com/api/workspaces/ws-1/invitations" && init?.method === "GET") {
          return Promise.resolve({
            ok: true,
            json: async () => ({ invitations: [] }),
          });
        }
        return Promise.resolve({
          ok: false,
          json: async () => ({
            error: t("err.invitation_cooldown"),
          }),
        });
      }),
    );
    const { page } = await openManagementPage(ownerWorkspace);

    fireEvent.click(
      within(page).getByRole("tab", {
        name: t("tasks.workspace.tab_invitations"),
      }),
    );
    fireEvent.change(
      within(page).getByRole("textbox", { name: t("tasks.workspace.invite") }),
      { target: { value: "baru@example.com" } },
    );
    fireEvent.click(
      within(page).getByRole("button", { name: t("tasks.workspace.invite") }),
    );

    expect(await within(page).findByRole("alert")).toHaveProperty(
      "textContent",
      t("err.invitation_cooldown"),
    );
    expect(
      within(page).getByRole("heading", {
        name: t("tasks.workspace.manage_title", {
          workspace: ownerWorkspace.name,
        }),
      }),
    ).toBeTruthy();
  });
});
