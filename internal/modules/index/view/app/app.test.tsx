import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { App } from "./app";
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
  vi.unstubAllGlobals();
});

describe("App dashboard", () => {
  it("navigasi kiri = tautan modul dari registry, bukan tab", async () => {
    mockMe(401, { error: "unauthorized" });
    render(<App initial={{ env: "test", path: "/app", menu: MENU }} />);

    const links = within(nav()).getAllByRole("link");
    expect(links.map((l) => l.getAttribute("href"))).toEqual(["/app", "/auth", "/tasks"]);
    expect(within(nav()).queryAllByRole("button")).toHaveLength(0);
    const appLink = links.find((l) => l.getAttribute("href") === "/app");
    expect(appLink?.getAttribute("aria-current")).toBe("page");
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
    expect(
      within(main).getByRole("status", { name: t("auth.form.loading") }).getAttribute("aria-busy"),
    ).toBe("true");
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

  it("kartu fitur = menu selain dashboard & halaman aktif", async () => {
    mockMe(401, { error: "unauthorized" });
    render(<App initial={{ env: "test", path: "/app", menu: MENU }} />);
    await screen.findByText(t("app.dashboard.guest"));
    const cards = screen
      .getAllByRole("link")
      .filter((l) => (l.className ?? "").includes("h-14"));
    expect(cards.map((l) => l.getAttribute("href"))).toEqual(["/auth", "/tasks"]);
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

  it("memiliki pemilih bahasa", async () => {
    mockMe(401, { error: "unauthorized" });
    render(<App initial={{ env: "test", path: "/app", menu: MENU }} />);
    const controls = screen.getByRole("complementary", { name: "Kontrol aplikasi" });
    expect(within(controls).getByRole("group", { name: "Bahasa / Language" })).toBeTruthy();
  });
});
