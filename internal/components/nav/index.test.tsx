import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { menuWithUsername, SiteNav } from "./index";
import { t } from "../../modules/index/view/i18n";

const ITEMS = [
  { key: "dashboard", href: "/app", labelKey: "app.menu.dashboard" },
  { key: "auth", href: "/auth", labelKey: "app.menu.auth" },
  { key: "tasks", href: "/tasks", labelKey: "app.menu.tasks" },
  { key: "workspaces", href: "/workspaces", labelKey: "app.menu.workspaces" },
  { key: "sprints", href: "/sprints", labelKey: "app.menu.sprints" },
  { key: "plan", href: "/plan", labelKey: "app.menu.plan" },
  { key: "docs", href: "/docs", labelKey: "app.menu.docs" },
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
  it("memakai username pada menu kecuali docs", () => {
    const menu = menuWithUsername(
      [
        { key: "dashboard", href: "/app", labelKey: "app.menu.dashboard" },
        { key: "tasks", href: "/tasks?view=board", labelKey: "app.menu.tasks" },
        { key: "docs", href: "/docs", labelKey: "app.menu.docs" },
      ],
      "owner@example.com",
    ) ?? [];

    expect(menu.map((item) => item.href)).toEqual([
      "/owner@example.com/app",
      "/owner@example.com/tasks?view=board",
      "/docs",
    ]);
  });

  it("tidak menggandakan namespace pada href yang sudah dinamis", () => {
    const menu = menuWithUsername(
      [
        {
          key: "tasks",
          href: "/owner@example.com/tasks?view=board",
          labelKey: "app.menu.tasks",
          children: [
            {
              key: "tasks-board",
              href: "/owner@example.com/tasks?view=board",
              labelKey: "tasks.view.board",
            },
          ],
        },
      ],
      "owner@example.com",
    ) ?? [];

    expect(menu.at(0)?.href).toBe("/owner@example.com/tasks?view=board");
    expect(menu.at(0)?.children?.map((child) => child.href)).toEqual([
      "/owner@example.com/tasks?view=board",
    ]);
  });

  it("mengubah Dashboard menjadi base URL pengguna", () => {
    const menu = menuWithUsername(
      [{ key: "dashboard", href: "/app", labelKey: "app.menu.dashboard" }],
      "root@gatralaya.com",
    ) ?? [];

    expect(menu.map((item) => item.href)).toEqual([
      "/root@gatralaya.com/app",
    ]);
  });

  it("setiap item menu menampilkan ikon SVG yang relevan", () => {
    render(<SiteNav items={ITEMS} path="/app" />);
    const nav = screen.getByRole("navigation", { name: "Navigasi aplikasi" });
    const links = within(nav).getAllByRole("link");

    expect(links).toHaveLength(ITEMS.length);
    for (const link of links) {
      const svg = link.querySelector("svg");
      expect(svg).toBeTruthy();
      expect(svg?.getAttribute("aria-hidden")).toBe("true");
      expect(
        svg?.getAttribute("fill") === "currentColor" ||
          svg?.getAttribute("stroke") === "currentColor",
      ).toBe(true);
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
