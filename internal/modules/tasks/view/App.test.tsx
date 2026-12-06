import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { t } from "../../index/view/i18n";
import { TasksPage } from "./App";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("TasksPage", () => {
  it("menampilkan skeleton sampai daftar tugas selesai dimuat", async () => {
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

    render(<TasksPage />);
    const skeleton = screen.getByRole("status", {
      name: t("auth.form.loading"),
    });
    expect(skeleton.getAttribute("aria-busy")).toBe("true");

    await act(async () => {
      resolveResponse({
        ok: true,
        status: 200,
        json: async () => ({ tasks: [] }),
      });
    });

    expect(await screen.findByText(t("tasks.empty"))).toBeTruthy();
    expect(
      screen.queryByRole("status", { name: t("auth.form.loading") }),
    ).toBeNull();
  });
});
