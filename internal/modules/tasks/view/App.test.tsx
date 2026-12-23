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
import { t } from "../../app/view/i18n";
import {
  canonicalTaskQuery,
  filterTasksByQuery,
  filterTasksBySprint,
  replaceTaskQueryRoute,
  TasksPage,
  TasksApp,
} from "./App";
import { TaskLoadingPage } from "./components/TaskLoadingPage";
import type { TaskItem } from "./types";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  window.localStorage.clear();
  delete (window as unknown as { __INITIAL_DATA__?: unknown }).__INITIAL_DATA__;
});

function renderTasksApp(userLoading = false) {
  return render(
    <TasksApp
      user={userLoading ? null : { id: "user-1", email: "owner@example.com" }}
      userLoading={userLoading}
    />,
  );
}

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
  it("menyediakan Backlog lewat route tanpa menampilkannya sebagai tab", () => {
    vi.stubGlobal("fetch", withTestTaskWorkspace(() =>
      Promise.resolve({
        ok: true,
        json: async () => ({ tasks: [], groups: [] }),
      }),
    ));
    render(<TasksPage username="test@example.com" view="backlog" />);

    const tabs = screen.getAllByRole("tab");
    expect(tabs.map((tab) => tab.textContent)).toEqual([
      t("tasks.view.board"),
      t("tasks.view.list"),
      t("tasks.view.archive"),
    ]);
  });

  it("memfilter tugas aktif All, Backlog, dan sprint tanpa mengubah item", () => {
    const backlog = {
      id: "backlog",
      title: "Backlog",
      sprint_id: null,
      status: "todo",
    } as TaskItem;
    const nonTodoBacklog = {
      id: "non-todo-backlog",
      title: "Not Backlog",
      sprint_id: null,
      status: "in_progress",
    } as TaskItem;
    const sprintA = { id: "a", title: "Sprint A", sprint_id: "sprint-a" } as TaskItem;
    const sprintB = { id: "b", title: "Sprint B", sprint_id: "sprint-b" } as TaskItem;
    const items = [backlog, nonTodoBacklog, sprintA, sprintB];

    expect(filterTasksBySprint(items, "")).toBe(items);
    expect(filterTasksBySprint(items, "backlog")).toEqual([backlog]);
    expect(filterTasksBySprint(items, "sprint-a")).toEqual([sprintA]);
    expect(items).toEqual([
      backlog,
      nonTodoBacklog,
      sprintA,
      sprintB,
    ]);
  });

  it("mencari title dan details tanpa membedakan kapitalisasi serta mengabaikan data invalid", () => {
    const items: TaskItem[] = [
      {
        id: "title-match",
        title: "Prepare Release",
        details: "",
        status: "todo",
        position: 0,
        started_at: null,
        created_at: "2026-12-01T10:00:00Z",
        updated_at: "2026-12-01T10:00:00Z",
      },
      {
        id: "details-match",
        title: "Incident follow-up",
        details: "Review the API timeout",
        status: "in_progress",
        position: 0,
        started_at: null,
        created_at: "2026-12-01T10:00:00Z",
        updated_at: "2026-12-01T10:00:00Z",
      },
    ];
    const invalidTask = {
      ...items[0],
      id: "invalid",
      title: null,
      details: null,
    } as unknown as TaskItem;

    expect(filterTasksByQuery(items, " release ")).toEqual([items[0]]);
    expect(filterTasksByQuery(items, "API TIMEOUT")).toEqual([items[1]]);
    expect(filterTasksByQuery(items, "  ")).toBe(items);
    expect(filterTasksByQuery([invalidTask], "release")).toEqual([]);
  });

  it("membuka grup yang cocok saat mencari dan memulihkan collapse state setelah clear", async () => {
    const tasks: TaskItem[] = [
      {
        id: "task-beta",
        title: "Beta task",
        details: "",
        status: "todo",
        position: 0,
        started_at: null,
        created_at: "2026-12-01T10:00:00Z",
        updated_at: "2026-12-01T10:00:00Z",
      },
      {
        id: "task-alpha",
        title: "Alpha task",
        details: "",
        status: "in_progress",
        position: 0,
        started_at: null,
        created_at: "2026-12-01T10:00:00Z",
        updated_at: "2026-12-01T10:00:00Z",
      },
    ];
    vi.stubGlobal(
      "fetch",
      withTestTaskWorkspace((path) =>
        Promise.resolve({
          ok: true,
          json: async () =>
            path.includes("/api/tasks?")
              ? { tasks }
              : { members: [] },
        }),
      ),
    );

    const { rerender } = render(
      <TasksPage
        username="test@example.com"
        view="list"
        workspaceID="test-workspace"
        query=""
      />,
    );
    const todoName = t("tasks.status.todo");
    const expand = (status: string) =>
      t("tasks.expand_status", { status: t(`tasks.status.${status}`) });
    const collapse = (status: string) =>
      t("tasks.collapse_status", { status: t(`tasks.status.${status}`) });

    await screen.findByRole("heading", { name: todoName });
    fireEvent.click(screen.getByRole("button", { name: expand("todo") }));
    expect(
      screen.getByRole("button", { name: collapse("todo") }).getAttribute(
        "aria-expanded",
      ),
    ).toBe("true");

    rerender(
      <TasksPage
        username="test@example.com"
        view="list"
        workspaceID="test-workspace"
        query="Alpha"
      />,
    );
    await waitFor(() =>
      expect(
        screen.getByRole("button", { name: collapse("in_progress") }).getAttribute(
          "aria-expanded",
        ),
      ).toBe("true"),
    );
    expect(screen.getByText("Alpha task")).toBeTruthy();
    expect(screen.queryByText("Beta task")).toBeNull();

    fireEvent.click(
      screen.getByRole("button", { name: collapse("in_progress") }),
    );
    fireEvent.click(screen.getByRole("button", { name: expand("done") }));
    rerender(
      <TasksPage
        username="test@example.com"
        view="board"
        workspaceID="test-workspace"
        query="Alpha"
      />,
    );
    expect(screen.getByRole("region", { name: t("tasks.board") })).toBeTruthy();
    rerender(
      <TasksPage
        username="test@example.com"
        view="list"
        workspaceID="test-workspace"
        query="Alpha"
      />,
    );
    expect(
      screen.getByRole("button", { name: expand("in_progress") }).getAttribute(
        "aria-expanded",
      ),
    ).toBe("false");
    expect(
      screen.getByRole("button", { name: collapse("done") }).getAttribute(
        "aria-expanded",
      ),
    ).toBe("true");
    rerender(
      <TasksPage
        username="test@example.com"
        view="list"
        workspaceID="test-workspace"
        query=""
      />,
    );

    await waitFor(() => {
      expect(
        screen.getByRole("button", { name: collapse("todo") }).getAttribute(
          "aria-expanded",
        ),
      ).toBe("true");
      expect(
        screen.getByRole("button", { name: expand("in_progress") }).getAttribute(
          "aria-expanded",
        ),
      ).toBe("false");
      expect(
        screen.getByRole("button", { name: expand("done") }).getAttribute(
          "aria-expanded",
        ),
      ).toBe("false");
    });
  });

  it("memfilter kartu tanpa menghilangkan konteks subtask parent", async () => {
    const parent: TaskItem = {
      id: "parent",
      title: "Parent Alpha",
      details: "",
      status: "todo",
      position: 0,
      started_at: null,
      created_at: "2026-12-01T10:00:00Z",
      updated_at: "2026-12-01T10:00:00Z",
    };
    const child: TaskItem = {
      ...parent,
      id: "child",
      title: "Child Beta",
      position: 1,
      parent_task_id: parent.id,
      parent: { id: parent.id, title: parent.title },
    };
    vi.stubGlobal(
      "fetch",
      withTestTaskWorkspace(() =>
        Promise.resolve({
          ok: true,
          json: async () => ({ tasks: [parent, child] }),
        }),
      ),
    );

    const { rerender } = render(
      <TasksPage
        username="test@example.com"
        view="board"
        workspaceID="test-workspace"
        query="Parent"
      />,
    );
    const parentWithSubtask = t("tasks.details_toggle_subtasks", {
      title: parent.title,
      count: "1",
    });
    expect(await screen.findByRole("button", { name: parentWithSubtask })).toBeTruthy();
    expect(screen.queryByText(child.title)).toBeNull();
    expect(document.querySelectorAll("[data-task-id]")).toHaveLength(1);

    rerender(
      <TasksPage
        username="test@example.com"
        view="list"
        workspaceID="test-workspace"
        query="Parent"
      />,
    );
    expect(await screen.findByRole("button", { name: parentWithSubtask })).toBeTruthy();
    expect(screen.queryByText(child.title)).toBeNull();
    expect(document.querySelectorAll("[data-task-id]")).toHaveLength(1);
  });

  it("mempertahankan empty state List saat dataset kosong meskipun query aktif", async () => {
    vi.stubGlobal(
      "fetch",
      withTestTaskWorkspace(() =>
        Promise.resolve({
          ok: true,
          json: async () => ({ tasks: [], groups: [] }),
        }),
      ),
    );

    render(
      <TasksPage
        username="test@example.com"
        view="list"
        workspaceID="test-workspace"
        query="missing"
      />,
    );

    await screen.findByRole("heading", {
      name: t("tasks.status.todo"),
    });
    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.expand_status", {
          status: t("tasks.status.todo"),
        }),
      }),
    );
    expect(screen.getAllByText(t("tasks.empty_status"))).toHaveLength(3);
    expect(screen.queryByText(t("tasks.search.no_results"))).toBeNull();
  });

  it.each(["backlog", "board", "list", "archive"] as const)(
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
      expect(skeleton.querySelectorAll("article")).toHaveLength(
        view === "board" ? 6 : view === "archive" ? 3 : 2,
      );

      const groups = Array.from(skeleton.querySelectorAll("section"));
      if (view === "board") {
        expect(groups).toHaveLength(3);
        expect(groups[0]?.className).not.toContain("border");
        expect(groups[0]?.querySelector("header")?.className).toContain(
          "border-slate-200",
        );
        expect(
          groups[0]?.querySelector("header")?.nextElementSibling?.lastElementChild
            ?.className,
        ).toContain("border-dashed");
      } else if (view === "list") {
        expect(groups).toHaveLength(3);
        expect(groups[0]?.children).toHaveLength(2);
        expect(groups.slice(1).every((group) => group.children.length === 1)).toBe(
          true,
        );
        expect(groups[0]?.querySelector("header")?.className).toContain(
          "bg-slate-100",
        );
      } else if (view === "backlog") {
        expect(groups).toHaveLength(1);
        expect(groups[0]?.querySelector("header")?.className).toContain(
          "bg-slate-100",
        );
      } else {
        expect(skeleton.querySelectorAll("header")).toHaveLength(0);
        expect(skeleton.querySelectorAll("article")).toHaveLength(3);
      }
    },
  );

  it("tidak menampilkan slot tambah grup pada toolbar loading backlog", () => {
    render(<TaskLoadingPage view="backlog" />);

    expect(
      document.querySelector('[data-task-loading-toolbar="true"]')?.children,
    ).toHaveLength(2);
  });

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
    const boardTab = screen.getByRole("tab", { name: t("tasks.view.board") });
    expect(boardTab.getAttribute("aria-selected")).toBe("true");
    expect(boardTab.className).toContain("rounded");

    rerender(<TasksPage username="test@example.com" view="list" onViewChange={onViewChange} />);
    expect(screen.getByRole("tab", { name: t("tasks.view.list") }).getAttribute("aria-selected")).toBe("true");
    expect(screen.getByRole("heading", { name: t("tasks.status.in_progress") })).toBeTruthy();
  });

  it.each(["board", "list"] as const)(
    "menampilkan CTA tambah grup berlabel dan sejajar di tampilan %s",
    async (view) => {
      vi.stubGlobal(
        "fetch",
        withTestTaskWorkspace(() =>
          Promise.resolve({
            ok: true,
            json: async () => ({ tasks: [] }),
          }),
        ),
      );

      render(<TasksPage username="test@example.com" view={view} />);
      const addGroupButton = await screen.findByRole("button", {
        name: t("tasks.groups.add"),
      });

      expect(addGroupButton.textContent?.trim()).toBe(
        `+${t("tasks.groups.add")}`,
      );
      fireEvent.click(addGroupButton);
      expect(
        await screen.findByRole("textbox", {
          name: t("tasks.groups.name"),
        }),
      ).toBeTruthy();
    },
  );

  it("tidak menampilkan CTA tambah grup di backlog", async () => {
    vi.stubGlobal(
      "fetch",
      withTestTaskWorkspace(() =>
        Promise.resolve({
          ok: true,
          json: async () => ({ tasks: [] }),
        }),
      ),
    );

    render(<TasksPage username="test@example.com" view="backlog" />);
    await screen.findByRole("tabpanel", {
      name: t("tasks.view.backlog"),
    });

    expect(
      screen.queryByRole("button", { name: t("tasks.groups.add") }),
    ).toBeNull();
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
        name: t("tasks.archive.more_actions", { title: "Arsip terbaru" }),
      }),
    );
    fireEvent.click(
      screen.getByRole("menuitem", {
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

    render(
      <TasksPage
        username="test@example.com"
        view="list"
        workspaceID="test-workspace"
      />,
    );
    await screen.findByRole("heading", {
      name: t("tasks.status.todo"),
    });
    const todoHeading = screen.getByRole("heading", {
      name: t("tasks.status.todo"),
    });
    const todoSection = todoHeading.closest("section");
    if (!todoSection) {
      throw new Error("bagian status todo tidak ditemukan");
    }
    const expandTodo = within(todoSection).queryByRole("button", {
      name: t("tasks.expand_status", {
        status: t("tasks.status.todo"),
      }),
    });
    if (expandTodo) {
      fireEvent.click(expandTodo);
    }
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
          href: "/tasks",
          labelKey: "app.menu.tasks",
          children: [
            {
              key: "tasks-board",
              href: "/tasks?view=board",
              labelKey: "tasks.view.board",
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

    renderTasksApp();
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

  it("menampilkan skeleton sesuai view saat sesi pengguna masih dimuat", () => {
    window.history.replaceState(null, "", "/owner@example.com/tasks?view=list");
    vi.stubGlobal("fetch", vi.fn(() => new Promise(() => {})));

    renderTasksApp(true);

    const groups = document.querySelectorAll('[aria-busy="true"] section');
    expect(groups).toHaveLength(3);
    expect(
      Array.from(groups).every((group) => group.querySelector("header")),
    ).toBe(true);
    expect(screen.queryByRole("tab")).toBeNull();
    expect(
      document.querySelector('[data-task-loading-toolbar="true"]'),
    ).not.toBeNull();
    expect(document.querySelector("main")).toBeNull();
  });

  it("tidak mengulang lookup sesi atau fetch task saat navigasi view", async () => {
    window.history.replaceState(
      null,
      "",
      "/owner@example.com/tasks?workspace=personal-1&view=list",
    );
    const fetchMock = workspaceFetchMock([personalWorkspace]);
    vi.stubGlobal("fetch", fetchMock);

    render(
      <TasksApp
        user={{ id: "user-1", email: "owner@example.com" }}
        userLoading={false}
      />,
    );
    await screen.findByRole("tab", { name: t("tasks.view.list") });
    await waitFor(() =>
      expect(document.querySelector('[aria-busy="true"]')).toBeNull(),
    );

    window.history.pushState(
      null,
      "",
      "/owner@example.com/tasks?workspace=personal-1&view=backlog",
    );
    act(() => window.dispatchEvent(new PopStateEvent("popstate")));

    await waitFor(() =>
      expect(
        screen.getByRole("tabpanel", { name: t("tasks.view.backlog") }),
      ).toBeTruthy(),
    );
    expect(fetchMock.mock.calls.filter(([path]) => path === "/api/auth/me")).toHaveLength(0);
    expect(
      fetchMock.mock.calls.filter(([path]) =>
        String(path).startsWith("/owner@example.com/api/tasks?workspace_id="),
      ),
    ).toHaveLength(1);
    expect(document.querySelector('[aria-busy="true"]')).toBeNull();
  });

  it("menormalkan q langsung dari URL dan mempertahankan view, workspace, serta hash", async () => {
    window.history.replaceState(
      null,
      "",
      "/owner@example.com/tasks?workspace=shared-1&view=list&q=%20%20Alpha%20%20#detail",
    );
    vi.stubGlobal("fetch", workspaceFetchMock([personalWorkspace, sharedWorkspace]));

    renderTasksApp();

    await waitFor(() =>
      expect(window.location.search).toBe(
        "?workspace=shared-1&view=list&q=Alpha",
      ),
    );
    expect(window.location.hash).toBe("#detail");
    expect(
      (await screen.findByRole("tab", { name: t("tasks.view.list") })).getAttribute(
        "aria-selected",
      ),
    ).toBe("true");
  });

  it("menghapus q whitespace-only dan menyimpan q trim melalui replaceState", () => {
    window.history.replaceState(
      null,
      "",
      "/owner@example.com/tasks?workspace=shared-1&view=list#detail",
    );
    const replaceSpy = vi.spyOn(window.history, "replaceState");

    expect(canonicalTaskQuery(" \t  Alpha  ")).toBe("Alpha");
    expect(
      replaceTaskQueryRoute(
        "owner@example.com",
        "list",
        "shared-1",
        "  Alpha  ",
        "#detail",
      ),
    ).toBe("Alpha");
    expect(window.location.search).toBe(
      "?workspace=shared-1&view=list&q=Alpha",
    );
    expect(replaceSpy).toHaveBeenCalledTimes(1);

    replaceTaskQueryRoute(
      "owner@example.com",
      "list",
      "shared-1",
      "   ",
      "#detail",
    );
    expect(window.location.search).toBe(
      "?workspace=shared-1&view=list",
    );
    expect(window.location.hash).toBe("#detail");
  });

  it("menghapus sprint stale saat membuka Archive lalu beralih ke Board atau List", async () => {
    window.history.replaceState(
      null,
      "",
      "/owner@example.com/tasks?workspace=workspace-1&view=archive&sprint=sprint-stale",
    );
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
        if (path === "/owner@example.com/api/workspaces") {
          return Promise.resolve({
            ok: true,
            json: async () => ({
              workspaces: [{
                id: "workspace-1",
                name: "Workspace",
                type: "personal",
                role: "owner",
                created_at: "",
                updated_at: "",
              }],
            }),
          });
        }
        if (path.includes("/api/sprints?workspace_id=")) {
          return Promise.resolve({
            ok: true,
            json: async () => ({
              sprints: [{
                id: "sprint-current",
                workspace_id: "workspace-1",
                name: "Sprint Current",
                start_date: null,
                end_date: null,
                created_at: "",
                updated_at: "",
              }],
            }),
          });
        }
        if (path.includes("/api/tasks/archived")) {
          return Promise.resolve({
            ok: true,
            json: async () => ({ tasks: [] }),
          });
        }
        if (path.includes("/api/tasks")) {
          return Promise.resolve({
            ok: true,
            json: async () => ({
              tasks: [{
                id: "active-task",
                title: "Active Task",
                details: "",
                status: "todo",
                position: 0,
                sprint_id: "sprint-current",
                started_at: null,
                created_at: "2026-12-10T00:00:00Z",
                updated_at: "2026-12-10T00:00:00Z",
              }],
              groups: [],
            }),
          });
        }
        if (path.includes("/api/workspaces/") && path.endsWith("/members")) {
          return Promise.resolve({
            ok: true,
            json: async () => ({ members: [] }),
          });
        }
        return Promise.resolve({
          ok: true,
          json: async () => ({}),
        });
      }),
    );

    renderTasksApp();

    await waitFor(() =>
      expect(window.location.search).toBe(
        "?workspace=workspace-1&view=archive",
      ),
    );
    fireEvent.click(
      await screen.findByRole("tab", { name: t("tasks.view.board") }),
    );
    await waitFor(() =>
      expect(window.location.search).toBe(
        "?workspace=workspace-1&view=board",
      ),
    );
    const filter = screen.getByRole("button", {
      name: t("tasks.sprint_filter.label"),
    });
    expect(filter.textContent).toContain(t("tasks.sprint_filter.all"));
    expect(await screen.findByText("Active Task")).toBeTruthy();

    fireEvent.click(
      await screen.findByRole("tab", { name: t("tasks.view.list") }),
    );
    await waitFor(() =>
      expect(window.location.search).toBe(
        "?workspace=workspace-1&view=list",
      ),
    );
    expect(filter.textContent).toContain(t("tasks.sprint_filter.all"));
  });

  it("reuses loaded tasks across backlog, board, and list without refetching", async () => {
    const taskListPath =
      "/test@example.com/api/tasks?workspace_id=test-workspace";
    const fetchMock = withTestTaskWorkspace(() =>
      Promise.resolve({
        ok: true,
        json: async () => ({
          tasks: [{
            id: "cached-task",
            title: "Cached task",
            details: "",
            status: "todo",
            position: 0,
            started_at: null,
            created_at: "2026-12-10T00:00:00Z",
            updated_at: "2026-12-10T00:00:00Z",
          }],
          groups: [],
        }),
      }),
    );
    vi.stubGlobal("fetch", fetchMock);

    const props = {
      username: "test@example.com",
      workspaceID: "test-workspace",
    };
    const { rerender } = render(<TasksPage {...props} view="board" />);
    expect(await screen.findByText("Cached task")).toBeTruthy();
    await waitFor(() =>
      expect(
        document.querySelector('[data-task-transition-skeleton="true"]'),
      ).toBeNull(),
    );

    for (const view of ["backlog", "board", "list"] as const) {
      rerender(<TasksPage {...props} view={view} />);
      expect(await screen.findByText("Cached task")).toBeTruthy();
      await waitFor(() =>
        expect(
          document.querySelector('[data-task-transition-skeleton="true"]'),
        ).toBeNull(),
      );
    }
    expect(
      fetchMock.mock.calls.filter(([path]) => String(path) === taskListPath),
    ).toHaveLength(1);
  });

  it("mempertahankan q saat navigasi view/workspace dan memulihkannya dari popstate", async () => {
    window.history.replaceState(
      null,
      "",
      "/owner@example.com/tasks?workspace=personal-1&view=board&q=Awal#detail",
    );
    vi.stubGlobal("fetch", workspaceFetchMock([personalWorkspace, sharedWorkspace]));

    renderTasksApp();
    await screen.findByRole("tab", { name: t("tasks.view.board") });
    const sharedPill = (
      await screen.findAllByRole("button", { name: sharedWorkspace.name })
    )[0]!;

    fireEvent.click(sharedPill);
    await waitFor(() =>
      expect(window.location.search).toBe(
        "?workspace=shared-1&view=board&q=Awal",
      ),
    );
    expect(window.location.hash).toBe("#detail");

    fireEvent.click(screen.getByRole("tab", { name: t("tasks.view.list") }));
    await waitFor(() =>
      expect(window.location.search).toBe(
        "?workspace=shared-1&view=list&q=Awal",
      ),
    );
    expect(window.location.hash).toBe("#detail");

    window.history.replaceState(
      null,
      "",
      "/owner@example.com/tasks?workspace=personal-1&view=archive&q=Pop#detail",
    );
    act(() => window.dispatchEvent(new PopStateEvent("popstate")));

    await waitFor(() =>
      expect(
        screen
          .getByRole("tab", { name: t("tasks.view.archive") })
          .getAttribute("aria-selected"),
      ).toBe("true"),
    );
    fireEvent.click(screen.getByRole("tab", { name: t("tasks.view.board") }));
    expect(window.location.search).toBe(
      "?workspace=personal-1&view=board&q=Pop",
    );
    expect(window.location.hash).toBe("#detail");
  });

  it("menghubungkan input dan clear ke query URL menggunakan replaceState", async () => {
    window.history.replaceState(
      null,
      "",
      "/owner@example.com/tasks?workspace=personal-1&view=board#detail",
    );
    vi.stubGlobal("fetch", workspaceFetchMock([personalWorkspace]));

    renderTasksApp();
    const search = (await screen.findByRole("searchbox", {
      name: t("tasks.search.label"),
    })) as HTMLInputElement;
    await screen.findByRole("tab", { name: t("tasks.view.board") });
    expect(search.className).toContain("rounded");
    const replaceSpy = vi.spyOn(window.history, "replaceState");
    const pushSpy = vi.spyOn(window.history, "pushState");

    fireEvent.change(search, { target: { value: "  Alpha  " } });
    expect(search.value).toBe("  Alpha  ");
    expect(window.location.search).toBe(
      "?workspace=personal-1&view=board&q=Alpha",
    );
    expect(window.location.hash).toBe("#detail");
    expect(replaceSpy).toHaveBeenCalledTimes(1);
    expect(pushSpy).not.toHaveBeenCalled();

    fireEvent.change(search, { target: { value: "   " } });
    expect(window.location.search).toBe(
      "?workspace=personal-1&view=board",
    );
    expect(search.value).toBe("   ");
    fireEvent.click(
      screen.getByRole("button", { name: t("tasks.search.clear") }),
    );
    expect(search.value).toBe("");

    fireEvent.change(search, { target: { value: "Beta" } });
    fireEvent.click(
      screen.getByRole("button", { name: t("tasks.search.clear") }),
    );
    expect(window.location.search).toBe(
      "?workspace=personal-1&view=board",
    );
    expect(search.value).toBe("");
  });

  it("mencari arsip hanya dari task terarsip, bukan task aktif", async () => {
    const activeTask: TaskItem = {
      id: "active-alpha",
      title: "Active Alpha",
      details: "",
      status: "todo",
      position: 0,
      started_at: null,
      created_at: "2026-12-01T10:00:00Z",
      updated_at: "2026-12-01T10:00:00Z",
    };
    const archivedTask: TaskItem = {
      id: "archived-beta",
      title: "Archived Beta",
      details: "",
      status: "done",
      position: 0,
      started_at: null,
      archived_at: "2026-12-10T10:00:00Z",
      created_at: "2026-12-01T10:00:00Z",
      updated_at: "2026-12-10T10:00:00Z",
    };
    vi.stubGlobal(
      "fetch",
      withTestTaskWorkspace((path) => {
        if (path.includes("/api/tasks/archived?")) {
          return Promise.resolve({
            ok: true,
            json: async () => ({ tasks: [archivedTask] }),
          });
        }
        if (path.includes("/api/tasks/settings?")) {
          return Promise.resolve({
            ok: true,
            json: async () => ({ settings: { archive_after_days: 7 } }),
          });
        }
        return Promise.resolve({
          ok: true,
          json: async () => ({ tasks: [activeTask] }),
        });
      }),
    );

    const { rerender } = render(
      <TasksPage
        username="test@example.com"
        view="archive"
        workspaceID="test-workspace"
        query="Active"
      />,
    );
    expect(await screen.findByText(t("tasks.search.no_results"))).toBeTruthy();
    expect(screen.queryByText("Active Alpha")).toBeNull();

    rerender(
      <TasksPage
        username="test@example.com"
        view="archive"
        workspaceID="test-workspace"
        query="Archived"
      />,
    );
    expect(await screen.findByText("Archived Beta")).toBeTruthy();
    expect(screen.queryByText("Active Alpha")).toBeNull();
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

    renderTasksApp();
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

    renderTasksApp();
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

    renderTasksApp();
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

    renderTasksApp();

    expect(
      await screen.findByText(t("tasks.workspace.access_denied")),
    ).toBeTruthy();
    await waitFor(() =>
      expect(window.location.search).toBe(
        "?workspace=personal-1&view=board",
      ),
    );
  });

  it("memperbarui filter sprint saat workspace berubah dan tidak memfilter Archive", async () => {
    window.history.replaceState(
      null,
      "",
      "/owner@example.com/tasks?workspace=personal-1&view=board",
    );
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
        if (path === "/owner@example.com/api/workspaces") {
          return Promise.resolve({
            ok: true,
            json: async () => ({
              workspaces: [personalWorkspace, sharedWorkspace],
            }),
          });
        }
        if (path.includes("/api/sprints?workspace_id=")) {
          const workspace = path.includes("shared-1") ? "shared" : "personal";
          return Promise.resolve({
            ok: true,
            json: async () => ({
              sprints:
                workspace === "personal"
                  ? [{ id: "sprint-personal", workspace_id: "personal-1", name: "Sprint Personal" }]
                  : [{ id: "sprint-shared", workspace_id: "shared-1", name: "Sprint Shared" }],
            }),
          });
        }
        if (path.includes("/api/tasks?workspace_id=personal-1")) {
          return Promise.resolve({
            ok: true,
            json: async () => ({
              tasks: [
                { id: "personal-backlog", title: "Personal Backlog", sprint_id: null, status: "todo", position: 0, details: "", started_at: null, created_at: "2026-12-10T00:00:00Z", updated_at: "2026-12-10T00:00:00Z" },
                { id: "personal-sprint", title: "Personal Sprint Task", sprint_id: "sprint-personal", status: "todo", position: 1, details: "", started_at: null, created_at: "2026-12-10T00:00:00Z", updated_at: "2026-12-10T00:00:00Z" },
              ],
              groups: [],
            }),
          });
        }
        if (path.includes("/api/tasks?workspace_id=shared-1")) {
          return Promise.resolve({
            ok: true,
            json: async () => ({
              tasks: [
                { id: "shared-sprint", title: "Shared Sprint Task", sprint_id: "sprint-shared", status: "todo", position: 0, details: "", started_at: null, created_at: "2026-12-10T00:00:00Z", updated_at: "2026-12-10T00:00:00Z" },
              ],
              groups: [],
            }),
          });
        }
        if (path.includes("/api/tasks/archived?workspace_id=")) {
          return Promise.resolve({
            ok: true,
            json: async () => ({
              tasks: [{ id: "archived", title: "Archived task", sprint_id: "sprint-personal", archived_at: "2026-12-10T00:00:00Z", status: "done", position: 0, details: "", started_at: null, created_at: "2026-12-10T00:00:00Z", updated_at: "2026-12-10T00:00:00Z" }],
            }),
          });
        }
        if (path.includes("/api/workspaces/") && path.endsWith("/members")) {
          return Promise.resolve({
            ok: true,
            json: async () => ({ members: [] }),
          });
        }
        return Promise.resolve({
          ok: true,
          json: async () => ({}),
        });
      }),
    );

    renderTasksApp();
    await screen.findByText("Personal Sprint Task");
    const filter = screen.getByRole("button", {
      name: t("tasks.sprint_filter.label"),
    });
    fireEvent.click(filter);
    expect(
      within(screen.getByRole("menu", { name: t("tasks.sprint_filter.label") }))
        .getByRole("menuitemradio", { name: "Sprint Personal" }),
    ).toBeTruthy();

    fireEvent.click(
      screen.getByRole("menuitemradio", {
        name: t("tasks.sprint_filter.backlog"),
      }),
    );
    expect(await screen.findByText("Personal Backlog")).toBeTruthy();
    expect(screen.queryByText("Personal Sprint Task")).toBeNull();

    fireEvent.click(
      (await screen.findAllByRole("button", { name: sharedWorkspace.name }))[0]!,
    );
    await screen.findByText("Shared Sprint Task");
    await waitFor(() =>
      expect(filter.textContent).toContain(t("tasks.sprint_filter.all")),
    );
    fireEvent.click(filter);
    const sprintMenu = screen.getByRole("menu", {
      name: t("tasks.sprint_filter.label"),
    });
    expect(
      within(sprintMenu).queryByRole("menuitemradio", {
        name: "Sprint Personal",
      }),
    ).toBeNull();
    expect(
      within(sprintMenu).getByRole("menuitemradio", {
        name: "Sprint Shared",
      }),
    ).toBeTruthy();

    fireEvent.click(await screen.findByRole("tab", { name: t("tasks.view.archive") }));
    expect(await screen.findByText("Archived task")).toBeTruthy();
    expect(
      screen.queryByRole("button", { name: t("tasks.sprint_filter.label") }),
    ).toBeNull();
  });

  it("mendukung ganti workspace lewat picker dan tombol back/forward", async () => {
    window.history.replaceState(
      null,
      "",
      "/test@example.com/tasks?workspace=personal-1&view=board",
    );
    vi.stubGlobal("fetch", workspaceFetchMock([personalWorkspace, sharedWorkspace]));

    renderTasksApp();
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

  it("renders feature content without a standalone main shell", async () => {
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

    renderTasksApp();
    await screen.findByRole("tab", { name: t("tasks.view.board") });

    expect(document.querySelector("main")).toBeNull();
    expect(document.querySelector("[data-app-shell-main]")).toBeNull();
  });
});
