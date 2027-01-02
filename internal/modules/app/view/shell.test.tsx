import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { AppShell, LangSwitch, PageTitle, SiteShell, ThemeSwitch } from "./shell";
import { t } from "./i18n";
import { SiteNav } from "../../../components/nav";

const showModalDescriptor = Object.getOwnPropertyDescriptor(
  HTMLDialogElement.prototype,
  "showModal",
);
const closeDescriptor = Object.getOwnPropertyDescriptor(
  HTMLDialogElement.prototype,
  "close",
);

describe("PageTitle", () => {
  it("renders the page title without a workspace prefix", () => {
    const { container } = render(<PageTitle>Dashboard</PageTitle>);

    expect(screen.getByRole("heading", { name: "Dashboard" }).tagName).toBe("H1");
    expect(container.textContent).toBe("Dashboard");
  });
});

beforeEach(() => {
  Object.defineProperty(HTMLDialogElement.prototype, "showModal", {
    configurable: true,
    value(this: HTMLDialogElement) {
      this.setAttribute("open", "");
    },
  });
  Object.defineProperty(HTMLDialogElement.prototype, "close", {
    configurable: true,
    value(this: HTMLDialogElement) {
      this.removeAttribute("open");
      this.dispatchEvent(new Event("close"));
    },
  });
});

afterEach(() => {
  cleanup();
  if (showModalDescriptor) {
    Object.defineProperty(HTMLDialogElement.prototype, "showModal", showModalDescriptor);
  } else {
    Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
  }
  if (closeDescriptor) {
    Object.defineProperty(HTMLDialogElement.prototype, "close", closeDescriptor);
  } else {
    Reflect.deleteProperty(HTMLDialogElement.prototype, "close");
  }
  document.documentElement.classList.remove("dark");
  document.cookie = "gatra_theme=;path=/;max-age=0";
});

describe("AppShell mobile navigation", () => {
  it("uses equal vertical and horizontal padding in the main panel", () => {
    render(
      <AppShell title="Dashboard" nav={null} rightHeader={null}>
        <p>Dashboard content</p>
      </AppShell>,
    );

    const main = screen.getByRole("main");
    expect(main.className).toContain("px-6");
    expect(main.className).toContain("py-6");
    expect(main.className).not.toContain("py-10");
  });

  it("places the hamburger before the brand on mobile", () => {
    render(
      <AppShell
        title="Dashboard"
        nav={null}
        rightHeader={null}
      >
        <p>Dashboard content</p>
      </AppShell>,
    );

    const trigger = screen.getByRole("button", { name: t("app.nav.open") });
    const brand = screen.getAllByRole("link", { name: "Gatra Framework" })[0];
    if (!brand) throw new Error("brand link not found");
    expect(trigger.compareDocumentPosition(brand)).toBe(
      Node.DOCUMENT_POSITION_FOLLOWING,
    );
  });

  it("keeps the mobile header above the desktop header stacking layer", () => {
    render(
      <AppShell
        title="Dashboard"
        nav={null}
        rightHeader={null}
      >
        <p>Dashboard content</p>
      </AppShell>,
    );

    const trigger = screen.getByRole("button", { name: t("app.nav.open") });
    expect(trigger.closest("header")?.className).toContain("z-[60]");
  });

  it("places mobile context actions beside the page title", () => {
    render(
      <AppShell
        title="Dashboard"
        nav={null}
        rightHeader={<span data-testid="env">development</span>}
        mobileActions={<span data-testid="avatar">Avatar</span>}
      >
        <p>Dashboard content</p>
      </AppShell>,
    );

    const env = screen.getAllByTestId("env")[0];
    const avatar = screen.getAllByTestId("avatar")[0];
    if (!env || !avatar) throw new Error("mobile header controls not found");
    expect(env.parentElement?.parentElement?.className).toContain("justify-between");
    expect(avatar.closest("header")?.className).toContain("z-[60]");
  });

  it("opens a native dialog from the hamburger and closes after navigation", async () => {
    const onNavigate = vi.fn();
    render(
      <AppShell
        title="Tasks"
        nav={
          <nav aria-label="Navigasi aplikasi">
            <a
              href="/tasks"
              onClick={(event) => {
                event.preventDefault();
                onNavigate();
              }}
            >
              Tasks
            </a>
          </nav>
        }
        rightHeader={null}
      >
        <p>Task content</p>
      </AppShell>,
    );

    const trigger = screen.getByRole("button", { name: t("app.nav.open") });
    fireEvent.click(trigger);
    const dialog = await screen.findByRole("dialog", {
      name: t("app.nav.title"),
    });

    expect(dialog.tagName).toBe("DIALOG");
    expect(trigger.getAttribute("aria-expanded")).toBe("true");
    fireEvent.click(within(dialog).getByRole("link", { name: "Tasks" }));

    expect(onNavigate).toHaveBeenCalledOnce();
    await waitFor(() =>
      expect((dialog as HTMLDialogElement).open).toBe(false),
    );
    expect(trigger.getAttribute("aria-expanded")).toBe("false");
  });

  it("opens account settings from the user row in the mobile navigation", async () => {
    const email = "owner@example.test";
    render(
      <AppShell
        title="Tasks"
        nav={<SiteNav items={[]} username={email} />}
        rightHeader={null}
        showHeaderPreferencesControls={false}
        showControlPanelPreferencesControls={false}
      >
        <p>Task content</p>
      </AppShell>,
    );

    fireEvent.click(screen.getByRole("button", { name: t("app.nav.open") }));
    const navigationDialog = await screen.findByRole("dialog", {
      name: t("app.nav.title"),
    });
    fireEvent.click(
      within(navigationDialog).getByRole("button", {
        name: `${email} (${t("app.nav.settings")})`,
      }),
    );

    const settingsDialog = await screen.findByRole("dialog", {
      name: t("app.nav.settings"),
    });
    expect(
      within(settingsDialog).getByRole("heading", { name: t("app.settings.account") }),
    ).toBeTruthy();
    await waitFor(() =>
      expect((navigationDialog as HTMLDialogElement).open).toBe(false),
    );
  });
});

describe("AppShell account settings", () => {
  it("keeps account and preference controls in the full-main settings dialog", async () => {
    const email = "owner@example.test";
    render(
      <AppShell
        title="Tasks"
        nav={<SiteNav items={[]} username={email} />}
        rightHeader={null}
        showHeaderPreferencesControls={false}
        showControlPanelPreferencesControls={false}
      >
        <p>Task content</p>
      </AppShell>,
    );

    const controlPanel = screen.getByRole("complementary", {
      name: "Kontrol aplikasi",
    });
    expect(
      within(controlPanel).queryByRole("group", {
        name: "Bahasa / Language",
      }),
    ).toBeNull();

    fireEvent.click(
      screen.getByRole("button", {
        name: `${email} (${t("app.nav.settings")})`,
      }),
    );
    const dialog = await screen.findByRole("dialog", {
      name: t("app.nav.settings"),
    });

    expect(dialog.className).toContain("sm:h-[calc(100dvh-3rem)]");
    expect(within(dialog).getByText(email)).toBeTruthy();

    const accountCard = within(dialog).getByText(email).closest(".card");

    const nameField = within(dialog).getByPlaceholderText(
      t("auth.onboarding.name_sub"),
    );
    const saveButton = within(dialog).getByRole("button", {
      name: t("auth.onboarding.name_save"),
    });
    const logoutButton = within(dialog).getByRole("button", {
      name: t("auth.card.logout"),
    });
    for (const element of [nameField, saveButton, logoutButton]) {
      expect(element.className).toContain("border-slate-200");
      expect(element.className).toContain("dark:border-slate-800");
    }

    fireEvent.click(
      within(dialog).getByRole("button", { name: t("app.settings.preferences") }),
    );

    const preferenceCard = within(dialog)
      .getByRole("group", { name: "Bahasa / Language" })
      .closest(".card");
    expect(accountCard).toBeTruthy();
    expect(preferenceCard).toBeTruthy();
    expect((accountCard as HTMLElement).style.borderRadius).toBe("4px");
    expect((preferenceCard as HTMLElement).style.borderRadius).toBe("4px");

    expect(
      within(dialog).getByRole("group", { name: "Bahasa / Language" }),
    ).toBeTruthy();
    expect(
      within(dialog).getByRole("button", { name: t("common.theme.dark") }),
    ).toBeTruthy();
    expect(
      within(dialog).getByRole("button", { name: t("auth.card.logout") }),
    ).toBeTruthy();

    fireEvent.click(
      within(dialog).getByRole("button", {
        name: t("app.nav.close_settings"),
      }),
    );
      await waitFor(() =>
        expect((dialog as HTMLDialogElement).open).toBe(false),
      );
  });
});

describe("AppShell onboarding display name modal", () => {
  it("tidak menampilkan modal onboarding nama tampilan bila tidak ada display name", () => {
    render(
      <AppShell
        title="Dashboard"
        nav={
          <SiteNav
            items={[{ key: "dashboard", href: "/app", labelKey: "app.menu.dashboard" }]}
            username="joni@example.com"
            displayName=""
          />
        }
        rightHeader={null}
      >
        <p>Dashboard content</p>
      </AppShell>,
    );

    const onboardingModal = screen.queryByRole("dialog", {
      name: t("auth.onboarding.name_title"),
    });
    expect(onboardingModal).toBeNull();

    const saveButton = screen.queryByRole("button", {
      name: t("auth.onboarding.name_save"),
    });
    expect(saveButton).toBeNull();
  });
});

describe("AppShell sidebar toggle", () => {
  it("collapses both desktop sidebars while keeping the left navigation accessible", () => {
    render(
      <AppShell
        title="Dashboard"
        nav={<SiteNav items={[{ key: "dashboard", href: "/app", labelKey: "app.menu.dashboard" }]} />}
        rightHeader={null}
      >
        <p>Dashboard content</p>
      </AppShell>,
    );

    const collapseButton = screen.getByRole("button", {
      name: t("app.nav.collapse_sidebar"),
    });
    const navElements = screen.getAllByRole("navigation", {
      name: "Navigasi aplikasi",
    });
    const sidebarHeader = navElements[0]?.parentElement?.firstElementChild;
    expect(sidebarHeader?.getAttribute("class")).toContain("px-5");
    expect(sidebarHeader?.getAttribute("class")).not.toContain("justify-center");
    const expandedLink = within(navElements[0] as HTMLElement).getByRole(
      "link",
      { name: t("app.menu.dashboard") },
    );
    expect(expandedLink.className).toContain("px-2");
    expect(expandedLink.className).toContain("h-10");
    expect(expandedLink.querySelector("svg")?.getAttribute("class")).toContain(
      "h-4 w-4",
    );
    expect(navElements[0]?.className).toContain(
      "px-3 py-3 md:px-4 md:py-4",
    );
    const grid = collapseButton.closest("section")?.parentElement;
    expect(grid?.className).toContain(
      "md:grid-cols-[clamp(240px,22vw,300px)_minmax(0,1fr)_clamp(240px,22vw,300px)]",
    );

    fireEvent.click(collapseButton);

    const expandButton = screen.getByRole("button", {
      name: t("app.nav.expand_sidebar"),
    });
    expect(expandButton.getAttribute("aria-pressed")).toBe("true");
    expect(sidebarHeader?.getAttribute("class")).toContain("px-5");
    expect(sidebarHeader?.getAttribute("class")).not.toContain("justify-center");
    const collapsedGrid = expandButton.closest("section")?.parentElement;
    expect(collapsedGrid?.className).toContain(
      "md:grid-cols-[4rem_minmax(0,1fr)]",
    );

    const link = within(navElements[0] as HTMLElement).getByRole("link", {
      name: t("app.menu.dashboard"),
    });
    expect(navElements[0]?.className).toContain(
      "px-2 py-3 md:px-2 md:py-4",
    );
    expect(link.querySelector(".sr-only")?.textContent).toBe(
      t("app.menu.dashboard"),
    );
    expect(link.className).toContain("gap-0");
    expect(link.className).toContain("px-2");
    expect(link.className).toContain("justify-center");
    expect(link.className).toContain("h-10");
    expect(link.querySelector("svg")?.getAttribute("class")).toContain(
      "h-4 w-4",
    );
    expect(
      document.querySelector('[aria-label="Kontrol aplikasi"]')?.className,
    ).toBe("hidden min-h-0 flex-col border-l border-slate-200/70 dark:border-slate-800/70");

    fireEvent.click(expandButton);
    expect(
      screen.getByRole("button", { name: t("app.nav.collapse_sidebar") }),
    ).toBeTruthy();
  });
});

describe("SiteShell right panel", () => {
  it("renders optional content in the right navigation panel", () => {
    render(
      <SiteShell
        title="Tasks"
        rightPanel={<section aria-label="Panduan panel">Isi manual</section>}
      >
        <p>Konten tugas</p>
      </SiteShell>,
    );

    const manual = screen.getByRole("region", { name: "Panduan panel" });
    expect(manual.textContent).toBe("Isi manual");
    expect(manual.parentElement?.className).toContain("tasks-scroll");
  });
});

describe("LangSwitch", () => {
  it("uses compact ID/EN controls", () => {
    render(<LangSwitch />);
    const group = screen.getByRole("group", { name: "Bahasa / Language" });
    expect(group.className).toContain("h-6");
    expect(group.className).toContain("text-[10px]");
    expect(within(group).getByRole("button", { name: "ID" }).className).toContain("px-1.5");
  });

  it("AppShell places ID/EN left of the theme switcher", () => {
    render(
      <AppShell
        title="Dashboard"
        nav={<nav aria-label="Navigasi aplikasi" />}
        rightHeader={null}
      >
        <p>Dashboard content</p>
      </AppShell>,
    );

    const languageGroups = screen.getAllByRole("group", {
      name: "Bahasa / Language",
    });
    const themeButtons = screen.getAllByRole("button", {
      name: t("common.theme.dark"),
    });

    expect(languageGroups.length).toBeGreaterThan(0);
    expect(themeButtons.length).toBe(languageGroups.length);
    for (const [index, languageGroup] of languageGroups.entries()) {
      const themeButton = themeButtons[index];
      if (!themeButton) {
        throw new Error(`Missing theme button for language group ${index}`);
      }
      expect(
        languageGroup.compareDocumentPosition(themeButton) &
          Node.DOCUMENT_POSITION_FOLLOWING,
      ).not.toBe(0);
    }
  });
});

describe("ThemeSwitch", () => {
  it("default terang: menampilkan ikon bulan dan aria-pressed=false", () => {
    render(<ThemeSwitch />);
    const btn = screen.getByRole("button", { name: t("common.theme.dark") });
    expect(btn.getAttribute("aria-pressed")).toBe("false");
    expect(btn.className).toContain("border-0");
    expect(btn.className).not.toContain("border-slate");
    expect(btn.className).not.toContain("bg-white");
    expect(btn.className).not.toContain("bg-slate");
    expect(btn.className).not.toContain("shadow-sm");
    expect(btn.querySelector("svg")).toBeTruthy();
    expect(screen.queryByText(/mode/i)).toBeNull();
  });

  it("klik beralih ke gelap, menyimpan cookie, dan mengganti ke ikon matahari", () => {
    render(<ThemeSwitch />);
    fireEvent.click(screen.getByRole("button", { name: t("common.theme.dark") }));

    expect(document.documentElement.classList.contains("dark")).toBe(true);
    expect(document.cookie).toContain("gatra_theme=dark");
    const btn = screen.getByRole("button", { name: t("common.theme.light") });
    expect(btn.getAttribute("aria-pressed")).toBe("true");
  });

  it("klik kedua kembali terang dan cookie berubah", () => {
    render(<ThemeSwitch />);
    fireEvent.click(screen.getByRole("button", { name: t("common.theme.dark") }));
    fireEvent.click(screen.getByRole("button", { name: t("common.theme.light") }));

    expect(document.documentElement.classList.contains("dark")).toBe(false);
    expect(document.cookie).toContain("gatra_theme=light");
  });

  it("instance ganda tetap sinkron", () => {
    render(
      <>
        <ThemeSwitch />
        <ThemeSwitch />
      </>,
    );
    const buttons = screen.getAllByRole("button", { name: t("common.theme.dark") });
    expect(buttons).toHaveLength(2);
    fireEvent.click(buttons[0] as HTMLElement);
    expect(
      screen.getAllByRole("button", { name: t("common.theme.light") }),
    ).toHaveLength(2);
  });
});
