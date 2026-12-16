import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("../private-registry.generated", async () => {
  const React = await import("react");
  const Page = ({
    pathname,
    search,
    hash,
    navigate,
  }: {
    pathname: string;
    search: string;
    hash: string;
    navigate: (href: string) => void;
  }) => {
    const [draft, setDraft] = React.useState("");
    return React.createElement(
      "div",
      {
        "data-testid": "module-page",
        "data-pathname": pathname,
        "data-search": search,
        "data-hash": hash,
      },
      React.createElement("input", {
        "aria-label": "Draft",
        value: draft,
        onChange: (event: React.ChangeEvent<HTMLInputElement>) => setDraft(event.target.value),
      }),
      React.createElement(
        "button",
        { type: "button", onClick: () => navigate("/alice@example.test/planning?mode=week#sprint") },
        "Open planning",
      ),
    );
  };
  const load = async () => ({ default: Page });

  return {
    privateRoutes: [
      { path: "/reports", mount: "user", menuKey: "tasks", load },
      { path: "/planning", mount: "user", menuKey: "tasks", load },
    ],
  };
});

import { App } from "./app";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

describe("App module contributions", () => {
  it("loads contributed routes with URL state and restores it through browser history", async () => {
    window.history.replaceState(
      null,
      "",
      "/alice@example.test/reports?period=month#summary",
    );
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => ({
        ok: true,
        status: 200,
        json: async () => ({ user: { id: "alice", email: "alice@example.test" } }),
      })),
    );

    render(
      <App
        initial={{
          path: "/alice@example.test/reports?period=month#summary",
          menu: [{ key: "dashboard", href: "/app", labelKey: "app.menu.dashboard" }],
        }}
      />,
    );

    const report = await screen.findByTestId("module-page");
    expect(report.dataset.pathname).toBe("/alice@example.test/reports");
    expect(report.dataset.search).toBe("?period=month");
    expect(report.dataset.hash).toBe("#summary");

    fireEvent.change(screen.getByRole("textbox", { name: "Draft" }), {
      target: { value: "unsaved draft" },
    });
    window.history.pushState(null, "", "/alice@example.test/reports?period=week#summary");
    fireEvent.popState(window);
    await waitFor(() =>
      expect(screen.getByTestId("module-page").dataset.search).toBe("?period=week"),
    );
    expect((screen.getByRole("textbox", { name: "Draft" }) as HTMLInputElement).value).toBe(
      "unsaved draft",
    );

    window.location.hash = "#details";
    await waitFor(() =>
      expect(screen.getByTestId("module-page").dataset.hash).toBe("#details"),
    );
    expect((screen.getByRole("textbox", { name: "Draft" }) as HTMLInputElement).value).toBe(
      "unsaved draft",
    );

    fireEvent.click(screen.getByRole("button", { name: "Open planning" }));
    await waitFor(() => {
      expect(window.location.pathname).toBe("/alice@example.test/planning");
      expect(window.location.search).toBe("?mode=week");
      expect(window.location.hash).toBe("#sprint");
    });

    await waitFor(() =>
      expect(screen.getByTestId("module-page").dataset.pathname).toBe(
        "/alice@example.test/planning",
      ),
    );
    window.history.back();
    await waitFor(() =>
      expect(screen.getByTestId("module-page").dataset.pathname).toBe(
        "/alice@example.test/reports",
      ),
    );
    window.history.forward();
    await waitFor(() =>
      expect(screen.getByTestId("module-page").dataset.pathname).toBe(
        "/alice@example.test/planning",
      ),
    );
  });
});
