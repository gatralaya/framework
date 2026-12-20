import { cleanup, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { t } from "../i18n";
import { privateRoutes } from "../private-registry.generated";
import { App } from "./app";

const email = "owner@example.test";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

describe("public module contributions", () => {
  it.each([
    ["/tasks", "tasks"],
    ["/workspaces", "workspaces"],
    ["/sprints", "sprints"],
    ["/sprints/plan", "plan"],
    ["/insights", "insights"],
  ] as const)("renders %s inside the shared App shell", async (path, menuKey) => {
    const route = privateRoutes.find((item) => item.path === path);
    expect(route?.load).toBeTypeOf("function");
    const url = `/@${email}${path}`;
    window.history.replaceState(null, "", url);
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url = new URL(String(input), window.location.origin);
        const json = url.pathname === "/api/auth/me"
          ? { user: { id: "owner", email } }
          : url.pathname.endsWith("/api/workspaces")
            ? { workspaces: [] }
            : {};
        return {
          ok: true,
          status: 200,
          json: async () => json,
        };
      }),
    );

    render(
      <App
        initial={{
          path: url,
          user: { id: "owner", email },
          menu: [
            { key: "dashboard", href: "/app", labelKey: "app.menu.dashboard" },
            { key: menuKey, href: path, labelKey: `app.menu.${menuKey}` },
          ],
        }}
      />,
    );

    await waitFor(() => {
      expect(document.querySelectorAll("[data-app-shell-main]")).toHaveLength(1);
    });
    expect(await screen.findByRole("navigation", { name: "Navigasi aplikasi" })).toBeTruthy();
    expect(await screen.findByRole("region", { name: t(`${menuKey}.manual.title`) })).toBeTruthy();

    if (path === "/tasks") {
      expect(await screen.findByRole("tablist", { name: t("tasks.views") })).toBeTruthy();
    } else if (path === "/workspaces") {
      expect((await screen.findAllByRole("heading", { name: t("workspaces.list") })).length).toBeGreaterThan(0);
    } else if (path === "/sprints") {
      expect(await screen.findByRole("button", { name: t("sprints.create") })).toBeTruthy();
    } else if (path === "/sprints/plan") {
      expect(await screen.findByText(t("plan.empty"))).toBeTruthy();
    } else {
      expect(await screen.findByRole("group", { name: t("insights.period.label") })).toBeTruthy();
    }

    expect(document.querySelectorAll("[data-app-shell-main]")).toHaveLength(1);
  });
});

const privateModuleCases = ([
  ["/admin/billing", "admin", "admin.manual.title"],
  ["/usage", "usage", "usage.manual.title"],
] as const).filter(([path]) =>
  privateRoutes.some((route) => route.path === path),
);

describe.skipIf(privateModuleCases.length === 0)("private module contributions", () => {
  it.each(privateModuleCases)("renders %s inside the shared App shell", async (path, menuKey, manualKey) => {
    const route = privateRoutes.find((item) => item.path === path);
    expect(route?.load).toBeTypeOf("function");
    window.history.replaceState(
      null,
      "",
      menuKey === "usage" ? `/@${email}${path}` : path,
    );
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url = new URL(String(input), window.location.origin);
        if (url.pathname === "/api/auth/me") {
          return {
            ok: true,
            status: 200,
            json: async () => ({ user: { id: "owner", email } }),
          };
        }
        if (url.pathname === "/api/admin/billing/initial-grant") {
          return {
            ok: true,
            status: 200,
            json: async () => ({ amount: 100 }),
          };
        }
        if (url.pathname === `/${email}/api/usage`) {
          return {
            ok: true,
            status: 200,
            json: async () => ({
              balance: { remaining_tokens: 10, total_granted: 10, total_charged: 0 },
              workspaces: [],
            }),
          };
        }
        throw new Error(`unexpected private module request: ${url.pathname}`);
      }),
    );

    render(
      <App
        initial={{
          path: window.location.pathname,
          user: { id: "owner", email },
          menu: [
            { key: "dashboard", href: "/app", labelKey: "app.menu.dashboard" },
            { key: menuKey, href: path, labelKey: `app.menu.${menuKey}` },
          ],
        }}
      />,
    );

    await waitFor(() => {
      expect(document.querySelectorAll("[data-app-shell-main]")).toHaveLength(1);
    });
    expect(await screen.findByRole("navigation", { name: "Navigasi aplikasi" })).toBeTruthy();
    expect(await screen.findByRole("region", { name: t(manualKey) })).toBeTruthy();
    expect(document.querySelectorAll("[data-app-shell-main]")).toHaveLength(1);
  });
});
