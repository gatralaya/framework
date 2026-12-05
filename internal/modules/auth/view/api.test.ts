import { describe, expect, it, vi } from "vitest";
import { login, logout, me, register } from "./api";

const okResponse = (body: unknown = {}) => ({
  ok: true,
  json: () => Promise.resolve(body),
});

describe("auth api", () => {
  it("memakai prefix /api/auth untuk semua endpoint", async () => {
    const fetchMock = vi.fn().mockResolvedValue(okResponse({ user: { id: "u1" } }));
    vi.stubGlobal("fetch", fetchMock);

    await register("a@b.c", "rahasia");
    await login("a@b.c", "rahasia");
    await logout();
    await me();

    const paths = fetchMock.mock.calls.map((call) => (call as [string])[0]);
    expect(paths).toEqual([
      "/api/auth/register",
      "/api/auth/login",
      "/api/auth/logout",
      "/api/auth/me",
    ]);
    vi.unstubAllGlobals();
  });

  it("me mengembalikan null saat tidak terautentikasi", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue({ ok: false }));
    expect(await me()).toBeNull();
    vi.unstubAllGlobals();
  });
});
