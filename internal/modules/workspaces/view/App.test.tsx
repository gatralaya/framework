import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { t } from "../../app/view/i18n";
import { WorkspacesApp, WorkspacesPage } from "./App";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

describe("WorkspacesPage", () => {
  it("menahan skeleton sampai sesi dan daftar workspace selesai dimuat", async () => {
    window.history.replaceState(null, "", "/workspaces");
    type Response = { ok: boolean; json: () => Promise<unknown> };
    let resolveSession!: (response: Response) => void;
    let resolveWorkspaces!: (response: Response) => void;
    const sessionResponse = new Promise<Response>((resolve) => {
      resolveSession = resolve;
    });
    const workspacesResponse = new Promise<Response>((resolve) => {
      resolveWorkspaces = resolve;
    });
    const fetchMock = vi.fn((path: string) => {
      if (path === "/api/auth/me") return sessionResponse;
      if (path === "/owner@example.com/api/workspaces") return workspacesResponse;
      return Promise.resolve({ ok: true, json: async () => ({}) });
    });
    vi.stubGlobal("fetch", fetchMock);

    render(<WorkspacesApp />);

    expect(
      screen.getByRole("status", { name: t("workspaces.loading") }),
    ).toBeTruthy();
    expect(screen.queryByText(t("workspaces.loading"))).toBeNull();
    expect(screen.queryByText(t("workspaces.empty"))).toBeNull();
    expect(screen.queryByText("Ruang khusus")).toBeNull();
    expect(fetchMock).not.toHaveBeenCalledWith(
      "/owner@example.com/api/workspaces",
      expect.anything(),
    );

    resolveSession({
      ok: true,
      json: async () => ({
        user: { id: "owner-1", email: "owner@example.com" },
      }),
    });

    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        "/owner@example.com/api/workspaces",
        expect.objectContaining({ method: "GET" }),
      ),
    );
    expect(
      screen.getByRole("status", { name: t("workspaces.loading") }),
    ).toBeTruthy();

    resolveWorkspaces({
      ok: true,
      json: async () => ({
        workspaces: [
          {
            id: "ws-1",
            name: "Ruang khusus",
            type: "personal",
            role: "owner",
            created_at: "2026-12-01T00:00:00Z",
            updated_at: "2026-12-01T00:00:00Z",
          },
        ],
      }),
    });

    expect(await screen.findByText("Ruang khusus")).toBeTruthy();
    expect(
      screen.queryByRole("status", { name: t("workspaces.loading") }),
    ).toBeNull();
  });

  it("menampilkan daftar workspace dan personal terkunci", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({
          workspaces: [
            {
              id: "ws-personal",
              name: "Pribadi",
              type: "personal",
              role: "owner",
              created_at: "2026-12-01T00:00:00Z",
              updated_at: "2026-12-01T00:00:00Z",
            },
            {
              id: "ws-team",
              name: "Tim Produk",
              type: "shared",
              role: "owner",
              created_at: "2026-12-02T00:00:00Z",
              updated_at: "2026-12-02T00:00:00Z",
            },
          ],
        }),
      }),
    );

    const onManage = vi.fn();
    render(<WorkspacesPage username="owner@example.com" onManage={onManage} />);

    expect(await screen.findByText("Tim Produk")).toBeTruthy();
    const listHeading = screen.getByRole("heading", {
      name: t("workspaces.list"),
    });
    expect(listHeading.parentElement?.parentElement?.className).toContain(
      "rounded",
    );
    expect(screen.getByText(t("workspaces.personal_locked"))).toBeTruthy();
    expect(
      screen.getAllByRole("link", { name: t("workspaces.open_tasks") }).length,
    ).toBe(2);
    fireEvent.click(screen.getByRole("button", { name: t("workspaces.manage") }));
    expect(onManage).toHaveBeenCalledWith("ws-team");
  });

  it("uses the shared empty collection state when no workspaces exist", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ workspaces: [] }),
      }),
    );

    render(<WorkspacesPage username="owner@example.com" />);

    const empty = await screen.findByText(t("workspaces.empty"));
    expect(empty.closest('[role="status"]')).toBeTruthy();
  });

  it("membuat workspace lalu memilihnya", async () => {
    const created = {
      id: "ws-new",
      name: "Rapat",
      type: "shared",
      role: "owner",
      created_at: "2026-12-07T00:00:00Z",
      updated_at: "2026-12-07T00:00:00Z",
    };
    const fetchMock = vi.fn((path: string, init?: RequestInit) => {
      if (path === "/owner@example.com/api/workspaces" && init?.method === "POST") {
        return Promise.resolve({ ok: true, json: async () => ({ workspace: created }) });
      }
      return Promise.resolve({ ok: true, json: async () => ({ workspaces: [created] }) });
    });
    vi.stubGlobal("fetch", fetchMock);
    const onWorkspaceChange = vi.fn();

    render(
      <WorkspacesPage
        username="owner@example.com"
        showHeader={false}
        onWorkspaceChange={onWorkspaceChange}
      />,
    );
    await screen.findByText("Rapat");
    const form = screen.getByRole("form", { name: t("workspaces.create") });
    const createButton = within(form).getByRole("button", {
      name: t("workspaces.create"),
    }) as HTMLButtonElement;
    expect(createButton.disabled).toBe(true);

    fireEvent.change(
      within(form).getByRole("textbox", { name: t("workspaces.name_placeholder") }),
      { target: { value: "Rapat" } },
    );
    expect(createButton.disabled).toBe(false);
    createButton.focus();
    expect(document.activeElement).toBe(createButton);
    fireEvent.submit(form);

    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        "/owner@example.com/api/workspaces",
        expect.objectContaining({
          method: "POST",
          body: JSON.stringify({ name: "Rapat" }),
        }),
      ),
    );
    expect(onWorkspaceChange).toHaveBeenCalledWith("ws-new");
  });

  it("membuka pengelolaan sebagai halaman SPA dan kembali ke daftar", async () => {
    window.history.replaceState(
      null,
      "",
      "/workspaces?workspace=ws-team&view=manage",
    );
    const workspace = {
      id: "ws-team",
      name: "Tim Produk",
      type: "shared",
      role: "owner",
      created_at: "2026-12-02T00:00:00Z",
      updated_at: "2026-12-02T00:00:00Z",
    };
    const fetchMock = vi.fn((path: string) => {
      if (path === "/api/auth/me") {
        return Promise.resolve({
          ok: true,
          json: async () => ({ user: { id: "owner-1", email: "owner@example.com" } }),
        });
      }
      if (path === "/owner@example.com/api/workspaces") {
        return Promise.resolve({
          ok: true,
          json: async () => ({ workspaces: [workspace] }),
        });
      }
      if (path === "/owner@example.com/api/workspaces/ws-team/members") {
        return Promise.resolve({
          ok: true,
          json: async () => ({
            members: [
              {
                id: "owner-1",
                email: "owner@example.com",
                role: "owner",
                joined_at: "2026-12-02T00:00:00Z",
              },
            ],
          }),
        });
      }
      return Promise.resolve({
        ok: true,
        json: async () => ({ invitations: [] }),
      });
    });
    vi.stubGlobal("fetch", fetchMock);

    render(<WorkspacesApp />);

    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        "/owner@example.com/api/workspaces",
        expect.objectContaining({ method: "GET" }),
      ),
    );
    expect(
      await screen.findByRole("heading", {
        name: t("tasks.workspace.manage_title", { workspace: workspace.name }),
      }),
    ).toBeTruthy();
    expect(document.querySelector("[data-app-shell-main]")).toBeNull();
    expect(screen.getAllByRole("tab")).toHaveLength(3);
    expect(window.location.search).toContain("view=manage");

    fireEvent.click(
      screen.getByRole("button", {
        name: new RegExp(t("workspaces.back")),
      }),
    );

    expect(
      await screen.findByRole("list", { name: t("workspaces.list") }),
    ).toBeTruthy();
    expect(window.location.search).not.toContain("view=manage");
  });

  it("menerima undangan dari tautan email lalu membuka workspace", async () => {
    window.history.replaceState(
      null,
      "",
      "/workspaces?invitation=inv-1&token=tok-1",
    );
    const workspace = {
      id: "ws-team",
      name: "Tim Produk",
      type: "shared",
      role: "member",
      created_at: "2026-12-02T00:00:00Z",
      updated_at: "2026-12-02T00:00:00Z",
    };
    const fetchMock = vi.fn((path: string, init?: RequestInit) => {
      if (path === "/api/auth/me") {
        return Promise.resolve({
          ok: true,
          json: async () => ({ user: { id: "member-1", email: "member@example.com" } }),
        });
      }
      if (path.startsWith("/member@example.com/api/workspace-invitations/inv-1?")) {
        return Promise.resolve({
          ok: true,
          json: async () => ({
            invitation: {
              id: "inv-1",
              workspace_id: "ws-team",
              workspace_name: "Tim Produk",
              email: "member@example.com",
              status: "pending",
              expires_at: "2026-12-09T00:00:00Z",
              invited_by: { id: "owner-1", email: "owner@example.com" },
            },
          }),
        });
      }
      if (
        path === "/member@example.com/api/workspace-invitations/inv-1/accept" &&
        init?.method === "POST"
      ) {
        return Promise.resolve({
          ok: true,
          json: async () => ({ workspace }),
        });
      }
      if (path === "/member@example.com/api/workspaces") {
        return Promise.resolve({
          ok: true,
          json: async () => ({ workspaces: [workspace] }),
        });
      }
      return Promise.resolve({
        ok: true,
        json: async () => ({ members: [], invitations: [] }),
      });
    });
    vi.stubGlobal("fetch", fetchMock);

    render(<WorkspacesApp />);

    expect(
      await screen.findByRole("heading", {
        name: t("workspaces.invitation.heading", { workspace: "Tim Produk" }),
      }),
    ).toBeTruthy();
    fireEvent.click(
      screen.getByRole("button", { name: t("workspaces.invitation.accept") }),
    );

    expect(
      await screen.findByRole("heading", {
        name: t("workspaces.invitation.accepted"),
      }),
    ).toBeTruthy();
    fireEvent.click(
      screen.getByRole("button", { name: t("workspaces.invitation.open") }),
    );

    await waitFor(() =>
      expect(window.location.search).toContain("workspace=ws-team"),
    );
  });
});
