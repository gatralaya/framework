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
  window.history.replaceState(null, "", "/");
});

describe("private app router", () => {
  it.each([
    [`/${username}/app`, "/app", "user"],
    [`/${username}/tasks?view=backlog#task-1`, "/tasks", "user"],
    [`/${username}/workspaces`, "/workspaces", "user"],
    [`/${username}/sprints`, "/sprints", "user"],
    [`/${username}/plan`, "/plan", "user"],
    [`/${username}/insights`, "/insights", "user"],
    ...optionalPrivateRoutes,
  ] as const)("resolves existing private URL %s", (url, path, mount) => {
    expect(resolvePrivateRoute(url)).toMatchObject({ path, mount });
  });

  it("extracts user namespace and does not resolve unrelated paths", () => {
    expect(userFromPrivatePath(`/${username}/tasks`)).toBe(username);
    expect(resolvePrivateRoute("/unrelated/path")).toBeUndefined();
  });

  it("renders a module-owned loading shape for every lazy private page", () => {
    const props = {
      username,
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
});
