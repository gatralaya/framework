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
    fireEvent.click(avatar);
    const menu = screen.getByRole("menu");
    expect(within(menu).getByText("a@b.c")).toBeTruthy();
    expect(within(menu).getByRole("menuitem", { name: t("auth.card.logout") })).toBeTruthy();
  });

  it("SessionUserMenu mengambil sesi lalu menampilkan avatar", async () => {
    mockMe({ user: { id: "u1", email: "a@b.c" } });
    render(<SessionUserMenu />);
    expect(await screen.findByRole("button", { name: "a@b.c" })).toBeTruthy();
  });

  it("SessionUserMenu tetap kosong bila belum login", async () => {
    const fetchMock = mockMe({ error: "unauthorized" }, 401);
    const { container } = render(<SessionUserMenu />);
    await waitFor(() => expect(fetchMock).toHaveBeenCalled());
    expect(container.querySelector("button")).toBeNull();
  });
});
