import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { t } from "../../index/view/i18n";
import { TasksPage, TasksApp } from "./App";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.localStorage.clear();
  delete (window as unknown as { __INITIAL_DATA__?: unknown }).__INITIAL_DATA__;
});

const testTaskWorkspace = {
  id: "test-workspace",
  name: "Test workspace",
  type: "personal" as const,
  role: "owner" as const,
  created_at: "",
  updated_at: "",
};

function withTestTaskWorkspace(
  fetchTaskData: (
    path: string,
    init?: RequestInit,
  ) => Promise<{ ok: boolean; json: () => Promise<unknown> }>,
) {
  return vi.fn((path: string, init?: RequestInit) => {
    if (path === "/test@example.com/api/workspaces") {
      return Promise.resolve({
        ok: true,
        json: async () => ({ workspaces: [testTaskWorkspace] }),
      });
    }
    return fetchTaskData(path, init);
  });
}

describe("TasksPage", () => {
  it.each(["board", "list", "archive"] as const)(
    "menampilkan skeleton yang sesuai dengan tampilan %s",
    (view) => {
      vi.stubGlobal("fetch", vi.fn(() => new Promise(() => {})));

      render(<TasksPage username="test@example.com" view={view} />);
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
    vi.stubGlobal(
      "fetch",
      withTestTaskWorkspace(() => pending),
    );

    render(<TasksPage username="test@example.com" />);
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
      withTestTaskWorkspace(() =>
        Promise.resolve({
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
      ),
    );

    const onViewChange = vi.fn();
    const { rerender } = render(
      <TasksPage username="test@example.com" view="board" onViewChange={onViewChange} />,
    );
    expect(await screen.findByText("Mulai")).toBeTruthy();
    expect(screen.getByRole("tab", { name: t("tasks.view.board") }).getAttribute("aria-selected")).toBe("true");

    rerender(<TasksPage username="test@example.com" view="list" onViewChange={onViewChange} />);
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
          if (path.startsWith(`/test@example.com/api/tasks/archived`)) {
            return { tasks: [newer, older] };
          }
          if (path.startsWith(`/test@example.com/api/tasks/settings`)) {
            return { settings: { archive_after_days: 7 } };
          }
          if (path.includes("/restore") && init?.method === "POST") {
            return { task: { ...newer, archived_at: null } };
          }
          return { tasks: [] };
        },
      }),
    );
    vi.stubGlobal("fetch", withTestTaskWorkspace(fetchMock));

    render(<TasksPage username="test@example.com" view="archive" />);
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
      withTestTaskWorkspace((path: string) =>
        path.startsWith(`/test@example.com/api/tasks?workspace_id=`)
          ? Promise.resolve({
              ok: true,
              json: async () => ({ tasks: [first, second] }),
            })
          : pendingUpdate,
      ),
    );

    render(<TasksPage username="test@example.com" view="list" />);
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
            article
              .querySelector('[aria-haspopup="dialog"]')
              ?.getAttribute("aria-label"),
        );
    expect(cardTitles()).toEqual([
      t("tasks.details_toggle", { title: "Kedua" }),
      t("tasks.details_toggle", { title: "Pertama" }),
    ]);

    await act(async () => {
      resolveUpdate({
        ok: true,
        json: async () => ({ task: { ...second, position: 0 } }),
      });
    });
    expect(cardTitles()).toEqual([
      t("tasks.details_toggle", { title: "Kedua" }),
      t("tasks.details_toggle", { title: "Pertama" }),
    ]);
  });

  it.each(["board", "list"] as const)(
    "mengurutkan ulang grup di tampilan %s setelah API mengonfirmasi posisi baru",
    async (view) => {
      const groups = [
        {
          id: "todo",
          name: "To do",
          position: 0,
          is_done: false,
          is_default: true,
          created_at: "",
          updated_at: "",
        },
        {
          id: "in_progress",
          name: "In progress",
          position: 1,
          is_done: false,
          is_default: true,
          created_at: "",
          updated_at: "",
        },
        {
          id: "done",
          name: "Done",
          position: 2,
          is_done: true,
          is_default: true,
          created_at: "",
          updated_at: "",
        },
      ];
      const fetchMock = withTestTaskWorkspace((path: string, init?: RequestInit) => {
        if (
          path.startsWith(`/test@example.com/api/tasks?workspace_id=`) &&
          init?.method === "GET"
        ) {
          return Promise.resolve({
            ok: true,
            json: async () => ({ tasks: [], groups }),
          });
        }
        if (
          path.startsWith(`/test@example.com/api/tasks/groups/todo?`) &&
          init?.method === "PATCH"
        ) {
          return Promise.resolve({
            ok: true,
            json: async () => ({
              group: { ...groups[0], position: 1 },
            }),
          });
        }
        return Promise.resolve({ ok: true, json: async () => ({}) });
      });
      vi.stubGlobal("fetch", fetchMock);

      render(<TasksPage username="test@example.com" view={view} />);
      await screen.findByRole("heading", {
        name: t("tasks.status.todo"),
      });
      const readOrder = () =>
        screen
          .getAllByRole("heading", { level: 3 })
          .map((heading) => heading.textContent);
      expect(readOrder()).toEqual([
        t("tasks.status.todo"),
        t("tasks.status.in_progress"),
        t("tasks.status.done"),
      ]);

      fireEvent.click(
        within(
          screen.getByRole("region", { name: t("tasks.status.todo") }),
        ).getByRole("button", {
          name: t(
            view === "board"
              ? "tasks.groups.move_right"
              : "tasks.groups.move_down",
          ),
        }),
      );

      await waitFor(() =>
        expect(readOrder()).toEqual([
          t("tasks.status.in_progress"),
          t("tasks.status.todo"),
          t("tasks.status.done"),
        ]),
      );
      expect(fetchMock).toHaveBeenCalledWith(
        `/test@example.com/api/tasks/groups/todo?workspace_id=test-workspace`,
        expect.objectContaining({
          method: "PATCH",
          body: JSON.stringify({ position: 1 }),
        }),
      );
    },
  );

  it("memperbarui tab dan URL setelah submenu/tab dipilih serta mendukung back/forward", async () => {
    window.history.replaceState(null, "", "/owner@example.com/tasks?view=board");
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
      vi.fn((path: string) => {
        if (path === "/api/auth/me") {
          return Promise.resolve({
            ok: true,
            json: async () => ({
              user: { id: "user-1", email: "owner@example.com" },
            }),
          });
        }
        return Promise.resolve({
          ok: true,
          json: async () =>
            path === `/owner@example.com/api/tasks/settings`
              ? { settings: { archive_after_days: 7 } }
              : { tasks: [] },
        });
      }),
    );

    render(<TasksApp />);
    const listTab = await screen.findByRole("tab", {
      name: t("tasks.view.list"),
    });
    fireEvent.click(
      screen.getByRole("tab", { name: t("tasks.view.list") }),
    );
    expect(window.location.search).toBe("?view=list");
    await waitFor(() => expect(listTab.getAttribute("aria-selected")).toBe("true"));

    window.history.replaceState(null, "", "/owner@example.com/tasks?view=board");
    act(() => window.dispatchEvent(new PopStateEvent("popstate")));
    expect(
      screen.getByRole("tab", { name: t("tasks.view.board") }).getAttribute("aria-selected"),
    ).toBe("true");

    fireEvent.click(listTab);
    expect(window.location.search).toBe("?view=list");
    await waitFor(() => expect(listTab.getAttribute("aria-selected")).toBe("true"));

    fireEvent.click(
      screen.getByRole("tab", { name: t("tasks.view.archive") }),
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

  const personalWorkspace = {
    id: "personal-1",
    name: "Pribadi",
    type: "personal" as const,
    role: "owner" as const,
    created_at: "",
    updated_at: "",
  };
  const sharedWorkspace = {
    id: "shared-1",
    name: "Tim Produk",
    type: "shared" as const,
    role: "owner" as const,
    created_at: "",
    updated_at: "",
  };

  function workspaceFetchMock(
    workspaces: Array<typeof personalWorkspace | typeof sharedWorkspace>,
  ) {
    const apiBase = `/owner@example.com/api/tasks`;
    return vi.fn((path: string) => {
      if (path === "/owner@example.com/api/workspaces") {
        return Promise.resolve({
          ok: true,
          json: async () => ({ workspaces }),
        });
      }
      if (path === "/api/auth/me") {
        return Promise.resolve({
          ok: true,
          json: async () => ({
            user: { id: "user-1", email: "owner@example.com" },
          }),
        });
      }
      if (path.startsWith("/owner@example.com/api/workspaces/") && path.endsWith("/members")) {
        return Promise.resolve({
          ok: true,
          json: async () => ({ members: [] }),
        });
      }
      if (path === apiBase) {
        return Promise.resolve({
          ok: false,
          json: async () => ({ error: t("err.workspace_required") }),
        });
      }
      if (path.startsWith(`${apiBase}?workspace_id=`)) {
        return Promise.resolve({
          ok: true,
          json: async () => ({ tasks: [], groups: [] }),
        });
      }
      return Promise.resolve({
        ok: true,
        json: async () => ({ tasks: [], groups: [] }),
      });
    });
  }

  it("memuat workspace dari URL dan memakai workspace_id pada API", async () => {
    window.history.replaceState(
      null,
      "",
      "/test@example.com/tasks?workspace=shared-1&view=board",
    );
    const fetchMock = workspaceFetchMock([personalWorkspace, sharedWorkspace]);
    vi.stubGlobal("fetch", fetchMock);

    render(<TasksApp />);
    const pill = (
      await screen.findAllByRole("button", { name: sharedWorkspace.name })
    )[0]!;

    await waitFor(() => expect(pill.getAttribute("aria-current")).toBe("true"));
    expect(
      fetchMock.mock.calls.some(
        ([path]) =>
          path ===
          `/owner@example.com/api/tasks?workspace_id=shared-1`,
      ),
    ).toBe(true);
    expect(
      fetchMock.mock.calls.some(
        ([path]) => path === "/owner@example.com/api/workspaces/shared-1/members",
      ),
    ).toBe(true);
  });

  it("memilih workspace personal sebagai default saat URL tanpa workspace", async () => {
    window.history.replaceState(null, "", "/owner@example.com/tasks?view=board");
    const fetchMock = workspaceFetchMock([personalWorkspace, sharedWorkspace]);
    vi.stubGlobal("fetch", fetchMock);

    render(<TasksApp />);
    const pill = (
      await screen.findAllByRole("button", {
        name: t("tasks.workspace.personal"),
      })
    )[0]!;

    await waitFor(() => expect(pill.getAttribute("aria-current")).toBe("true"));
    await waitFor(() =>
      expect(window.location.search).toBe(
        "?workspace=personal-1&view=board",
      ),
    );
    expect(
      fetchMock.mock.calls.some(
        ([path]) => path === "/owner@example.com/api/tasks",
      ),
    ).toBe(false);
    expect(
      fetchMock.mock.calls.some(
        ([path]) =>
          path === "/owner@example.com/api/tasks?workspace_id=personal-1",
      ),
    ).toBe(true);
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("memakai workspace terakhir sebagai default saat URL tanpa workspace", async () => {
    window.localStorage.setItem("tasks.workspace", "shared-1");
    window.history.replaceState(null, "", "/owner@example.com/tasks?view=board");
    vi.stubGlobal("fetch", workspaceFetchMock([personalWorkspace, sharedWorkspace]));

    render(<TasksApp />);
    const pill = (
      await screen.findAllByRole("button", { name: sharedWorkspace.name })
    )[0]!;

    await waitFor(() => expect(pill.getAttribute("aria-current")).toBe("true"));
    await waitFor(() =>
      expect(window.location.search).toBe("?workspace=shared-1&view=board"),
    );
  });

  it("menampilkan peringatan dan fallback saat workspace URL tidak dapat diakses", async () => {
    window.history.replaceState(
      null,
      "",
      "/test@example.com/tasks?workspace=secret&view=board",
    );
    vi.stubGlobal("fetch", workspaceFetchMock([personalWorkspace]));

    render(<TasksApp />);

    expect(
      await screen.findByText(t("tasks.workspace.access_denied")),
    ).toBeTruthy();
    await waitFor(() =>
      expect(window.location.search).toBe(
        "?workspace=personal-1&view=board",
      ),
    );
  });

  it("mendukung ganti workspace lewat picker dan tombol back/forward", async () => {
    window.history.replaceState(
      null,
      "",
      "/test@example.com/tasks?workspace=personal-1&view=board",
    );
    vi.stubGlobal("fetch", workspaceFetchMock([personalWorkspace, sharedWorkspace]));

    render(<TasksApp />);
    const personalPill = (
      await screen.findAllByRole("button", {
        name: t("tasks.workspace.personal"),
      })
    )[0]!;
    await waitFor(() =>
      expect(personalPill.getAttribute("aria-current")).toBe("true"),
    );

    fireEvent.click(
      screen.getAllByRole("button", { name: sharedWorkspace.name })[0]!,
    );
    expect(window.location.search).toBe("?workspace=shared-1&view=board");
    await waitFor(() =>
      expect(
        screen
          .getAllByRole("button", { name: sharedWorkspace.name })
          .every((button) => button.getAttribute("aria-current") === "true"),
      ).toBe(true),
    );

    window.history.replaceState(
      null,
      "",
      "/test@example.com/tasks?workspace=personal-1&view=board",
    );
    act(() => window.dispatchEvent(new PopStateEvent("popstate")));
    await waitFor(() =>
      expect(
        screen
          .getAllByRole("button", { name: t("tasks.workspace.personal") })
          .every((button) => button.getAttribute("aria-current") === "true"),
      ).toBe(true),
    );
  });

  it("menggunakan dropdown avatar bersama di header Tasks", async () => {
    window.history.replaceState(null, "", "/owner@example.com/tasks?view=board");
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
    window.history.replaceState(null, "", "/owner@example.com/tasks?view=board");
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
    expect(main?.className).toContain("overflow-x-auto");
  });
});
