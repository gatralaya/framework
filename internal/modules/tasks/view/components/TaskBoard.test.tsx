import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { t } from "../../../../modules/app/view/i18n";
import { TaskBoard } from "./TaskBoard";
import type { TaskGroup, TaskItem } from "../types";

const task: TaskItem = {
  id: "task-1",
  sprint_id: "sprint-1",
  title: "Rencana mingguan",
  details: "",
  status: "todo",
  position: 0,
  started_at: "2026-12-01T10:00:00Z",
  created_at: "2026-12-01T10:00:00Z",
  updated_at: "2026-12-01T10:00:00Z",
};

const showModalDescriptor = Object.getOwnPropertyDescriptor(
  HTMLDialogElement.prototype,
  "showModal",
);
const closeDescriptor = Object.getOwnPropertyDescriptor(
  HTMLDialogElement.prototype,
  "close",
);
const animateDescriptor = Object.getOwnPropertyDescriptor(
  HTMLElement.prototype,
  "animate",
);
const rectDescriptor = Object.getOwnPropertyDescriptor(
  HTMLElement.prototype,
  "getBoundingClientRect",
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
  if (animateDescriptor) {
    Object.defineProperty(HTMLElement.prototype, "animate", animateDescriptor);
  } else {
    Reflect.deleteProperty(HTMLElement.prototype, "animate");
  }
  if (rectDescriptor) {
    Object.defineProperty(
      HTMLElement.prototype,
      "getBoundingClientRect",
      rectDescriptor,
    );
  } else {
    Reflect.deleteProperty(HTMLElement.prototype, "getBoundingClientRect");
  }
});

describe("TaskBoard", () => {
  it("menampilkan status pencarian kosong tanpa menyembunyikan kolom", () => {
    render(
      <TaskBoard
        items={[]}
        searchEmpty
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onDropTask={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    expect(screen.getByText(t("tasks.search.no_results"))).toBeTruthy();
    expect(screen.getByRole("region", { name: t("tasks.board") }).querySelectorAll(
      "[data-task-group-id]",
    )).toHaveLength(3);
  });

  it("mempertahankan lebar minimum kolom dan scroll saat grup bertambah", () => {
    const groups: TaskGroup[] = Array.from({ length: 8 }, (_, position) => ({
      id: `group-${position}`,
      name: `Group ${position + 1}`,
      position,
      is_done: false,
      is_default: false,
      created_at: "",
      updated_at: "",
    }));
    render(
      <TaskBoard
        items={[]}
        groups={groups}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onDropTask={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    const board = screen.getByRole("region", { name: t("tasks.board") });
    expect(board.className).toContain("minmax(18rem,20rem)");
    expect(board.className).not.toContain("overflow-x-auto");
    expect(board.className).not.toContain("xl:grid-flow-row");
    expect(board.querySelectorAll("[data-task-group-id]")).toHaveLength(8);
    expect(board.closest(".overflow-x-auto")).toBeTruthy();
  });

  it("membatasi lebar kolom Board dan membiarkan kartu mengisi kolom", () => {
    render(
      <TaskBoard
        items={[task]}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onDropTask={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    const board = screen.getByRole("region", { name: t("tasks.board") });
    const column = board.querySelector<HTMLElement>("[data-task-group-id]");
    const card = board.querySelector<HTMLElement>(`[data-task-id="${task.id}"]`);
    expect(column?.className).toContain("max-w-xs");
    expect(column?.className).not.toContain("px-1.5");
    expect(column?.className).not.toContain("border");
    expect(column?.querySelector("header")?.className).toContain(
      "border-slate-200",
    );
    expect(column?.querySelector("header")?.className).toContain("rounded");
    expect(column?.querySelector("header")?.className).toContain(
      "bg-slate-100",
    );
    expect(column?.querySelector("header")?.className).not.toContain("-mx-1.5");
    expect(card?.className).not.toContain("max-w-xs");
    expect(card?.className).toContain("border-slate-200");
  });

  it("menampilkan counter di sebelah kanan judul kolom", () => {
    render(
      <TaskBoard
        items={[task, { ...task, id: "task-2", position: 1 }]}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onDropTask={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    const heading = screen.getByRole("heading", {
      name: t("tasks.status.todo"),
    });
    expect(heading.nextElementSibling?.textContent).toBe("2");
  });

  it("menggunakan ikon chevron pada kontrol urut grup Board", () => {
    const onMoveGroup = vi.fn();
    render(
      <TaskBoard
        items={[]}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onDropTask={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
        onMoveGroup={onMoveGroup}
      />,
    );

    const todoColumn = screen.getByRole("region", {
      name: t("tasks.status.todo"),
    });
    const moveLeft = within(todoColumn).getByRole("button", {
      name: t("tasks.groups.move_left"),
    });
    const moveRight = within(todoColumn).getByRole("button", {
      name: t("tasks.groups.move_right"),
    });

    expect(moveLeft.querySelector("svg")).not.toBeNull();
    expect(moveRight.querySelector("svg")).not.toBeNull();
    fireEvent.click(moveRight);
    expect(onMoveGroup).toHaveBeenCalledWith("todo", 1);
  });

  it("membuka modal Markdown saat tombol tambah kolom ditekan", async () => {
    const onAddTask = vi.fn().mockResolvedValue(true);
    render(
      <TaskBoard
        items={[task]}
        busy={false}
        onAddTask={onAddTask}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onDropTask={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    const addButton = screen.getByRole("button", {
      name: t("tasks.add_to_status", {
        status: t("tasks.status.todo"),
      }),
    });
    expect(addButton.textContent?.trim()).toBe(
      `+ ${t("tasks.create_task")}`,
    );
    expect(addButton.className).toContain("border-dashed");
    expect(addButton.parentElement).toBe(
      screen.getByRole("article").parentElement,
    );
    fireEvent.click(addButton);
    const dialog = await screen.findByRole("dialog", {
      name: t("tasks.add_to_status", {
        status: t("tasks.status.todo"),
      }),
    });
    fireEvent.change(within(dialog).getByLabelText(t("tasks.title_label")), {
      target: { value: "Tugas Board" },
    });
    fireEvent.change(
      within(dialog).getByLabelText(t("tasks.details_label")),
      { target: { value: "**Detail Markdown**" } },
    );
    fireEvent.change(
      within(dialog).getByLabelText(t("tasks.started_at_label")),
      { target: { value: "2026-12-10T12:15:00" } },
    );
    fireEvent.change(
      within(dialog).getByLabelText(t("tasks.due_date_label")),
      { target: { value: "2026-12-12T16:30:00" } },
    );
    fireEvent.click(
      within(dialog).getByRole("button", { name: t("tasks.add") }),
    );

    await waitFor(() =>
      expect(onAddTask).toHaveBeenCalledWith(
        "Tugas Board",
        "todo",
        "**Detail Markdown**",
        new Date("2026-12-10T12:15:00").toISOString(),
        new Date("2026-12-12T16:30:00").toISOString(),
      ),
    );
  });

  it("tidak memakai username login saat namespace pemilik workspace belum tersedia", async () => {
    render(
      <TaskBoard
        items={[]}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onDropTask={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
        username="member@example.com"
        workspaceID="workspace-1"
      />,
    );

    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.add_to_status", {
          status: t("tasks.status.todo"),
        }),
      }),
    );
    const dialog = await screen.findByRole("dialog");
    const details = within(dialog).getByLabelText(
      t("tasks.details_label"),
    ) as HTMLTextAreaElement;

    expect(
      within(dialog).queryByLabelText(t("tasks.attachments.choose")),
    ).toBeNull();
    fireEvent.drop(details, {
      dataTransfer: {
        types: ["Files"],
        files: [new File(["data"], "board.txt", { type: "text/plain" })],
        getData: () => "",
      },
    });
    expect(details.value).toBe("");
  });

  it("memindahkan kartu dengan drag-and-drop ke kolom status", () => {
    const onDropTask = vi.fn();
    const dataTransfer = {
      data: new Map<string, string>(),
      setData(type: string, value: string) {
        this.data.set(type, value);
      },
      getData(type: string) {
        return this.data.get(type) ?? "";
      },
      effectAllowed: "all",
      dropEffect: "none",
    };
    render(
      <TaskBoard
        items={[task]}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onDropTask={onDropTask}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    const card = screen
      .getByRole("button", {
        name: t("tasks.details_toggle", { title: task.title }),
      })
      .closest("article");
    expect(
      card
        ?.querySelector('[aria-haspopup="dialog"]')
        ?.querySelector("time")?.tagName,
    ).toBe("TIME");
    expect(card?.querySelector("time")?.getAttribute("datetime")).toBe(
      task.created_at,
    );
    const inProgressColumn = screen.getByRole("region", {
      name: t("tasks.status.in_progress"),
    });

    expect(card).toBeTruthy();
    fireEvent.dragStart(card!, { dataTransfer });
    fireEvent.drop(inProgressColumn, { dataTransfer });

    expect(onDropTask).toHaveBeenCalledWith("task-1", "in_progress", 0);
  });

  it("mencegah task Backlog dipindahkan ke kolom status lain", () => {
    const onDropTask = vi.fn();
    const dataTransfer = {
      data: new Map<string, string>(),
      setData(type: string, value: string) {
        this.data.set(type, value);
      },
      getData(type: string) {
        return this.data.get(type) ?? "";
      },
      effectAllowed: "all",
      dropEffect: "none",
    };
    const backlogTask = { ...task, sprint_id: null };
    render(
      <TaskBoard
        items={[backlogTask]}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onDropTask={onDropTask}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    fireEvent.dragStart(screen.getByRole("article"), { dataTransfer });
    const inProgressColumn = screen.getByRole("region", {
      name: t("tasks.status.in_progress"),
    });
    fireEvent.drop(inProgressColumn, { dataTransfer });

    expect(onDropTask).not.toHaveBeenCalled();
  });

  it("mengurutkan grup bawaan dan grup kustom dengan drag-and-drop", () => {
    const groups: TaskGroup[] = [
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
      {
        id: "review",
        name: "Review",
        position: 3,
        is_done: false,
        is_default: false,
        created_at: "",
        updated_at: "",
      },
    ];
    const dataTransfer = {
      data: new Map<string, string>(),
      types: [] as string[],
      setData(type: string, value: string) {
        this.data.set(type, value);
        this.types = [...this.data.keys()];
      },
      getData(type: string) {
        return this.data.get(type) ?? "";
      },
      effectAllowed: "all",
      dropEffect: "none",
    };
    const onMoveGroup = vi.fn();
    render(
      <TaskBoard
        items={[]}
        groups={groups}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onDropTask={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
        onMoveGroup={onMoveGroup}
      />,
    );

    const todoHeader = screen.getByRole("heading", {
      name: t("tasks.status.todo"),
    }).parentElement!;
    const reviewHeader = screen.getByRole("heading", { name: "Review" })
      .parentElement!;
    fireEvent.dragStart(todoHeader, { dataTransfer });
    fireEvent.drop(
      screen.getByRole("region", { name: "Review" }),
      { dataTransfer },
    );
    expect(onMoveGroup).toHaveBeenLastCalledWith("todo", 3);

    fireEvent.dragStart(reviewHeader, { dataTransfer });
    fireEvent.drop(
      screen.getByRole("region", { name: t("tasks.status.done") }),
      { dataTransfer },
    );
    expect(onMoveGroup).toHaveBeenLastCalledWith("review", 2);
  });

  it("menganimasikan kolom setelah urutan grup diperbarui", () => {
    const groups: TaskGroup[] = [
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
    const animate = vi.fn();
    Object.defineProperty(HTMLElement.prototype, "animate", {
      configurable: true,
      value: animate,
    });
    Object.defineProperty(HTMLElement.prototype, "getBoundingClientRect", {
      configurable: true,
      value(this: HTMLElement) {
        const siblings = Array.from(this.parentElement?.children ?? []);
        const left = siblings.indexOf(this) * 100;
        return {
          left,
          top: 0,
          right: left + 100,
          bottom: 100,
          width: 100,
          height: 100,
          x: left,
          y: 0,
          toJSON: () => ({}),
        } as DOMRect;
      },
    });
    const props = {
      items: [],
      busy: false,
      onAddTask: vi.fn().mockResolvedValue(true),
      onStatusChange: vi.fn(),
      onMove: vi.fn(),
      onArchive: vi.fn(),
      onDropTask: vi.fn(),
      onRemove: vi.fn(),
      onUpdateTask: vi.fn().mockResolvedValue(undefined),
    };
    const { rerender } = render(<TaskBoard {...props} groups={groups} />);
    animate.mockClear();
    const reorderedGroups = [...groups]
      .reverse()
      .map((group, position) => ({ ...group, position }));

    rerender(<TaskBoard {...props} groups={reorderedGroups} />);

    expect(animate).toHaveBeenCalledTimes(2);
    expect(animate).toHaveBeenCalledWith(
      [
        { transform: "translate(-200px, 0px)" },
        { transform: "translate(0, 0)" },
      ],
      { duration: 220, easing: "cubic-bezier(0.2, 0, 0, 1)" },
    );
  });

  it("menampilkan avatar assignee atau placeholder pada kartu", () => {
    const assigned: TaskItem = {
      ...task,
      id: "task-assigned",
      title: "Sudah ditugaskan",
      assignee: { id: "user-1", email: "member@example.com" },
    };
    const unassigned: TaskItem = {
      ...task,
      id: "task-unassigned",
      title: "Belum ditugaskan",
      position: 1,
    };
    render(
      <TaskBoard
        items={[assigned, unassigned]}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onDropTask={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    const avatar = screen.getByRole("img", { name: "member@example.com" });
    expect(avatar.getAttribute("title")).toBe("member@example.com");

    const assignedCard = screen
      .getByRole("button", {
        name: t("tasks.details_toggle", { title: "Sudah ditugaskan" }),
      })
      .closest("article");
    const unassignedCard = screen
      .getByRole("button", {
        name: t("tasks.details_toggle", { title: "Belum ditugaskan" }),
      })
      .closest("article");
    expect(within(assignedCard as HTMLElement).getByRole("img")).toBeTruthy();
    expect(
      within(unassignedCard as HTMLElement).getByRole("img", {
        name: t("tasks.assignment.none"),
      }),
    ).toBeTruthy();

    const assignedAvatar = within(assignedCard as HTMLElement).getByRole("img");
    const assignedTitle = within(assignedCard as HTMLElement).getByRole(
      "button",
      { name: t("tasks.details_toggle", { title: "Sudah ditugaskan" }) },
    );
    expect(
      assignedTitle.compareDocumentPosition(assignedAvatar) &
        Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
  });

  it("tidak menampilkan ringkasan detail pada kartu Board", () => {
    const details = "Bahas prioritas dan susun jadwal.";
    render(
      <TaskBoard
        items={[{ ...task, details }]}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onDropTask={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    const card = screen
      .getByRole("button", {
        name: t("tasks.details_toggle", { title: task.title }),
      })
      .closest("article");
    expect(within(card as HTMLElement).queryByText(details)).toBeNull();
  });

  it("meneruskan penanda parent ke kartu subtask di board", () => {
    const subtask: TaskItem = {
      ...task,
      id: "subtask-1",
      title: "Perbarui catatan rilis",
      parent_task_id: task.id,
      parent: { id: task.id, title: task.title },
    };
    render(
      <TaskBoard
        items={[task, subtask]}
        allTasks={[task, subtask]}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onDropTask={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    const label = t("tasks.subtasks.parent_label", { title: task.title });
    const parentCard = screen
      .getByRole("button", {
        name: t("tasks.details_toggle_subtasks", {
          title: task.title,
          count: "1",
        }),
      })
      .closest("article") as HTMLElement;
    const subtaskCard = screen
      .getByRole("button", {
        name: t("tasks.details_toggle", { title: subtask.title }),
      })
      .closest("article") as HTMLElement;

    expect(within(subtaskCard).getByText(label)).toBeTruthy();
    expect(within(parentCard).queryByText(label)).toBeNull();
  });
});
