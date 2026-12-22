import { describe, expect, it, vi } from "vitest";
import { logout, me, requestOTP, setup, verifyOTP } from "./api";
import { t } from "../../app/view/i18n";

const okResponse = (body: unknown = {}) => ({
  ok: true,
  json: () => Promise.resolve(body),
});

describe("auth api", () => {
  it("memakai prefix /api/auth untuk semua endpoint", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValue(okResponse({ user: { id: "u1", email: "a@b.c" } }));
    vi.stubGlobal("fetch", fetchMock);

    await requestOTP({ email: "a@b.c" });
    await verifyOTP({ email: "a@b.c", code: "123456" });
    await logout();
    expect(await me()).toEqual({ user: { id: "u1", email: "a@b.c" } });

    const paths = fetchMock.mock.calls.map((call) => (call as [string])[0]);
    expect(paths).toEqual([
      "/api/auth/otp/request",
      "/api/auth/otp/verify",
      "/api/auth/logout",
      "/api/auth/me",
    ]);
    expect(fetchMock.mock.calls.slice(0, 3).map((call) => (call as [string, RequestInit])[1].credentials))
      .toEqual(["include", "include", "include"]);
    vi.unstubAllGlobals();
  });

  it("setup mengirim username dan phone ke /api/auth/setup", async () => {
    const fetchMock = vi.fn().mockResolvedValue(okResponse({ ok: true, dev_code: "123456" }));
    vi.stubGlobal("fetch", fetchMock);

    const res = await setup({ username: "budi", phone: "6281234567890" });
    expect(res).toEqual({ ok: true, dev_code: "123456" });
    const call = fetchMock.mock.calls[0];
    expect(call).toBeDefined();
    if (!call) throw new Error("expected fetch call");
    expect(call[0]).toBe("/api/auth/setup");
    expect(JSON.parse(((call[1] as RequestInit).body as string))).toEqual({
      username: "budi",
      phone: "6281234567890",
    });
    vi.unstubAllGlobals();
  });

  it("me mengembalikan null saat tidak terautentikasi", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ ok: false, status: 401 }),
    );
    expect(await me()).toBeNull();
    vi.unstubAllGlobals();
  });

  it("me menolak error server agar pemeriksaan sesi dapat dicoba ulang", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue({ ok: false, status: 503 }));
    await expect(me()).rejects.toThrow("gagal memverifikasi sesi (503)");
    vi.unstubAllGlobals();
  });

  it("maps capacity refusals to the localized capacity message", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        ok: false,
        status: 503,
        json: () =>
          Promise.resolve({
            code: "CAPACITY_FULL",
            error: "generic server error",
            metrics: { pool_handles: 12, threshold: 10 },
          }),
      }),
    );

    await expect(requestOTP({ email: "a@b.c" })).rejects.toMatchObject({
      message: t("err.capacity_full"),
    });
    vi.unstubAllGlobals();
  });

  it("me menolak respons pengguna yang tidak valid", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(okResponse({ user: { id: "u1" } })));
    await expect(me()).rejects.toThrow("respons pengguna tidak valid");
    vi.unstubAllGlobals();
  });
});
