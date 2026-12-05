import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { ThemeSwitch } from "./shell";
import { t } from "./i18n";

afterEach(() => {
  cleanup();
  document.documentElement.classList.remove("dark");
  document.cookie = "gatra_theme=;path=/;max-age=0";
});

describe("ThemeSwitch", () => {
  it("default terang: menampilkan ikon bulan dan aria-pressed=false", () => {
    render(<ThemeSwitch />);
    const btn = screen.getByRole("button", { name: t("common.theme.dark") });
    expect(btn.getAttribute("aria-pressed")).toBe("false");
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
