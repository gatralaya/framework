import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { menuWithUsername, SiteNav } from "./index";
import { t } from "../../modules/app/view/i18n";

const ITEMS = [
  { key: "dashboard", href: "/app", labelKey: "app.menu.dashboard" },
  { key: "admin", href: "/admin/billing", labelKey: "admin.nav" },
  { key: "usage", href: "/usage", labelKey: "usage.nav" },
  { key: "auth", href: "/auth", labelKey: "app.menu.auth" },
  { key: "tasks", href: "/tasks", labelKey: "app.menu.tasks" },
  { key: "workspaces", href: "/workspaces", labelKey: "app.menu.workspaces" },
  { key: "sprints", href: "/sprints", labelKey: "app.menu.sprints" },
  { key: "plan", href: "/sprints/plan", labelKey: "app.menu.plan" },
  { key: "insights", href: "/insights", labelKey: "app.menu.insights" },
  { key: "docs", href: "/docs", labelKey: "app.menu.docs" },
];

const TASK_ITEMS = [
  ...ITEMS.slice(0, 2),
  {
    key: "tasks",
    href: "/tasks",
    labelKey: "app.menu.tasks",
    expandLabelKey: "tasks.menu.expand",
    collapseLabelKey: "tasks.menu.collapse",
    children: [
      { key: "tasks-board", href: "/tasks?view=board", labelKey: "tasks.view.board" },
      { key: "tasks-archive", href: "/tasks?view=archive", labelKey: "tasks.view.archive" },
      { key: "sprints", href: "/sprints", labelKey: "app.menu.sprints" },
      { key: "plan", href: "/sprints/plan", labelKey: "app.menu.plan" },
      { key: "insights", href: "/insights", labelKey: "app.menu.insights" },
    ],
  },
];

const INSIGHTS_CHART_ITEMS = [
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

afterEach(() => {
  cleanup();
  sessionStorage.clear();
  vi.unstubAllGlobals();
});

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

  it("membiarkan halaman Admin tetap pada root route", () => {
    const menu = menuWithUsername(
      [{ key: "admin", href: "/admin/billing", labelKey: "admin.nav" }],
      "root@gatralaya.com",
    ) ?? [];

    expect(menu.map((item) => item.href)).toEqual(["/admin/billing"]);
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

  it("pins atEnd items to a separate bottom navigation section", () => {
    render(
      <SiteNav
        items={[
          { key: "dashboard", href: "/app", labelKey: "app.menu.dashboard" },
          { key: "workspaces", href: "/workspaces", labelKey: "app.menu.workspaces" },
          { key: "usage", href: "/usage", labelKey: "usage.nav", atEnd: true },
          { key: "admin", href: "/admin/billing", labelKey: "admin.nav", atEnd: true },
        ]}
      />,
    );
    const nav = screen.getByRole("navigation", { name: "Navigasi aplikasi" });
    const sections = nav.querySelectorAll(":scope > div");

    expect(sections).toHaveLength(2);
    expect(
      Array.from(sections[0]?.querySelectorAll("a") ?? []).map((link) =>
        link.getAttribute("href"),
      ),
    ).toEqual(["/app", "/workspaces"]);
    expect(
      Array.from(sections[1]?.querySelectorAll("a") ?? []).map((link) =>
        link.getAttribute("href"),
      ),
    ).toEqual(["/usage", "/admin/billing"]);
    expect(sections[1]?.className).toContain("shrink-0");
    expect(sections[1]?.className).not.toContain("border-t");
  });

  it("shows the disabled display name placeholder after pinned menu items", async () => {
    const username = "root@gatralaya.com";
    render(
      <SiteNav
        username={username}
        items={[
          { key: "dashboard", href: "/app", labelKey: "app.menu.dashboard" },
          { key: "usage", href: "/usage", labelKey: "usage.nav", atEnd: true },
          {
            key: "admin",
            href: "/admin/billing",
            labelKey: "admin.nav",
            atEnd: true,
          },
        ]}
      />,
    );
    await act(async () => {
      await Promise.resolve();
    });

    const nav = screen.getByRole("navigation", { name: "Navigasi aplikasi" });
    const sections = nav.querySelectorAll(":scope > div");
    const pinnedSection = sections[1];
    expect(
      Array.from(pinnedSection?.querySelectorAll("a") ?? []).map((link) =>
        link.getAttribute("href"),
      ),
    ).toEqual(["/root@gatralaya.com/usage", "/admin/billing"]);

    const userPlaceholder = within(nav).getByRole("button", {
      name: `${username} (${t("app.nav.settings_coming_soon")})`,
    });
    expect(userPlaceholder.hasAttribute("disabled")).toBe(true);
    expect(userPlaceholder.textContent).toBe("R");
    expect(userPlaceholder.style.width).toBe("16px");
    expect(userPlaceholder.style.height).toBe("16px");
    expect(userPlaceholder.parentElement?.parentElement).toBe(pinnedSection);
    expect(userPlaceholder.nextElementSibling?.textContent).toBe(username);
  });

  it("menampilkan display name pada baris akun, bukan username", () => {
    const username = "owner@example.test";
    const displayName = "Owner Gatra";
    render(
      <SiteNav
        items={[]}
        username={username}
        displayName={displayName}
        onUserMenuClick={vi.fn()}
      />,
    );

    const accountButton = screen.getByRole("button", {
      name: `${displayName} (${t("app.nav.settings")})`,
    });
    expect(accountButton.textContent).toContain(displayName);
    expect(accountButton.textContent).not.toContain(username);
    expect(accountButton.querySelector('[aria-hidden="true"]')?.textContent).toBe(
      "O",
    );
    expect(
      screen.queryByRole("button", {
        name: `${username} (${t("app.nav.settings")})`,
      }),
    ).toBeNull();
  });

  it("memakai display name pada placeholder akun yang dinonaktifkan", () => {
    const username = "owner@example.test";
    const displayName = "Owner Gatra";
    render(<SiteNav items={[]} username={username} displayName={displayName} />);

    const account = screen.getByRole("group", {
      name: `${displayName} (${t("app.nav.settings_coming_soon")})`,
    });
    expect(account.textContent).toContain(displayName);
    expect(account.textContent).not.toContain(username);
    expect(
      screen.queryByRole("group", {
        name: `${username} (${t("app.nav.settings_coming_soon")})`,
      }),
    ).toBeNull();
  });

  it("shows a settings SVG at the end of the account row", () => {
    const onUserMenuClick = vi.fn();
    render(
      <SiteNav
        items={[]}
        username="owner@example.test"
        onUserMenuClick={onUserMenuClick}
      />,
    );

    const accountButton = screen.getByRole("button", {
      name: `owner@example.test (${t("app.nav.settings")})`,
    });
    const settingsIcon = accountButton.querySelector("svg");

    expect(settingsIcon).toBeTruthy();
    expect(settingsIcon?.getAttribute("aria-hidden")).toBe("true");
    expect(settingsIcon?.getAttribute("class")).toContain("ml-auto");
    fireEvent.click(accountButton);
    expect(onUserMenuClick).toHaveBeenCalledOnce();
  });

  it("hides the settings icon when the navigation is collapsed", async () => {
    render(
      <SiteNav
        items={[]}
        username="owner@example.test"
        onUserMenuClick={vi.fn()}
        iconOnly
      />,
    );
    await act(async () => {
      await Promise.resolve();
    });

    const accountButton = screen.getByRole("button", {
      name: `owner@example.test (${t("app.nav.settings")})`,
    });

    expect(accountButton.querySelector("svg")).toBeNull();
    expect(accountButton.firstElementChild?.textContent).toBe("O");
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

  it("menggabungkan Board dan List di sidebar, tetapi tetap menandai grup Tasks aktif", () => {
    render(<SiteNav items={TASK_ITEMS} path="/tasks?view=list" />);
    const parent = screen.getByRole("button", { name: t("tasks.menu.collapse") });
    expect(parent.getAttribute("aria-expanded")).toBe("true");
    expect(parent.className).toContain("bg-gradient-to-r");
    expect(screen.queryByRole("link", { name: t("tasks.view.list") })).toBeNull();
    const boardSubmenu = screen.getByRole("link", {
      name: t("tasks.view.board"),
    });
    expect(boardSubmenu.getAttribute("aria-current")).toBeNull();
  });

  it("melipat grup tugas yang tidak aktif secara default", () => {
    render(<SiteNav items={TASK_ITEMS} path="/app" />);

    const parent = screen.getByRole("button", { name: t("tasks.menu.expand") });
    expect(parent.getAttribute("aria-expanded")).toBe("false");
    expect(parent.querySelector(".tabler-icon-chevron-right")).toBeTruthy();
    fireEvent.click(parent);
    expect(parent.getAttribute("aria-expanded")).toBe("true");
    for (const key of ["sprints", "plan", "insights"]) {
      expect(
        screen.getByRole("link", { name: t(`app.menu.${key}`) }),
      ).toBeTruthy();
    }
  });

  it("renders the ordered Insights links and marks the canonical chart route active", () => {
    const username = "owner@example.test";
    render(
      <SiteNav
        items={INSIGHTS_CHART_ITEMS}
        path={`/${username}/insights/sprints/burndown`}
        username={username}
      />,
    );

    const insights = screen.getByRole("button", { name: t("app.menu.insights") });
    expect(insights.getAttribute("aria-expanded")).toBe("true");
    expect(insights.className).not.toContain("bg-gradient-to-r");
    expect(insights.className).not.toContain("shadow-md");
    expect(insights.querySelector(".bg-sky-500")).toBeTruthy();
    const submenu = document.getElementById(insights.getAttribute("aria-controls") ?? "");
    expect(submenu?.hidden).toBe(false);
    const childRows = Array.from(submenu?.children ?? []);
    const childDot = childRows[0]?.querySelector("a > span[aria-hidden='true']");
    expect(childDot?.className).toContain("-left-[15px]");
    expect(childRows[0]?.querySelector(":scope > span[aria-hidden='true']")).toBeNull();
    const parentConnector = submenu?.querySelector(":scope > span[aria-hidden='true']");
    expect(parentConnector?.className).toContain("-left-1");
    expect(parentConnector?.className).toContain("top-0");
    expect(parentConnector?.className).toContain("bottom-5");
    const overview = screen.getByRole("link", { name: t("app.menu.overview") });
    expect(overview.getAttribute("href")).toBe(`/${username}/insights`);
    const chart = screen.getByRole("link", { name: t("app.menu.burndown-burnup") });
    expect(screen.getAllByRole("link", { name: t("app.menu.burndown-burnup") })).toHaveLength(1);
    expect(
      within(insights.parentElement as HTMLElement).getAllByRole("link").map((link) =>
        link.textContent,
      ),
    ).toEqual([
      t("app.menu.overview"),
      t("app.menu.burndown-burnup"),
      t("app.menu.velocity"),
    ]);
    expect(chart.getAttribute("href")).toBe(
      `/${username}/insights/sprints/burndown`,
    );
    expect(chart.getAttribute("aria-current")).toBe("page");
    const overviewDot = overview.querySelector(
      ":scope > span[aria-hidden='true']",
    );
    const chartDot = chart.querySelector(":scope > span[aria-hidden='true']");
    expect(overview.getAttribute("aria-current")).toBeNull();
    expect(overviewDot?.className).toContain("bg-slate-300");
    expect(overviewDot?.className).not.toContain("bg-sky-500");
    expect(chartDot?.className).toContain("bg-sky-500");
  });

  it.each([
    ["/insights", "app.menu.overview"],
    ["/insights/sprints/burndown", "app.menu.burndown-burnup"],
    ["/insights/velocity", "app.menu.velocity"],
  ])("expands Insights when opening %s directly", (path, activeLabelKey) => {
    const username = "owner@example.test";
    render(
      <SiteNav
        items={INSIGHTS_CHART_ITEMS}
        path={`/${username}${path}`}
        username={username}
      />,
    );

    const insights = screen.getByRole("button", { name: t("app.menu.insights") });
    expect(insights.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByRole("link", { name: t(activeLabelKey) }).getAttribute("aria-current")).toBe("page");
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
    const parent = screen.getByRole("button", { name: t("tasks.menu.expand") });
    fireEvent.click(parent);
    expect(parent.getAttribute("aria-expanded")).toBe("true");
    fireEvent.click(screen.getByRole("link", { name: t("tasks.view.board") }));
    expect(onNavigate).toHaveBeenCalledWith("/tasks?view=board");
  });

  it("menampilkan item Usage owner setelah endpoint visibilitas mengizinkan", async () => {
    const fetchMock = vi.fn(async () => ({ ok: true }));
    vi.stubGlobal("fetch", fetchMock);
    render(
      <SiteNav
        items={[
          { key: "usage", href: "/usage", labelKey: "usage.nav", visibilityEndpoint: "/api/usage" },
        ]}
        username="owner@example.test"
      />,
    );

    expect(await screen.findByRole("link", { name: t("usage.nav") })).toBeTruthy();
    expect(fetchMock).toHaveBeenCalledWith(
      "/owner@example.test/api/usage",
      expect.objectContaining({ method: "GET", credentials: "include" }),
    );
  });

  it.each([
    ["forbidden", async () => ({ ok: false })],
    ["failed", async () => {
      throw new Error("visibility request failed");
    }],
  ])("menyembunyikan item Usage saat pemeriksaan endpoint %s", async (_result, response) => {
    const fetchMock = vi.fn(response);
    vi.stubGlobal("fetch", fetchMock);
    render(
      <SiteNav
        items={[
          { key: "usage", href: "/usage", labelKey: "usage.nav", visibilityEndpoint: "/api/usage" },
        ]}
        username="member@example.test"
      />,
    );

    await waitFor(() => expect(fetchMock).toHaveBeenCalled());
    expect(screen.queryByRole("link", { name: t("usage.nav") })).toBeNull();
  });

  it("uses a recent visibility result immediately while refreshing the menu", async () => {
    const item = {
      key: "usage",
      href: "/usage",
      labelKey: "usage.nav",
      visibilityEndpoint: "/api/usage",
    };
    vi.stubGlobal("fetch", vi.fn(async () => ({ ok: true })));
    const firstPage = render(<SiteNav items={[item]} username="owner@example.test" />);
    expect(await screen.findByRole("link", { name: t("usage.nav") })).toBeTruthy();
    firstPage.unmount();

    let resolveRefresh!: (response: { ok: boolean }) => void;
    const refresh = vi.fn(
      () =>
        new Promise<{ ok: boolean }>((resolve) => {
          resolveRefresh = resolve;
        }),
    );
    vi.stubGlobal("fetch", refresh);
    render(<SiteNav items={[item]} username="owner@example.test" />);

    expect(screen.getByRole("link", { name: t("usage.nav") })).toBeTruthy();
    expect(refresh).toHaveBeenCalled();

    resolveRefresh({ ok: false });
    await waitFor(() =>
      expect(screen.queryByRole("link", { name: t("usage.nav") })).toBeNull(),
    );
  });
});
