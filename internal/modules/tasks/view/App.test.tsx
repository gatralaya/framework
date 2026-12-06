import { act, cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { t } from "../../index/view/i18n";
import { TasksPage, TasksApp } from "./App";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  delete (window as unknown as { __INITIAL_DATA__?: unknown }).__INITIAL_DATA__;
});

describe("TasksPage", () => {
  it.each(["board", "list", "archive"] as const)(
    "menampilkan skeleton yang sesuai dengan tampilan %s",
    (view) => {
      vi.stubGlobal("fetch", vi.fn(() => new Promise(() => {})));

      render(<TasksPage view={view} />);
      const skeleton = screen.getByRole("status", {
        name: t("auth.form.loading"),
      });

      expect(skeleton.getAttribute("aria-busy")).toBe("true");
      expect(skeleton.querySelector('[aria-hidden="true"]')).not.toBeNull();
      expect(skeleton.querySelector(".animate-pulse")).toBeNull();
    },
  );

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

    expect(
      await screen.findByRole("region", {
        name: t("tasks.status.todo"),
      }),
    ).toBeTruthy();
    expect(
      screen.queryByRole("status", { name: t("auth.form.loading") }),
    ).toBeNull();
  });

  it("menampilkan status workflow sebagai kolom Board dan kelompok List", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({
          tasks: [
            {
              id: "task-1",
              title: "Mulai",
              details: "",
              status: "in_progress",
              position: 0,
              created_at: "2026-12-01T10:00:00Z",
              updated_at: "2026-12-01T10:00:00Z",
            },
          ],
        }),
      }),
    );

    const onViewChange = vi.fn();
    const { rerender } = render(
      <TasksPage view="board" onViewChange={onViewChange} />,
    );
    expect(await screen.findByText("Mulai")).toBeTruthy();
    expect(screen.getByRole("tab", { name: t("tasks.view.board") }).getAttribute("aria-selected")).toBe("true");

    rerender(<TasksPage view="list" onViewChange={onViewChange} />);
    expect(screen.getByRole("tab", { name: t("tasks.view.list") }).getAttribute("aria-selected")).toBe("true");
    expect(screen.getByRole("heading", { name: t("tasks.status.in_progress") })).toBeTruthy();
  });

  it("menampilkan arsip terbaru lebih dahulu dan memulihkan task", async () => {
    const older = {
      id: "task-old",
      title: "Arsip lama",
      details: "",
      status: "done",
      position: 0,
      created_at: "2026-12-01T10:00:00Z",
      updated_at: "2026-12-01T10:00:00Z",
      archived_at: "2026-12-08T10:00:00Z",
    };
    const newer = {
      ...older,
      id: "task-new",
      title: "Arsip terbaru",
      archived_at: "2026-12-09T10:00:00Z",
    };
    const fetchMock = vi.fn((path: string, init?: RequestInit) =>
      Promise.resolve({
        ok: true,
        json: async () => {
          if (path === "/api/tasks/archived") {
            return { tasks: [newer, older] };
          }
          if (path === "/api/tasks/settings") {
            return { settings: { archive_after_days: 7 } };
          }
          if (path.endsWith("/restore") && init?.method === "POST") {
            return { task: { ...newer, archived_at: null } };
          }
          return { tasks: [] };
        },
      }),
    );
    vi.stubGlobal("fetch", fetchMock);

    render(<TasksPage view="archive" />);
    const titles = await screen.findAllByRole("heading", { level: 3 });
    expect(titles.map((title) => title.textContent)).toEqual([
      "Arsip terbaru",
      "Arsip lama",
    ]);

    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.archive.restore_task", { title: "Arsip terbaru" }),
      }),
    );

    await waitFor(() =>
      expect(screen.queryByText("Arsip terbaru")).toBeNull(),
    );
    expect(screen.getByRole("heading", { name: "Arsip lama" })).toBeTruthy();
  });

  it("memindahkan task secara langsung sebelum perubahan tersimpan di API", async () => {
    const first = {
      id: "task-1",
      title: "Pertama",
      details: "",
      status: "todo",
      position: 0,
      created_at: "2026-12-01T10:00:00Z",
      updated_at: "2026-12-01T10:00:00Z",
    };
    const second = { ...first, id: "task-2", title: "Kedua", position: 1 };
    let resolveUpdate!: (response: {
      ok: boolean;
      json: () => Promise<unknown>;
    }) => void;
    const pendingUpdate = new Promise<{
      ok: boolean;
      json: () => Promise<unknown>;
    }>((resolve) => {
      resolveUpdate = resolve;
    });
    vi.stubGlobal(
      "fetch",
      vi.fn((path: string) =>
        path === "/api/tasks"
          ? Promise.resolve({
              ok: true,
              json: async () => ({ tasks: [first, second] }),
            })
          : pendingUpdate,
      ),
    );

    render(<TasksPage view="list" />);
    await screen.findByRole("button", {
      name: t("tasks.details_toggle", { title: "Kedua" }),
    });
    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.move_up", { title: "Kedua" }),
      }),
    );

    const cardTitles = () =>
      screen
        .getAllByRole("article")
        .map(
          (article) =>
            article.querySelector('[aria-haspopup="dialog"]')?.textContent,
        );
    expect(cardTitles()).toEqual(["Kedua", "Pertama"]);

    await act(async () => {
      resolveUpdate({
        ok: true,
        json: async () => ({ task: { ...second, position: 0 } }),
      });
    });
    expect(cardTitles()).toEqual(["Kedua", "Pertama"]);
  });

  it("memperbarui tab dan URL setelah submenu/tab dipilih serta mendukung back/forward", async () => {
    window.history.replaceState(null, "", "/tasks?view=board");
    const initialData = {
      menu: [
        {
          key: "tasks",
          href: "/tasks?view=board",
          labelKey: "app.menu.tasks",
          children: [
            {
              key: "tasks-board",
              href: "/tasks?view=board",
              labelKey: "tasks.view.board",
            },
            {
              key: "tasks-list",
              href: "/tasks?view=list",
              labelKey: "tasks.view.list",
            },
            {
              key: "tasks-archive",
              href: "/tasks?view=archive",
              labelKey: "tasks.view.archive",
            },
          ],
        },
      ],
    };
    (window as unknown as { __INITIAL_DATA__?: typeof initialData }).__INITIAL_DATA__ =
      initialData;
    vi.stubGlobal(
      "fetch",
      vi.fn((path: string) =>
        Promise.resolve({
          ok: true,
          json: async () =>
            path === "/api/tasks/settings"
              ? { settings: { archive_after_days: 7 } }
              : { tasks: [] },
        }),
      ),
    );

    render(<TasksApp />);
    const listTab = await screen.findByRole("tab", {
      name: t("tasks.view.list"),
    });
    fireEvent.click(
      screen.getByRole("link", { name: t("tasks.view.list") }),
    );
    expect(window.location.search).toBe("?view=list");
    await waitFor(() => expect(listTab.getAttribute("aria-selected")).toBe("true"));

    window.history.replaceState(null, "", "/tasks?view=board");
    act(() => window.dispatchEvent(new PopStateEvent("popstate")));
    expect(
      screen.getByRole("tab", { name: t("tasks.view.board") }).getAttribute("aria-selected"),
    ).toBe("true");

    fireEvent.click(listTab);
    expect(window.location.search).toBe("?view=list");
    await waitFor(() => expect(listTab.getAttribute("aria-selected")).toBe("true"));

    fireEvent.click(
      screen.getByRole("link", { name: t("tasks.view.archive") }),
    );
    expect(window.location.search).toBe("?view=archive");
    const archiveTab = screen.getByRole("tab", {
      name: t("tasks.view.archive"),
    });
    await waitFor(() =>
      expect(archiveTab.getAttribute("aria-selected")).toBe("true"),
    );

    delete (window as unknown as { __INITIAL_DATA__?: typeof initialData }).__INITIAL_DATA__;
  });

  it("menggunakan dropdown avatar bersama di header Tasks", async () => {
    window.history.replaceState(null, "", "/tasks?view=board");
    vi.stubGlobal(
      "fetch",
      vi.fn((path: string) =>
        Promise.resolve({
          ok: true,
          json: async () =>
            path === "/api/auth/me"
              ? { user: { id: "user-1", email: "tasks@example.com" } }
              : { tasks: [] },
        }),
      ),
    );

    render(<TasksApp />);
    const avatars = await screen.findAllByRole("button", {
      name: "tasks@example.com",
    });
    const avatar = avatars[0];
    if (!avatar) throw new Error("avatar Tasks tidak ditemukan");
    fireEvent.click(avatar);

    const menu = screen.getByRole("menu");
    expect(screen.getByText("tasks@example.com")).toBeTruthy();
    expect(
      screen.getByRole("menuitem", { name: t("auth.card.logout") }),
    ).toBeTruthy();
    expect(menu).toBeTruthy();
  });

  it("menerapkan scrollbar panel pada main /tasks", async () => {
    window.history.replaceState(null, "", "/tasks?view=board");
    (window as unknown as { __INITIAL_DATA__?: unknown }).__INITIAL_DATA__ = {
      lang: "id",
      path: "/tasks?view=board",
      menu: [],
    };
    vi.stubGlobal(
      "fetch",
      vi.fn((path: string) =>
        Promise.resolve({
          ok: true,
          json: async () =>
            path === "/api/auth/me"
              ? { user: { id: "user-1", email: "tasks@example.com" } }
              : { tasks: [] },
        }),
      ),
    );

    render(<TasksApp />);
    await screen.findByRole("tab", { name: t("tasks.view.board") });

    const main = document.querySelector("main");
    expect(main?.className).toContain("tasks-scroll");
    expect(main?.className).toContain("overflow-y-auto");
  });
});
