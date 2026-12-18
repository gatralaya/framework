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
import { TaskList } from "./TaskList";
import type { TaskGroup, TaskItem, WorkspaceMember } from "../types";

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

function expandDefaultGroup(status: string) {
  const expandButton = screen.queryByRole("button", {
    name: t("tasks.expand_status", {
      status: t(`tasks.status.${status}`),
    }),
  });
  if (expandButton) fireEvent.click(expandButton);
}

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
});

describe("TaskList", () => {
  it("memulai dengan grup Todo terbuka dan grup lain tertutup", () => {
    const { container } = render(
      <TaskList
        items={[task]}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    expect(container.querySelectorAll("section > div[hidden]")).toHaveLength(2);
    expect(screen.getByRole("article")).toBeTruthy();
  });

  it("menampilkan status tanpa hasil pencarian dan mempertahankan semua grup", () => {
    render(
      <TaskList
        items={[]}
        searching
        searchEmpty
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    expect(screen.getByText(t("tasks.search.no_results"))).toBeTruthy();
    expect(screen.getAllByRole("heading", { level: 3 })).toHaveLength(3);
    expect(screen.queryByText(t("tasks.empty_status"))).toBeNull();
  });

  it("menampilkan timestamp lalu membuka modal untuk mengedit detail tugas", async () => {
    const onUpdateTask = vi.fn().mockResolvedValue(undefined);
    render(
      <TaskList
        items={[task]}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={onUpdateTask}
      />,
    );
    expandDefaultGroup("todo");

    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.details_toggle", { title: task.title }),
      }),
    );
    const dialog = await screen.findByRole("dialog");
    const title = screen.getByRole("button", {
      name: t("tasks.details_toggle", { title: task.title }),
    });
    const time = title.querySelector("time");
    expect(time?.getAttribute("dateTime")).toBe(task.created_at);
    expect(time?.textContent).toBeTruthy();
    expect(title.textContent).toContain("·");
    expect(screen.getByRole("heading", { name: task.title })).toBeTruthy();
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: t("tasks.details_edit_tab"),
      }),
    );
    fireEvent.change(screen.getByLabelText(t("tasks.details_label")), {
      target: { value: "Bahas prioritas dan susun jadwal." },
    });
    fireEvent.change(screen.getByLabelText(t("tasks.title_label")), {
      target: { value: "Rencana mingguan revisi" },
    });
    fireEvent.click(
      within(dialog).getByRole("button", { name: t("tasks.details_save") }),
    );

    await waitFor(() =>
      expect(onUpdateTask).toHaveBeenCalledWith(task, {
        title: "Rencana mingguan revisi",
        details: "Bahas prioritas dan susun jadwal.",
        started_at: new Date("2026-12-01T10:00:00Z").toISOString(),
        due_date: null,
      }),
    );
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  });

  it("tidak menampilkan ringkasan detail pada item daftar", () => {
    const details = "Bahas prioritas dan susun jadwal.";
    const { container } = render(
      <TaskList
        items={[{ ...task, details }]}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    const item = container.querySelector("article");
    expect(item).toBeTruthy();
    expect(item?.className).not.toContain("max-w-xs");
    expect(within(item as HTMLElement).getByText(task.title)).toBeTruthy();
    expect(within(item as HTMLElement).queryByText(details)).toBeNull();
  });

  it("menampilkan pratinjau Markdown dari draft tanpa menghapus teks saat kembali mengedit", async () => {
    render(
      <TaskList
        items={[task]}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn()}
      />,
    );
    expandDefaultGroup("todo");

    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.details_toggle", { title: task.title }),
      }),
    );
    const dialog = await screen.findByRole("dialog");
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: t("tasks.details_edit_tab"),
      }),
    );
    const textarea = within(dialog).getByLabelText(t("tasks.details_label"));
    fireEvent.change(textarea, {
      target: { value: "## Catatan\n\n**Prioritas**" },
    });
    fireEvent.click(
      within(dialog).getByRole("tab", { name: t("tasks.details_preview") }),
    );

    expect(
      within(dialog).getByRole("heading", { name: "Catatan" }),
    ).toBeTruthy();
    expect(within(dialog).getByText("Prioritas").tagName).toBe("STRONG");

    const editTab = within(dialog).getByRole("tab", { name: t("tasks.details_write") });
    fireEvent.click(editTab);
    expect(
      within(dialog).getByLabelText(t("tasks.details_label")),
    ).toHaveProperty("value", "## Catatan\n\n**Prioritas**");

    fireEvent.keyDown(editTab, { key: "ArrowRight" });
    const previewTab = within(dialog).getByRole("tab", {
      name: t("tasks.details_preview"),
    });
    expect(document.activeElement).toBe(previewTab);
    expect(previewTab.getAttribute("aria-selected")).toBe("true");
  });

  it("membuka modal Markdown untuk menambah task ke kelompok yang dipilih", async () => {
    const onAddTask = vi.fn().mockResolvedValue(true);
    render(
      <TaskList
        items={[task]}
        busy={false}
        onAddTask={onAddTask}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    const addButton = screen.getByRole("button", {
      name: t("tasks.add_to_status", {
        status: t("tasks.status.todo"),
      }),
    });
    fireEvent.click(addButton);
    const dialog = await screen.findByRole("dialog", {
      name: t("tasks.add_to_status", {
        status: t("tasks.status.todo"),
      }),
    });
    fireEvent.change(within(dialog).getByLabelText(t("tasks.title_label")), {
      target: { value: "Tugas backlog" },
    });
    fireEvent.change(
      within(dialog).getByLabelText(t("tasks.details_label")),
      { target: { value: "## Catatan selesai" } },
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
        "Tugas backlog",
        "todo",
        "## Catatan selesai",
        new Date("2026-12-10T12:15:00").toISOString(),
        new Date("2026-12-12T16:30:00").toISOString(),
      ),
    );
  });

  it("tidak memakai username login saat namespace pemilik workspace belum tersedia", async () => {
    render(
      <TaskList
        items={[]}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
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
        files: [new File(["data"], "list.txt", { type: "text/plain" })],
        getData: () => "",
      },
    });
    expect(details.value).toBe("");
  });

  it("membuat task tanpa waktu mulai", async () => {
    const onAddTask = vi.fn().mockResolvedValue(true);
    render(
      <TaskList
        items={[]}
        busy={false}
        onAddTask={onAddTask}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.add_to_status", { status: t("tasks.status.todo") }),
      }),
    );
    const dialog = await screen.findByRole("dialog");
    fireEvent.change(within(dialog).getByLabelText(t("tasks.title_label")), {
      target: { value: "Belum dimulai" },
    });
    fireEvent.click(within(dialog).getByRole("button", { name: t("tasks.add") }));

    await waitFor(() =>
      expect(onAddTask).toHaveBeenCalledWith(
        "Belum dimulai",
        "todo",
        "",
        null,
        null,
      ),
    );
  });

  it("hanya menyediakan aksi archive untuk task yang sudah done", () => {
    const doneTask: TaskItem = {
      ...task,
      id: "task-done",
      title: "Sudah selesai",
      status: "done",
    };
    const onArchive = vi.fn();
    render(
      <TaskList
        items={[task, doneTask]}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={onArchive}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn()}
      />,
    );
    expandDefaultGroup("todo");
    expandDefaultGroup("done");

    expect(
      screen.queryByRole("button", {
        name: t("tasks.archive.archive_task", { title: task.title }),
      }),
    ).toBeNull();
    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.archive.archive_task", { title: doneTask.title }),
      }),
    );
    expect(onArchive).toHaveBeenCalledWith(doneTask.id);
  });

  it("menempatkan kontrol urut dan kolaps setelah tombol tambah", () => {
    render(
      <TaskList
        items={[]}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    const heading = screen.getByRole("heading", {
      name: t("tasks.status.todo"),
    });
    const header = heading.closest("header");
    const buttons = Array.from(header?.querySelectorAll("button") ?? []);
    expect(buttons[0]?.getAttribute("aria-label")).toBe(
      t("tasks.add_to_status", { status: t("tasks.status.todo") }),
    );
    expect(buttons[0]?.textContent?.trim()).toBe(
      `+ ${t("tasks.create_task")}`,
    );
    expect(buttons[0]?.className).not.toContain("border");
    expect(buttons[1]?.getAttribute("aria-label")).toBe(
      t("tasks.groups.move_up"),
    );
    expect(buttons[2]?.getAttribute("aria-label")).toBe(
      t("tasks.groups.move_down"),
    );
    expect(buttons[0]?.className).toContain("h-8");
    expect(buttons[0]?.parentElement?.className).toContain("gap-1.5");
    for (const button of buttons.slice(1)) {
      expect(button.className).toContain("h-8");
      expect(button.className).toContain("w-8");
    }
    expect(buttons[3]?.getAttribute("aria-label")).toBe(
      t("tasks.collapse_status", { status: t("tasks.status.todo") }),
    );
    expect(buttons[3]?.className).not.toContain("border");
    expect(buttons[3]?.querySelector("svg")).not.toBeNull();
    fireEvent.click(buttons[3]!);
    const expandButton = screen.getByRole("button", {
      name: t("tasks.expand_status", {
        status: t("tasks.status.todo"),
      }),
    });
    expect(expandButton.querySelector("svg")).not.toBeNull();
  });

  it("memindahkan grup ke atas dan bawah dari List", () => {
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
        id: "review",
        name: "Review",
        position: 1,
        is_done: false,
        is_default: false,
        created_at: "",
        updated_at: "",
      },
    ];
    const onMoveGroup = vi.fn();
    render(
      <TaskList
        items={[]}
        groups={groups}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onMoveGroup={onMoveGroup}
        onArchive={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    const todoSection = screen
      .getByRole("heading", { name: t("tasks.status.todo") })
      .closest("section")!;
    const reviewSection = screen
      .getByRole("heading", { name: "Review" })
      .closest("section")!;
    expect(
      within(todoSection).getByRole("button", {
        name: t("tasks.groups.move_up"),
      }),
    ).toHaveProperty("disabled", true);
    expect(
      within(reviewSection).getByRole("button", {
        name: t("tasks.groups.move_down"),
      }),
    ).toHaveProperty("disabled", true);

    fireEvent.click(
      within(todoSection).getByRole("button", {
        name: t("tasks.groups.move_down"),
      }),
    );
    fireEvent.click(
      within(reviewSection).getByRole("button", {
        name: t("tasks.groups.move_up"),
      }),
    );
    expect(onMoveGroup).toHaveBeenNthCalledWith(1, "todo", 1);
    expect(onMoveGroup).toHaveBeenNthCalledWith(2, "review", 0);
  });

  it("mengurutkan ulang grup List dengan handle seret", () => {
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
        id: "review",
        name: "Review",
        position: 1,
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
      <TaskList
        items={[]}
        groups={groups}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onMoveGroup={onMoveGroup}
        onArchive={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    const todoSection = screen
      .getByRole("heading", { name: t("tasks.status.todo") })
      .closest("section")!;
    const reviewSection = screen
      .getByRole("heading", { name: "Review" })
      .closest("section")!;
    const dragHandle = within(todoSection).getByTitle(t("tasks.groups.drag"));

    expect(dragHandle.getAttribute("draggable")).toBe("true");
    fireEvent.dragStart(dragHandle, { dataTransfer });
    fireEvent.dragOver(reviewSection, { dataTransfer });
    fireEvent.drop(reviewSection, { dataTransfer });

    expect(onMoveGroup).toHaveBeenCalledWith("todo", 1);
  });

  it("menyediakan perubahan status dan pengurutan yang dapat dioperasikan dengan keyboard", () => {
    const second = { ...task, id: "task-2", title: "Berikutnya", position: 1 };
    const onStatusChange = vi.fn();
    const onMove = vi.fn();
    render(
      <TaskList
        items={[task, second]}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={onStatusChange}
        onMove={onMove}
        onArchive={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );
    expandDefaultGroup("todo");

    const articles = screen.getAllByRole("article");
    expect(articles).toHaveLength(2);
    expect(articles[0]?.querySelector("time")?.getAttribute("datetime")).toBe(
      task.created_at,
    );
    const firstItemButtons = Array.from(
      articles[0]?.querySelectorAll("button") ?? [],
    );
    expect(firstItemButtons[0]?.getAttribute("aria-label")).toBe(
      t("tasks.details_toggle", { title: task.title }),
    );
    expect(firstItemButtons[1]?.getAttribute("aria-label")).toBe(
      t("tasks.delete_aria", { title: task.title }),
    );
    expect(firstItemButtons[2]?.getAttribute("aria-label")).toBe(
      t("tasks.move_status", { title: task.title }),
    );
    expect(articles[0]?.parentElement?.className).toBe("space-y-2.5");
    expect(articles[0]?.parentElement).toBe(articles[1]?.parentElement);
    expect(articles[0]?.className).toContain("rounded");
    expect(articles[0]?.className).toContain("border-slate-200");
    const groupSection = articles[0]?.closest("section");
    expect(groupSection?.className).toBe("space-y-2.5");
    expect(groupSection?.parentElement?.className).toBe("space-y-5");
    expect(groupSection?.querySelector("header")?.className).toContain(
      "bg-slate-100",
    );
    expect(groupSection?.querySelector("header")?.className).toContain(
      "border-slate-200",
    );
    expect(groupSection?.querySelector("header")?.className).toContain(
      "rounded",
    );

    const statusTrigger = screen.getByRole("button", {
      name: t("tasks.move_status", { title: task.title }),
    });
    expect(statusTrigger.className).toContain("border-slate-200");
    fireEvent.click(statusTrigger);
    expect(screen.getByRole("menu").className).toContain("left-0");
    const todoOption = screen.getByRole("menuitemradio", {
      name: t("tasks.status.short.todo"),
    });
    const inProgressOption = screen.getByRole("menuitemradio", {
      name: t("tasks.status.short.in_progress"),
    });
    expect(todoOption.getAttribute("aria-checked")).toBe("true");
    fireEvent.keyDown(todoOption, { key: "ArrowDown" });
    expect(document.activeElement).toBe(inProgressOption);
    fireEvent.click(inProgressOption);
    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.move_up", { title: second.title }),
      }),
    );
    expect(onStatusChange).toHaveBeenCalledWith(task, "in_progress");
    expect(onMove).toHaveBeenCalledWith(second, 0);

    fireEvent.click(statusTrigger);
    fireEvent.keyDown(todoOption, { key: "Escape" });
    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).toBe(statusTrigger);
  });

  it("menganimasikan kartu ketika urutannya berubah", () => {
    const second = { ...task, id: "task-2", title: "Berikutnya", position: 1 };
    const tops = new Map([
      [task.id, 0],
      [second.id, 40],
    ]);
    const rectSpy = vi
      .spyOn(HTMLElement.prototype, "getBoundingClientRect")
      .mockImplementation(function (this: HTMLElement) {
        const top = tops.get(this.dataset.taskId ?? "") ?? 0;
        return {
          x: 0,
          y: top,
          left: 0,
          right: 240,
          top,
          bottom: top + 36,
          width: 240,
          height: 36,
          toJSON: () => ({}),
        } as DOMRect;
      });
    const animateDescriptor = Object.getOwnPropertyDescriptor(
      HTMLElement.prototype,
      "animate",
    );
    const animate = vi.fn();
    Object.defineProperty(HTMLElement.prototype, "animate", {
      configurable: true,
      value: animate,
    });

    try {
      const props = {
        busy: false,
        onAddTask: vi.fn().mockResolvedValue(true),
        onStatusChange: vi.fn(),
        onMove: vi.fn(),
        onArchive: vi.fn(),
        onRemove: vi.fn(),
        onUpdateTask: vi.fn().mockResolvedValue(undefined),
      };
      const { rerender } = render(
        <TaskList items={[task, second]} {...props} />,
      );
      tops.set(task.id, 40);
      tops.set(second.id, 0);
      rerender(
        <TaskList
          items={[
            { ...second, position: 0 },
            { ...task, position: 1 },
          ]}
          {...props}
        />,
      );
      expect(animate).toHaveBeenCalledTimes(2);
    } finally {
      rectSpy.mockRestore();
      if (animateDescriptor) {
        Object.defineProperty(
          HTMLElement.prototype,
          "animate",
          animateDescriptor,
        );
      } else {
        Reflect.deleteProperty(HTMLElement.prototype, "animate");
      }
    }
  });

  it("menampilkan avatar assignee atau placeholder di samping dropdown status", () => {
    const members: WorkspaceMember[] = [
      {
        id: "user-1",
        email: "member@example.com",
        role: "member",
        joined_at: "2026-12-01T00:00:00Z",
      },
    ];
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
      <TaskList
        items={[assigned, unassigned]}
        members={members}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
        onAssign={vi.fn().mockResolvedValue(undefined)}
      />,
    );
    expandDefaultGroup("todo");

    expect(
      screen.getByRole("img", { name: "member@example.com" }),
    ).toBeTruthy();
    const assignedRow = screen
      .getByRole("button", {
        name: t("tasks.details_toggle", { title: "Sudah ditugaskan" }),
      })
      .closest("article");
    const unassignedRow = screen
      .getByRole("button", {
        name: t("tasks.details_toggle", { title: "Belum ditugaskan" }),
      })
      .closest("article");
    expect(within(assignedRow as HTMLElement).getByRole("img")).toBeTruthy();
    const placeholder = within(unassignedRow as HTMLElement).getByRole("img", {
      name: t("tasks.assignment.none"),
    });
    expect(placeholder.querySelector("svg")).toBeTruthy();

    const assignedAvatar = within(assignedRow as HTMLElement).getByRole("img");
    const assignee = within(assignedRow as HTMLElement).getByRole(
      "button",
      {
        name: t("tasks.assignment.change", {
          assignee: "member@example.com",
        }),
      },
    );
    const status = within(assignedRow as HTMLElement).getByRole(
      "button",
      { name: t("tasks.move_status", { title: "Sudah ditugaskan" }) },
    );
    expect(status.parentElement?.parentElement).toBe(
      assignee.parentElement?.parentElement,
    );
    expect(assignee.contains(assignedAvatar)).toBe(true);
  });

  it("meneruskan penanda parent ke baris subtask di list", () => {
    const subtask: TaskItem = {
      ...task,
      id: "subtask-1",
      title: "Perbarui catatan rilis",
      parent_task_id: task.id,
      parent: { id: task.id, title: task.title },
    };
    render(
      <TaskList
        items={[task, subtask]}
        allTasks={[task, subtask]}
        busy={false}
        onAddTask={vi.fn().mockResolvedValue(true)}
        onStatusChange={vi.fn()}
        onMove={vi.fn()}
        onArchive={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      />,
    );
    expandDefaultGroup("todo");

    const label = t("tasks.subtasks.parent_label", { title: task.title });
    const parentRow = screen
      .getByRole("button", {
        name: t("tasks.details_toggle_subtasks", {
          title: task.title,
          count: "1",
        }),
      })
      .closest("article") as HTMLElement;
    const subtaskRow = screen
      .getByRole("button", {
        name: t("tasks.details_toggle", { title: subtask.title }),
      })
      .closest("article") as HTMLElement;

    expect(within(subtaskRow).getByText(label)).toBeTruthy();
    expect(within(parentRow).queryByText(label)).toBeNull();
  });
});
