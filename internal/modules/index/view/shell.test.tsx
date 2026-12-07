import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { AppShell, ThemeSwitch } from "./shell";
import { t } from "./i18n";

const showModalDescriptor = Object.getOwnPropertyDescriptor(
  HTMLDialogElement.prototype,
  "showModal",
);
const closeDescriptor = Object.getOwnPropertyDescriptor(
  HTMLDialogElement.prototype,
  "close",
);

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
