import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { SessionUserMenu, UserMenu } from "./index";
import { t } from "../../modules/index/view/i18n";

function mockMe(body: unknown, status = 200) {
  const fetchMock = vi.fn(async () => ({
    ok: status >= 200 && status < 300,
    status,
    json: async () => body,
  }));
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("UserMenu", () => {
  it("tidak merender apa pun untuk tamu", () => {
    const { container } = render(<UserMenu user={null} />);
    expect(container.querySelector("button")).toBeNull();
  });

  it("membuka dropdown akun berisi email dan logout", () => {
    render(<UserMenu user={{ id: "u1", email: "a@b.c" }} />);
    const avatar = screen.getByRole("button", { name: "a@b.c" });
    expect(avatar.className).toContain("max-md:!h-7");
    expect(avatar.className).toContain("max-md:!w-7");
    fireEvent.click(avatar);
    const menu = screen.getByRole("menu");
    expect(menu.className).toContain("z-[70]");
    expect(within(menu).getByText("a@b.c")).toBeTruthy();
    expect(within(menu).getByRole("menuitem", { name: t("auth.card.logout") })).toBeTruthy();
  });

  it("SessionUserMenu mengambil sesi lalu menampilkan avatar", async () => {
    mockMe({ user: { id: "u1", email: "a@b.c" } });
    render(<SessionUserMenu />);
    expect(await screen.findByRole("button", { name: "a@b.c" })).toBeTruthy();
  });

  it("SessionUserMenu menjaga slot avatar tetap saat sesi masih dimuat", async () => {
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

    render(<SessionUserMenu />);
    const skeleton = screen.getByRole("status", { name: t("auth.form.loading") });
    expect(skeleton.className).toContain("max-md:!h-7");
    expect(skeleton.className).toContain("max-md:!w-7");
    expect(skeleton.querySelector(".animate-pulse")).toBeNull();

    resolveResponse({
      ok: true,
      status: 200,
      json: async () => ({ user: { id: "u1", email: "a@b.c" } }),
    });
    expect(await screen.findByRole("button", { name: "a@b.c" })).toBeTruthy();
    expect(screen.queryByRole("status")).toBeNull();
  });

  it("SessionUserMenu tetap kosong bila belum login", async () => {
    const fetchMock = mockMe({ error: "unauthorized" }, 401);
    const { container } = render(<SessionUserMenu />);
    await waitFor(() => expect(fetchMock).toHaveBeenCalled());
    await waitFor(() => expect(screen.queryByRole("status")).toBeNull());
    expect(container.querySelector("button")).toBeNull();
  });

  it("mencoba ulang pemeriksaan sesi setelah gangguan jaringan sementara", async () => {
    const fetchMock = vi
      .fn()
      .mockRejectedValueOnce(new TypeError("server sedang dimulai ulang"))
      .mockResolvedValueOnce({
        ok: true,
        status: 200,
        json: async () => ({ user: { id: "u1", email: "a@b.c" } }),
      });
    vi.stubGlobal("fetch", fetchMock);

    render(<SessionUserMenu />);
    expect(screen.getByRole("status", { name: t("auth.form.loading") })).toBeTruthy();
    expect(await screen.findByRole("button", { name: "a@b.c" })).toBeTruthy();
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });
});
