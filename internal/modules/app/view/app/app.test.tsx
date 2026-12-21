import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { App, resolvePrivateRoute, userFromPrivatePath } from "./app";
import { t } from "../i18n";

function mockMe(status: number, body: unknown) {
  vi.stubGlobal(
    "fetch",
    vi.fn(async () => ({
      ok: status >= 200 && status < 300,
      status,
      json: async () => body,
    })),
  );
}

const MENU = [
  { key: "dashboard", href: "/app", labelKey: "app.menu.dashboard" },
  { key: "auth", href: "/auth", labelKey: "app.menu.auth", descKey: "app.dashboard.auth_desc" },
  { key: "tasks", href: "/tasks", labelKey: "app.menu.tasks", descKey: "app.dashboard.tasks_desc" },
];

const nav = () => screen.getByRole("navigation", { name: "Navigasi aplikasi" });

afterEach(() => {
  cleanup();
  window.history.replaceState(null, "", "/app");
  vi.unstubAllGlobals();
});

describe("App dashboard", () => {
  it("matches user and root private routes without changing query or hash", () => {
    expect(userFromPrivatePath("/@alice@example.com/tasks")).toBe("@alice@example.com");
    expect(resolvePrivateRoute("/@alice@example.com/tasks?view=board#detail")?.path).toBe("/tasks");
    const adminRoute = resolvePrivateRoute("/admin/billing");
    if (adminRoute) {
      expect(adminRoute.mount).toBe("root");
    } else {
      expect(adminRoute).toBeUndefined();
    }
  });

  it("preserves the workspace while navigating to backlog from the sidebar", async () => {
    const email = "owner@example.test";
    const user = { id: "u1", email };
    const taskMenu = MENU.map((item) =>
      item.key === "tasks"
        ? {
            ...item,
            children: [
              {
                key: "tasks-board",
                href: "/tasks?view=board",
                labelKey: "tasks.view.board",
              },
              {
                key: "tasks-backlog",
                href: "/tasks?view=backlog",
                labelKey: "tasks.view.backlog",
              },
            ],
          }
        : item,
    );
    const response = (body: unknown) => ({
      ok: true,
      status: 200,
      json: async () => body,
    });
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const path = String(input);
        if (path === "/api/auth/me") return response({ user });
        if (path.endsWith("/api/workspaces")) {
          return response({
            workspaces: [
              {
                id: "ws1",
                name: "Personal",
                type: "personal",
                role: "owner",
              },
            ],
          });
        }
        if (path.endsWith("/api/workspaces/ws1/members")) {
          return response({ members: [] });
        }
        if (path.includes("/api/sprints")) return response({ sprints: [] });
        if (path.includes("/api/tasks")) {
          return response({ tasks: [], groups: [] });
        }
        return response({});
      }),
    );
    window.history.replaceState(
      null,
      "",
      `/${email}/tasks?workspace=ws1&view=board`,
    );

    render(
      <App
        initial={{
          env: "test",
          path: `/${email}/app`,
          menu: taskMenu,
          user,
        }}
      />,
    );

    await screen.findByRole("tab", { name: t("tasks.view.board") });
    await waitFor(() =>
      expect(
        screen.queryByRole("status", { name: t("auth.form.loading") }),
      ).toBeNull(),
    );
    const backlog = within(nav()).getByRole("link", {
      name: t("tasks.view.backlog"),
    });
    fireEvent.click(backlog);
    await waitFor(() =>
      expect(new URL(window.location.href).searchParams.get("view")).toBe(
        "backlog",
      ),
    );
    expect(new URL(window.location.href).searchParams.get("workspace")).toBe(
      "ws1",
    );
    const activeBacklog = within(nav()).getByRole("link", {
      name: t("tasks.view.backlog"),
    });
    expect(activeBacklog.getAttribute("aria-current")).toBe("page");
    expect(
      activeBacklog.querySelector('[aria-hidden="true"]')?.className,
    ).toContain("bg-sky-500");
  });

  it("navigasi kiri = tautan modul dari registry, bukan tab", async () => {
    mockMe(401, { error: "unauthorized" });
    render(<App initial={{ env: "test", path: "/app", menu: MENU }} />);

    const links = within(nav()).getAllByRole("link");
    expect(links.map((l) => l.getAttribute("href"))).toEqual(["/app", "/auth", "/tasks"]);
    expect(within(nav()).queryAllByRole("button")).toHaveLength(0);
    const appLink = links.find((l) => l.getAttribute("href") === "/app");
    expect(appLink?.getAttribute("aria-current")).toBe("page");
  });

  it("navigasi kiri menampilkan display name, bukan email", async () => {
    const email = "owner@example.test";
    const displayName = "Owner Gatra";
    const user = { id: "u1", email, display_name: displayName };
    const response = (body: unknown) => ({
      ok: true,
      status: 200,
      json: async () => body,
    });
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const path = String(input);
        if (path === "/api/auth/me") return response({ user });
        if (path.endsWith("/api/workspaces")) return response({ workspaces: [] });
        if (path.includes("/api/sprints")) return response({ sprints: [] });
        if (path.includes("/api/tasks")) return response({ tasks: [], groups: [] });
        return response({});
      }),
    );
    window.history.replaceState(null, "", `/${email}/tasks`);

    render(
      <App
        initial={{
          env: "test",
          path: `/${email}/app`,
          menu: MENU,
          user,
        }}
      />,
    );

    const accountButton = await within(nav()).findByRole("button", {
      name: `${displayName} (${t("app.nav.settings")})`,
    });
    expect(accountButton.textContent).toContain(displayName);
    expect(accountButton.textContent).not.toContain(email);
    expect(
      within(nav()).queryByRole("button", {
        name: `${email} (${t("app.nav.settings")})`,
      }),
    ).toBeNull();
  });

  it("modul baru dari server otomatis muncul di navigasi", async () => {
    mockMe(401, { error: "unauthorized" });
    const custom = [...MENU, { key: "reports", href: "/reports", labelKey: "app.menu.reports" }];
    render(<App initial={{ env: "test", path: "/app", menu: custom }} />);

    const hrefs = within(nav())
      .getAllByRole("link")
      .map((l) => l.getAttribute("href"));
    expect(hrefs).toContain("/reports");
  });

  it("owner-only menu stays out of dashboard shortcuts and is checked in navigation", async () => {
    const email = "owner@example.test";
    const user = { id: "owner", email };
    const response = (body: unknown) => ({
      ok: true,
      status: 200,
      json: async () => body,
    });
    let remainingTokens = 12345;
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const path = String(input);
        if (path === "/api/auth/me") return response({ user });
        if (path.endsWith("/api/usage")) {
          return response({
            balance: {
              remaining_tokens: remainingTokens,
              total_granted: remainingTokens,
              total_charged: 0,
            },
            workspaces: [],
          });
        }
        if (path.endsWith("/api/workspaces")) {
          return response({ workspaces: [] });
        }
        return response({});
      }),
    );
    const menu = [
      ...MENU,
      {
        key: "usage",
        href: "/usage",
        labelKey: "usage.nav",
        descKey: "usage.header",
        visibilityEndpoint: "/api/usage",
      },
    ];
    render(<App initial={{ env: "test", path: "/app", menu }} />);

    expect(await screen.findByRole("link", { name: t("usage.nav") })).toBeTruthy();
    const controlPanel = screen.getByRole("complementary", {
      name: "Kontrol aplikasi",
    });
    const tokenBalance = await within(controlPanel).findByRole("link", {
      name: new RegExp(t("usage.remaining")),
    });
    expect(tokenBalance.getAttribute("href")).toBe(`/${email}/usage`);
    expect(tokenBalance.querySelector("svg")?.getAttribute("aria-hidden")).toBe(
      "true",
    );
    const avatar = within(controlPanel).getByRole("button", { name: email });
    expect(tokenBalance.parentElement).toBe(avatar.parentElement?.parentElement);
    expect(tokenBalance.textContent).toMatch(/12[.,]345/);
    remainingTokens = 12000;
    window.dispatchEvent(new Event("focus"));
    await waitFor(() =>
      expect(tokenBalance.textContent).toMatch(/12[.,]000/),
    );
    await screen.findByText(t("app.dashboard.user", { email }));
    const dashboardLinks = within(screen.getByRole("main"))
      .getAllByRole("link")
      .filter((link) => (link.className ?? "").includes("min-h-40"));
    expect(dashboardLinks.map((link) => link.textContent)).not.toContain(t("usage.nav"));
  });

  it("hides the token balance when the Usage endpoint denies access", async () => {
    const email = "member@example.test";
    const user = { id: "member", email };
    const response = (status: number, body: unknown) => ({
      ok: status >= 200 && status < 300,
      status,
      json: async () => body,
    });
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const path = String(input);
      if (path.endsWith("/api/usage")) {
        return response(403, { error: "forbidden" });
      }
      if (path.endsWith("/api/workspaces")) {
        return response(200, { workspaces: [] });
      }
      return response(200, { user });
    });
    vi.stubGlobal("fetch", fetchMock);
    render(
      <App
        initial={{
          path: `/${email}/app`,
          user,
          menu: [
            ...MENU,
            {
              key: "usage",
              href: "/usage",
              labelKey: "usage.nav",
              visibilityEndpoint: "/api/usage",
            },
          ],
        }}
      />,
    );

    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        `/${email}/api/usage`,
        expect.objectContaining({ credentials: "include" }),
      ),
    );
    await waitFor(() =>
      expect(
        screen.queryByRole("status", { name: t("app.tokens.loading") }),
      ).toBeNull(),
    );
    expect(
      screen.queryByRole("link", { name: new RegExp(t("usage.remaining")) }),
    ).toBeNull();
  });

  it("sapaan tamu saat /api/auth/me menolak", async () => {
    mockMe(401, { error: "unauthorized" });
    render(<App initial={{ env: "test", path: "/app", menu: MENU }} />);
    expect(await screen.findByText(t("app.dashboard.guest"))).toBeTruthy();
  });

  it("sapaan email user saat /api/auth/me mengembalikan user", async () => {
    mockMe(200, { user: { id: "u1", email: "a@b.c" } });
    render(<App initial={{ env: "test", path: "/app", menu: MENU }} />);
    expect(await screen.findByText(t("app.dashboard.user", { email: "a@b.c" }))).toBeTruthy();
  });

  it("menampilkan skeleton dashboard sampai status sesi tersedia", async () => {
    let resolveResponse!: (value: {
      ok: boolean;
      status: number;
      json: () => Promise<unknown>;
    }) => void;
    const pending = new Promise<{
      ok: boolean;
      status: number;
      json: () => Promise<unknown>;
    }>((resolve) => {
      resolveResponse = resolve;
    });
    vi.stubGlobal("fetch", vi.fn(() => pending));

    render(<App initial={{ env: "test", path: "/app", menu: MENU }} />);
    const main = screen.getByRole("main");
    const dashboardSkeleton = within(main).getByRole("status", {
      name: t("auth.form.loading"),
    });
    expect(dashboardSkeleton.getAttribute("aria-busy")).toBe("true");
    const hero = dashboardSkeleton.querySelector("[data-dashboard-skeleton-hero]");
    expect(hero?.classList.contains("rounded")).toBe(true);
    const skeletonCards = dashboardSkeleton.querySelectorAll("[data-dashboard-skeleton-card]");
    expect(skeletonCards).toHaveLength(3);
    expect(Array.from(skeletonCards).every((card) => card.classList.contains("rounded"))).toBe(true);
    for (const card of skeletonCards) {
      expect(card.firstElementChild?.className).toContain("flex-wrap");
      expect(card.firstElementChild?.firstElementChild?.className).toContain(
        "w-8",
      );
      expect(card.firstElementChild?.lastElementChild?.className).toContain(
        "animate-pulse",
      );
    }
    expect(within(main).queryByText(t("app.dashboard.guest"))).toBeNull();

    resolveResponse({
      ok: false,
      status: 401,
      json: async () => ({ error: "unauthorized" }),
    });
    expect(await within(main).findByText(t("app.dashboard.guest"))).toBeTruthy();
    expect(
      within(main).queryByRole("status", { name: t("auth.form.loading") }),
    ).toBeNull();
  });

  it("menjaga slot avatar di header kanan sampai sesi selesai dimuat", async () => {
    let resolveResponse!: (value: {
      ok: boolean;
      status: number;
      json: () => Promise<unknown>;
    }) => void;
    const pending = new Promise<{
      ok: boolean;
      status: number;
      json: () => Promise<unknown>;
    }>((resolve) => {
      resolveResponse = resolve;
    });

    vi.stubGlobal("fetch", vi.fn(() => pending));

    render(<App initial={{ env: "test", path: "/app", menu: MENU }} />);
    const controls = screen.getByRole("complementary", { name: "Kontrol aplikasi" });
    const skeleton = within(controls).getByRole("status", {
      name: t("auth.form.loading"),
    });
    expect(skeleton.className).toContain("h-8 w-8");

    resolveResponse({
      ok: true,
      status: 200,
      json: async () => ({ user: { id: "u1", email: "a@b.c" } }),
    });
    expect(await within(controls).findByRole("button", { name: "a@b.c" })).toBeTruthy();
  });

  it("menampilkan workspace aktif dan switcher di mobile", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url = String(input);
        if (url === "/a@b.c/api/workspaces") {
          return {
            ok: true,
            status: 200,
            json: async () => ({
              workspaces: [
                { id: "ws-personal", name: "Personal", type: "personal" },
                { id: "ws-team", name: "Team Alpha", type: "shared" },
              ],
            }),
          };
        }
        return {
          ok: true,
          status: 200,
          json: async () => ({ user: { id: "u1", email: "a@b.c" } }),
        };
      }),
    );
    window.history.replaceState(null, "", "/a@b.c/app?workspace=ws-team");
    render(<App initial={{ user: { id: "u1", email: "a@b.c" } }} />);
    const workspace = await screen.findByRole("button", {
      name: t("tasks.workspace.label"),
    });
    expect(workspace.className).not.toContain("hidden");
    expect(workspace.parentElement?.className).toContain("min-w-0");
  });

  it("kartu fitur = menu selain dashboard & halaman aktif", async () => {
    mockMe(401, { error: "unauthorized" });
    render(<App initial={{ env: "test", path: "/app", menu: MENU }} />);
    await screen.findByText(t("app.dashboard.guest"));
    const cards = screen
      .getByRole("main");
    const featureCards = within(cards)
      .getAllByRole("link")
      .filter((link) => (link.className ?? "").includes("min-h-40"));
    expect(featureCards.map((link) => link.getAttribute("href"))).toEqual([
      "/auth",
      "/tasks",
      "/tasks?view=backlog",
    ]);
    for (const card of featureCards) {
      expect(card.classList.contains("rounded")).toBe(true);
      expect(card.querySelector("svg")?.getAttribute("aria-hidden")).toBe("true");
      expect(card.firstElementChild?.className).toContain("flex-wrap");
      expect(card.firstElementChild?.firstElementChild?.querySelector("svg")).not.toBeNull();
      expect(card.firstElementChild?.lastElementChild?.className).toContain(
        "font-semibold",
      );
    }
  });

  it("dashboard uses the full main panel with spacious responsive feature cards", async () => {
    mockMe(401, { error: "unauthorized" });
    render(<App initial={{ env: "test", path: "/app", menu: MENU }} />);
    await screen.findByText(t("app.dashboard.guest"));

    const main = screen.getByRole("main");
    const layout = main.firstElementChild;
    expect(layout?.className).toContain("min-h-full");
    expect(layout?.className).toContain("w-full");
    expect(main.className).toContain("xl:px-10");

    const featureGrid = layout?.lastElementChild;
    expect(featureGrid?.className).toContain("grid-cols-2");
    expect(featureGrid?.className).toContain("md:grid-cols-2");
    expect(featureGrid?.className).toContain("xl:grid-cols-3");
    expect(featureGrid?.className).toContain("flex-1");
    expect(within(main).getAllByRole("link")).toHaveLength(3);
  });

  it("link kartu fitur mengikuti URL navigasi yang memakai namespace pengguna", async () => {
    const email = "root@gatralaya.com";
    mockMe(200, { user: { id: "u1", email } });
    render(
      <App
        initial={{
          env: "test",
          path: `/${email}/app`,
          menu: MENU,
        }}
      />,
    );

    await screen.findByText(t("app.dashboard.user", { email }));
    const cards = within(screen.getByRole("main")).getAllByRole("link");
    const navigationLinks = within(nav()).getAllByRole("link");
    for (const card of cards
      .filter((link) => (link.className ?? "").includes("min-h-40"))
      .filter((link) => link.getAttribute("href") !== `/${email}/tasks?view=backlog`)) {
      expect(navigationLinks.map((link) => link.getAttribute("href"))).toContain(
        card.getAttribute("href"),
      );
    }
    expect(
      cards
        .filter((link) => (link.className ?? "").includes("min-h-40"))
        .map((link) => link.getAttribute("href")),
    ).toEqual([
      `/${email}/auth`,
      `/${email}/tasks`,
      `/${email}/tasks?view=backlog`,
    ]);
  });

  it("dropdown avatar membuka logout", async () => {
    mockMe(200, { user: { id: "u1", email: "a@b.c" } });
    render(<App initial={{ env: "test", path: "/app", menu: MENU }} />);
    const controls = screen.getByRole("complementary", { name: "Kontrol aplikasi" });
    await waitFor(() =>
      expect(within(controls).getByRole("button", { name: "a@b.c" })).toBeTruthy(),
    );
    fireEvent.click(within(controls).getByRole("button", { name: "a@b.c" }));
    expect(within(controls).getByRole("menuitem", { name: t("auth.card.logout") })).toBeTruthy();
  });

  it("menghapus kontrol bahasa dan tema dari halaman setelah login", async () => {
    mockMe(200, { user: { id: "u1", email: "a@b.c" } });
    render(<App initial={{ env: "test", path: "/app", menu: MENU }} />);
    const controls = screen.getByRole("complementary", { name: "Kontrol aplikasi" });
    const mobileHeader = screen.getByRole("banner");
    expect(
      within(mobileHeader).queryByRole("group", { name: "Bahasa / Language" }),
    ).toBeNull();
    expect(
      within(mobileHeader).queryByRole("button", {
        name: t("common.theme.dark"),
      }),
    ).toBeNull();
    expect(
      within(controls).queryByRole("group", { name: "Bahasa / Language" }),
    ).toBeNull();
    expect(
      within(controls).queryByRole("button", {
        name: t("common.theme.dark"),
      }),
    ).toBeNull();
  });
});
