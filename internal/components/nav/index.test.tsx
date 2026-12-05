import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { SiteNav } from "./index";

const ITEMS = [
  { key: "dashboard", href: "/app", labelKey: "app.menu.dashboard" },
  { key: "auth", href: "/auth", labelKey: "app.menu.auth" },
  { key: "tasks", href: "/tasks", labelKey: "app.menu.tasks" },
];

afterEach(cleanup);

describe("SiteNav", () => {
  it("setiap item menu menampilkan ikon SVG yang relevan", () => {
    render(<SiteNav items={ITEMS} path="/app" />);
    const nav = screen.getByRole("navigation", { name: "Navigasi aplikasi" });
    const links = within(nav).getAllByRole("link");

    expect(links).toHaveLength(ITEMS.length);
    for (const link of links) {
      const svg = link.querySelector("svg");
      expect(svg).toBeTruthy();
      expect(svg?.getAttribute("aria-hidden")).toBe("true");
      expect(svg?.getAttribute("stroke")).toBe("currentColor");
    }
  });

  it("ikon tiap modul berbeda, bukan ikon generik yang sama", () => {
    const { container } = render(<SiteNav items={ITEMS} path="/app" />);
    const drawings = Array.from(container.querySelectorAll("a svg")).map(
      (svg) => svg.innerHTML,
    );
    expect(new Set(drawings).size).toBe(ITEMS.length);
  });

  it("modul baru tanpa ikon khusus memakai ikon cadangan", () => {
    render(
      <SiteNav
        items={[{ key: "reports", href: "/reports", labelKey: "app.menu.reports" }]}
        path="/reports"
      />,
    );
    const link = screen.getByRole("link");
    expect(link.querySelector("svg")).toBeTruthy();
  });
});
