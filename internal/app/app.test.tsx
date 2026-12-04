import { afterEach, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { App } from "./app";
import { t } from "./i18n";

type Reply = { status: number; body?: unknown };
type Route = (init?: RequestInit) => Reply | Promise<Reply>;

// mockFetch meniru API yang dipanggil App: /auth/me, /auth/login, dan /tasks.
function mockFetch(routes: Record<string, Route>) {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: unknown, init?: RequestInit) => {
      const url = typeof input === "string" ? input : String(input);
      const key = Object.keys(routes).find(
        (route) => url === route || url.startsWith(`${route}/`) || url.startsWith(`${route}?`)
      );
      const route = key ? routes[key] : undefined;
      if (!route) throw new Error(`rute fetch tak terduga: ${url}`);
      const reply = await route(init);
      return {
        ok: reply.status >= 200 && reply.status < 300,
        status: reply.status,
        json: async () => reply.body ?? {},
      } as Response;
    })
  );
}

const tasksTab = () =>
  screen.getByRole("button", { name: /^(Tasks|Tugas)$/ });

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("App tab", () => {
  it("menampilkan switch bahasa dan avatar; dropdown avatar membuka logout", async () => {
    mockFetch({
      "/auth/me": () => ({ status: 200, body: { user: { id: "u1", email: "a@b.c" } } }),
    });

    render(<App initial={{ env: "test" }} />);

    const nav = screen.getByRole("navigation", { name: "Navigasi aplikasi" });
    expect(
      within(nav).getByRole("button", { name: /^(Tasks|Tugas)$/ })
    ).toBeTruthy();

    await waitFor(() => expect((tasksTab() as HTMLButtonElement).disabled).toBe(false));

    const controls = screen.getByRole("complementary", {
      name: "Kontrol aplikasi",
    });
    expect(
      within(controls).getByRole("group", { name: "Bahasa / Language" })
    ).toBeTruthy();

    // Avatar dengan inisial "A"; klik untuk membuka dropdown.
    const avatar = within(controls).getByRole("button", { name: "a@b.c" });
    expect(avatar.textContent).toBe("A");
    expect(
      within(controls).queryByRole("menuitem", { name: t("auth.card.logout") })
    ).toBeNull();

    fireEvent.click(avatar);
    const item = within(controls).getByRole("menuitem", {
      name: t("auth.card.logout"),
    });
    expect(item).toBeTruthy();
    expect(within(controls).getByText("a@b.c")).toBeTruthy();
  });

  it("menonaktifkan tab Tugas untuk tamu", async () => {
    mockFetch({ "/auth/me": () => ({ status: 401, body: { error: "unauthorized" } }) });

    render(<App initial={{ env: "test" }} />);

    await waitFor(() => expect((tasksTab() as HTMLButtonElement).disabled).toBe(true));
  });

  it("mengaktifkan tab Tugas setelah /auth/me mengembalikan user", async () => {
    mockFetch({
      "/auth/me": () => ({ status: 200, body: { user: { id: "u1", email: "a@b.c" } } }),
      "/tasks": () => ({ status: 200, body: { tasks: [] } }),
    });

    render(<App initial={{ env: "test" }} />);

    await waitFor(() => expect((tasksTab() as HTMLButtonElement).disabled).toBe(false));
    fireEvent.click(tasksTab());

    expect(await screen.findByPlaceholderText(t("tasks.add_ph"))).toBeTruthy();
  });

  it("mengaktifkan tab Tugas tepat setelah login dari tab Auth", async () => {
    let loggedIn = false;
    mockFetch({
      "/auth/me": () =>
        loggedIn
          ? { status: 200, body: { user: { id: "u1", email: "a@b.c" } } }
          : { status: 401, body: { error: "unauthorized" } },
      "/auth/login": () => {
        loggedIn = true;
        return { status: 200, body: { user: { id: "u1", email: "a@b.c" } } };
      },
    });

    const { container } = render(<App initial={{ env: "test" }} />);
    await waitFor(() => expect((tasksTab() as HTMLButtonElement).disabled).toBe(true));

    fireEvent.change(container.querySelector("#email") as HTMLInputElement, {
      target: { value: "a@b.c" },
    });
    fireEvent.change(container.querySelector("#password") as HTMLInputElement, {
      target: { value: "rahasia123" },
    });
    fireEvent.submit(container.querySelector("form") as HTMLFormElement);

    await waitFor(() => expect((tasksTab() as HTMLButtonElement).disabled).toBe(false));
  });
});
