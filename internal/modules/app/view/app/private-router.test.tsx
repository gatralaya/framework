import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { App, resolvePrivateRoute, userFromPrivatePath } from "./app";
import { privateRoutes } from "../private-registry.generated";
import { t } from "../i18n";

const email = "alice@example.test";
const username = `@${email}`;
const userPath = `/${email}`;
const menu = [
  { key: "dashboard", href: "/app", labelKey: "app.menu.dashboard" },
  { key: "tasks", href: "/tasks", labelKey: "app.menu.tasks" },
];
const optionalPrivateRoutes = ([
  [`/${username}/usage`, "/usage", "user"],
  ["/admin/billing?tab=accounts#owner", "/admin/billing", "root"],
] as const).filter(([, path, mount]) =>
  privateRoutes.some((route) => route.path === path && route.mount === mount),
);

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  window.history.replaceState(null, "", "/");
});

describe("private app router", () => {
  it.each([
    [`/${username}/app`, "/app", "user"],
    [`/${username}/tasks?view=backlog#task-1`, "/tasks", "user"],
    [`/${username}/workspaces`, "/workspaces", "user"],
    [`/${username}/sprints`, "/sprints", "user"],
    [`/${username}/sprints/plan`, "/sprints/plan", "user"],
    [`/${username}/insights/velocity`, "/insights/velocity", "user"],
    [`/${username}/insights/sprints/burndown`, "/insights/sprints/burndown", "user"],
    [`/${username}/insights`, "/insights", "user"],
    ...optionalPrivateRoutes,
  ] as const)("resolves existing private URL %s", (url, path, mount) => {
    expect(resolvePrivateRoute(url)).toMatchObject({ path, mount });
  });

  it("extracts user namespace and does not resolve unrelated paths", () => {
    expect(userFromPrivatePath(`/${username}/tasks`)).toBe(username);
    expect(resolvePrivateRoute("/unrelated/path")).toBeUndefined();
    expect(resolvePrivateRoute(`/${username}/insights/sprints/burnup`)).toMatchObject({
      path: "/insights",
      menuKey: "insights",
    });
  });

  it("renders a module-owned loading shape for every lazy private page", () => {
    const props = {
      username,
      user: null,
      userLoading: false,
      pathname: `${userPath}/app`,
      search: "",
      hash: "",
      navigate: vi.fn(),
    };
    const lazyRoutes = privateRoutes.filter((route) => route.load);

    expect(lazyRoutes.length).toBeGreaterThan(0);
    for (const route of lazyRoutes) {
      expect(route.loadingFallback).toBeTypeOf("function");
      if (!route.loadingFallback || !route.menuKey) {
        throw new Error(`Missing loading fallback for ${route.path}`);
      }

      const { container, unmount } = render(<route.loadingFallback {...props} />);
      expect(
        container.querySelector(`[data-route-skeleton="${route.menuKey}"]`),
      ).not.toBeNull();
      unmount();
    }
  });

  it("matches the task loading shape to the selected view", () => {
    const route = privateRoutes.find((item) => item.path === "/tasks");
    if (!route?.loadingFallback) throw new Error("Missing task loading fallback");
    const { container } = render(
      <route.loadingFallback
        username={username}
        user={null}
        userLoading={false}
        pathname={`${userPath}/tasks`}
        search="?view=archive"
        hash=""
        navigate={vi.fn()}
      />,
    );

    expect(container.querySelectorAll("article")).toHaveLength(3);
    expect(container.querySelectorAll("section")).toHaveLength(0);
  });

  it("keeps client navigation and browser history in the App SPA", async () => {
    window.history.replaceState(null, "", `${userPath}/app?from=home#top`);
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => ({
        ok: true,
        status: 200,
        json: async () => ({ user: { id: "alice", email } }),
      })),
    );

    render(
      <App
        initial={{
          env: "test",
          path: `${userPath}/app?from=home#top`,
          menu,
        }}
      />,
    );

    await screen.findByText(t("app.dashboard.user", { email }));
    fireEvent.click(
      within(screen.getByRole("navigation", { name: "Navigasi aplikasi" })).getByRole("link", {
        name: t("app.menu.tasks"),
      }),
    );
    expect(window.location.pathname).toBe(`${userPath}/tasks`);
    expect(screen.getByRole("heading", { name: t("app.menu.tasks") })).toBeTruthy();

    window.history.pushState(null, "", `${userPath}/tasks?view=backlog#task-1`);
    fireEvent.popState(window);
    await waitFor(() => {
      expect(window.location.search).toBe("?view=backlog");
      expect(window.location.hash).toBe("#task-1");
    });

    await act(async () => {
      window.history.back();
      await waitFor(() => expect(window.location.pathname).toBe(`${userPath}/tasks`));
    });
    await act(async () => {
      window.history.back();
      await waitFor(() => expect(window.location.pathname).toBe(`${userPath}/app`));
    });
    await act(async () => {
      window.history.forward();
      await waitFor(() => expect(window.location.pathname).toBe(`${userPath}/tasks`));
    });

  });

  it("loads one canonical sprint chart page under Insights and retains Overview", async () => {
    const chartMenu = [
      {
        key: "tasks",
        href: "/tasks",
        labelKey: "app.menu.tasks",
        children: [
          {
            key: "insights",
            href: "/insights",
            labelKey: "app.menu.insights",
            children: [
              {
                key: "insights-overview",
                href: "/insights",
                labelKey: "app.menu.overview",
              },
              {
                key: "burndown-burnup",
                href: "/insights/sprints/burndown",
                labelKey: "app.menu.burndown-burnup",
              },
              {
                key: "insights-velocity",
                href: "/insights/velocity",
                labelKey: "app.menu.velocity",
              },
            ],
          },
        ],
      },
    ];
    const response = (body: unknown) => ({
      ok: true,
      status: 200,
      json: async () => body,
    });
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const path = String(input);
        if (path === "/api/auth/me") {
          return response({ user: { id: "alice", email } });
        }
        if (path.endsWith("/api/workspaces")) {
          return response({
            workspaces: [
              { id: "workspace-1", name: "Team", type: "shared", role: "owner" },
            ],
          });
        }
        if (path.includes("/api/sprints?workspace_id=")) {
          return response({
            sprints: [
              {
                id: "sprint-1",
                workspace_id: "workspace-1",
                name: "Sprint",
                start_date: "2026-12-01",
                end_date: "2026-12-01",
                created_at: "2026-12-01T00:00:00Z",
                updated_at: "2026-12-01T00:00:00Z",
              },
            ],
          });
        }
        if (path.includes("/api/insights/sprints/sprint-1/chart")) {
          return response({
            sprint: {
              id: "sprint-1",
              name: "Sprint",
              start_date: "2026-12-01",
              end_date: "2026-12-01",
            },
            period: {
              start: "2026-12-01T00:00:00Z",
              end: "2026-12-01T23:59:59Z",
            },
            unit: "tasks",
            history_available: true,
            history_available_from: "2026-12-01T00:00:00Z",
            projection_updated_at: "2026-12-01T12:00:00Z",
            points: [
              {
                bucket_date: "2026-12-01",
                remaining: 1,
                completed: 0,
                total_scope: 1,
              },
            ],
          });
        }
        return response({});
      }),
    );
    window.history.replaceState(null, "", `${userPath}/insights/sprints/burndown`);

    render(
      <App
        initial={{
          path: `${userPath}/insights/sprints/burndown`,
          user: { id: "alice", email },
          menu: chartMenu,
        }}
      />,
    );

    expect(
      await screen.findByRole("img", {
        name: t("insights.sprint_chart.burndown.label"),
      }),
    ).toBeTruthy();
    expect(
      screen.queryByRole("img", {
        name: t("insights.sprint_chart.burnup.label"),
      }),
    ).toBeNull();
    const navigation = within(
      screen.getByRole("navigation", { name: "Navigasi aplikasi" }),
    );
    const insightsGroup = navigation.getByRole("button", {
      name: t("app.menu.insights"),
    });
    expect(insightsGroup.getAttribute("aria-expanded")).toBe("true");
    const overviewLink = navigation.getByRole("link", {
      name: t("app.menu.overview"),
    });
    expect(overviewLink.getAttribute("href")).toBe(`${userPath}/insights`);
    const menuLink = navigation.getByRole("link", {
      name: t("app.menu.burndown-burnup"),
    });
    expect(menuLink.getAttribute("aria-current")).toBe("page");
    expect(navigation.getAllByRole("link", {
      name: t("app.menu.burndown-burnup"),
    })).toHaveLength(1);
    const tablist = screen.getByRole("tablist", {
      name: t("insights.sprint_chart.tabs"),
    });
    expect(
      screen.getByRole("button", {
        name: t("insights.sprint_chart.sprint"),
      }),
    ).toBeTruthy();
    expect(
      screen.getAllByRole("button", {
        name: t("insights.sprint_chart.workspace"),
      }),
    ).toHaveLength(1);
    expect(within(tablist).getByRole("tab", { name: t("insights.sprint_chart.burndown.title") }).getAttribute("aria-selected")).toBe("true");
    expect(within(tablist).getByRole("tab", { name: t("insights.sprint_chart.burnup.title") }).getAttribute("aria-selected")).toBe("false");
    fireEvent.click(within(tablist).getByRole("tab", { name: t("insights.sprint_chart.burnup.title") }));
    expect(window.location.pathname).toBe(`${userPath}/insights/sprints/burndown`);
    expect(
      await screen.findByRole("img", {
        name: t("insights.sprint_chart.burnup.label"),
      }),
    ).toBeTruthy();
    expect(screen.queryByRole("img", { name: t("insights.sprint_chart.burndown.label") })).toBeNull();
  });

  it("shares the verified session with Insights instead of checking it again", async () => {
    window.history.replaceState(null, "", `${userPath}/insights`);
    const insightsRoute = privateRoutes.find((route) => route.path === "/insights");
    if (!insightsRoute?.loadPanel) throw new Error("Missing Insights manual panel");
    const loadPanel = insightsRoute.loadPanel;
    const panelLoad = vi.spyOn(insightsRoute, "loadPanel");
    const events: string[] = [];
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const path = String(input);
      if (path === "/api/auth/me") {
        return {
          ok: true,
          status: 200,
          json: async () => ({ user: { id: "alice", email } }),
        };
      }
      if (path === `${userPath}/api/workspaces`) {
        events.push("workspaces");
        return {
          ok: true,
          status: 200,
          json: async () => ({ workspaces: [] }),
        };
      }
      return { ok: true, status: 200, json: async () => ({}) };
    });
    panelLoad.mockImplementation(async () => {
      events.push("manual-panel");
      return loadPanel();
    });
    vi.stubGlobal("fetch", fetchMock);

    render(
      <App
        initial={{
          env: "test",
          path: `${userPath}/insights`,
          menu,
        }}
      />,
    );

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(`${userPath}/api/workspaces`, expect.anything());
    });
    await waitFor(() => expect(panelLoad).toHaveBeenCalled());
    expect(
      fetchMock.mock.calls.filter(([input]) => String(input) === "/api/auth/me"),
    ).toHaveLength(1);
    expect(events.indexOf("workspaces")).toBeLessThan(events.indexOf("manual-panel"));
  });

  it("renders the task sprint and workspace selectors in the app header", async () => {
    window.history.replaceState(
      null,
      "",
      `${userPath}/tasks?workspace=personal-1&view=board`,
    );
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const path = String(input);
      if (path === "/api/auth/me") {
        return {
          ok: true,
          status: 200,
          json: async () => ({ user: { id: "alice", email } }),
        };
      }
      if (path === `${userPath}/api/workspaces`) {
        return {
          ok: true,
          status: 200,
          json: async () => ({
            workspaces: [
              {
                id: "personal-1",
                name: "Pribadi",
                type: "personal",
                role: "owner",
                created_at: "",
                updated_at: "",
              },
              {
                id: "shared-1",
                name: "Tim Produk",
                type: "shared",
                role: "owner",
                created_at: "",
                updated_at: "",
              },
            ],
          }),
        };
      }
      if (path.includes("/api/sprints?workspace_id=")) {
        return {
          ok: true,
          status: 200,
          json: async () => ({
            sprints: [
              {
                id: "sprint-personal",
                workspace_id: "personal-1",
                name: "Sprint Pribadi",
                start_date: null,
                end_date: null,
                created_at: "",
                updated_at: "",
              },
            ],
          }),
        };
      }
      if (path.includes("/api/tasks?workspace_id=")) {
        return {
          ok: true,
          status: 200,
          json: async () => ({ tasks: [], groups: [] }),
        };
      }
      if (path.includes("/api/workspaces/") && path.endsWith("/members")) {
        return {
          ok: true,
          status: 200,
          json: async () => ({ members: [] }),
        };
      }
      return { ok: true, status: 200, json: async () => ({}) };
    });
    vi.stubGlobal("fetch", fetchMock);

    render(
      <App
        initial={{
          path: `${userPath}/tasks`,
          user: { id: "alice", email },
          menu,
        }}
      />,
    );

    const sprintSelectors = await screen.findAllByRole("button", {
      name: t("tasks.sprint_filter.label"),
    });
    expect(sprintSelectors).toHaveLength(1);
    expect(sprintSelectors.every((selector) => selector.closest("main") === null)).toBe(true);
    expect(
      screen.queryByRole("group", { name: t("tasks.workspace.label") }),
    ).toBeNull();

    fireEvent.click(
      screen.getByRole("button", { name: t("tasks.workspace.label") }),
    );
    fireEvent.click(
      await screen.findByRole("menuitemradio", { name: "Tim Produk" }),
    );
    await waitFor(() =>
      expect(window.location.search).toContain("workspace=shared-1"),
    );
  });

  it("switches the Sprints workspace from the app header", async () => {
    window.history.replaceState(
      null,
      "",
      `${userPath}/sprints?workspace=personal-1`,
    );
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const path = String(input);
      if (path === "/api/auth/me") {
        return {
          ok: true,
          status: 200,
          json: async () => ({ user: { id: "alice", email } }),
        };
      }
      if (path === `${userPath}/api/workspaces`) {
        return {
          ok: true,
          status: 200,
          json: async () => ({
            workspaces: [
              {
                id: "personal-1",
                name: "Pribadi",
                type: "personal",
                role: "owner",
                created_at: "",
                updated_at: "",
              },
              {
                id: "shared-1",
                name: "Tim Produk",
                type: "shared",
                role: "owner",
                created_at: "",
                updated_at: "",
              },
            ],
          }),
        };
      }
      if (path.includes("/api/sprints?workspace_id=")) {
        return {
          ok: true,
          status: 200,
          json: async () => ({ sprints: [], tasks: [] }),
        };
      }
      if (path.includes("/api/workspaces/") && path.endsWith("/members")) {
        return {
          ok: true,
          status: 200,
          json: async () => ({ members: [] }),
        };
      }
      if (path.includes("/api/tasks/groups?workspace_id=")) {
        return {
          ok: true,
          status: 200,
          json: async () => ({ groups: [] }),
        };
      }
      return { ok: true, status: 200, json: async () => ({}) };
    });
    vi.stubGlobal("fetch", fetchMock);

    render(
      <App
        initial={{
          path: `${userPath}/sprints`,
          user: { id: "alice", email },
          menu,
        }}
      />,
    );

    await screen.findByText(t("sprints.empty"));
    expect(
      screen.queryByRole("group", { name: t("tasks.workspace.label") }),
    ).toBeNull();
    fireEvent.click(
      screen.getByRole("button", { name: t("tasks.workspace.label") }),
    );
    fireEvent.click(
      await screen.findByRole("menuitemradio", { name: "Tim Produk" }),
    );

    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        `${userPath}/api/sprints?workspace_id=shared-1`,
        expect.anything(),
      ),
    );
    expect(window.location.search).toContain("workspace=shared-1");
  });

  it("uses the app header workspace selector on the Velocity page", async () => {
    window.history.replaceState(
      null,
      "",
      `${userPath}/insights/velocity?workspace=personal-1`,
    );
    const response = (body: unknown) => ({
      ok: true,
      status: 200,
      json: async () => body,
    });
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const path = String(input);
      if (path === "/api/auth/me") {
        return response({ user: { id: "alice", email } });
      }
      if (path === `${userPath}/api/workspaces`) {
        return response({
          workspaces: [
            { id: "personal-1", name: "Pribadi", type: "personal", role: "owner" },
            { id: "shared-1", name: "Tim Produk", type: "shared", role: "owner" },
          ],
        });
      }
      if (path.includes("/api/insights/velocity?workspace_id=")) {
        return response({
          workspace_id: path.endsWith("shared-1") ? "shared-1" : "personal-1",
          unit: "tasks",
          includes_synthetic_starter_activity: false,
          generated_at: "2026-12-18T00:00:00Z",
          points: [],
        });
      }
      return response({});
    });
    vi.stubGlobal("fetch", fetchMock);

    render(
      <App
        initial={{
          path: `${userPath}/insights/velocity?workspace=personal-1`,
          user: { id: "alice", email },
          menu,
        }}
      />,
    );

    expect(await screen.findByText(t("insights.velocity.no_sprints"))).toBeTruthy();
    expect(screen.getByText(t("app.menu.insights-velocity"))).toBeTruthy();
    expect(
      screen.getAllByRole("button", { name: t("tasks.workspace.label") }),
    ).toHaveLength(1);
    fireEvent.click(screen.getByRole("button", { name: t("tasks.workspace.label") }));
    fireEvent.click(await screen.findByRole("menuitemradio", { name: "Tim Produk" }));

    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        `${userPath}/api/insights/velocity?workspace_id=shared-1`,
        expect.anything(),
      ),
    );
    expect(window.location.search).toContain("workspace=shared-1");
  });
});
