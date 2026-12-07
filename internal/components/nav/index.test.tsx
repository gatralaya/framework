import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { SiteNav } from "./index";
import { t } from "../../modules/index/view/i18n";

const ITEMS = [
  { key: "dashboard", href: "/app", labelKey: "app.menu.dashboard" },
  { key: "auth", href: "/auth", labelKey: "app.menu.auth" },
  { key: "tasks", href: "/tasks", labelKey: "app.menu.tasks" },
];

const TASK_ITEMS = [
  ...ITEMS.slice(0, 2),
  {
    key: "tasks",
    href: "/tasks?view=board",
    labelKey: "app.menu.tasks",
    expandLabelKey: "tasks.menu.expand",
    collapseLabelKey: "tasks.menu.collapse",
    children: [
      { key: "tasks-board", href: "/tasks?view=board", labelKey: "tasks.view.board" },
      { key: "tasks-list", href: "/tasks?view=list", labelKey: "tasks.view.list" },
      { key: "tasks-archive", href: "/tasks?view=archive", labelKey: "tasks.view.archive" },
    ],
  },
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

  it("membuka submenu dan menandai anak sesuai view aktif di URL", () => {
    render(<SiteNav items={TASK_ITEMS} path="/tasks?view=list" />);
    const parent = screen.getByRole("button", { name: t("tasks.menu.collapse") });
    expect(parent.getAttribute("aria-expanded")).toBe("true");
    const activeSubmenu = screen.getByRole("link", {
      name: t("tasks.view.list"),
    });
    const inactiveSubmenu = screen.getByRole("link", {
      name: t("tasks.view.board"),
    });
    expect(activeSubmenu.getAttribute("aria-current")).toBe("page");
    expect(activeSubmenu.className).not.toContain("bg-gradient");
    expect(
      activeSubmenu.querySelector('[aria-hidden="true"]')?.className,
    ).toContain("bg-sky-500");
    expect(
      inactiveSubmenu.querySelector('[aria-hidden="true"]')?.className,
    ).toContain("bg-slate-300");
  });

  it("menghasilkan id submenu unik untuk setiap instance navigasi", () => {
    render(
      <>
        <SiteNav items={TASK_ITEMS} path="/tasks?view=list" />
        <SiteNav items={TASK_ITEMS} path="/tasks?view=list" />
      </>,
    );
    const submenuButtons = screen.getAllByRole("button", {
      name: t("tasks.menu.collapse"),
    });
    const submenuIDs = submenuButtons.map((button) =>
      button.getAttribute("aria-controls"),
    );

    expect(new Set(submenuIDs).size).toBe(2);
  });

  it("mengirim navigasi submenu ke host SPA", () => {
    const onNavigate = vi.fn();
    render(<SiteNav items={TASK_ITEMS} path="/app" onNavigate={onNavigate} />);
    fireEvent.click(screen.getByRole("button", { name: t("tasks.menu.expand") }));
    fireEvent.click(screen.getByRole("link", { name: t("tasks.view.list") }));
    expect(onNavigate).toHaveBeenCalledWith("/tasks?view=list");
  });
});
