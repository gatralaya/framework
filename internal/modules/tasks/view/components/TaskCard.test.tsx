import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { getLang, t } from "../../../../modules/app/view/i18n";
import { TaskCard } from "./TaskCard";
import type { TaskItem, WorkspaceMember } from "../types";

const baseTask: TaskItem = {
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

const members: WorkspaceMember[] = [
  {
    id: "user-1",
    email: "member@example.com",
    role: "member",
    joined_at: "2026-12-01T00:00:00Z",
  },
  {
    id: "user-2",
    email: "other@example.com",
    role: "owner",
    joined_at: "2026-12-01T00:00:00Z",
  },
];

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
    Object.defineProperty(
      HTMLDialogElement.prototype,
      "showModal",
      showModalDescriptor,
    );
  } else {
    Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
  }
  if (closeDescriptor) {
    Object.defineProperty(
      HTMLDialogElement.prototype,
      "close",
      closeDescriptor,
    );
  } else {
    Reflect.deleteProperty(HTMLDialogElement.prototype, "close");
  }
  vi.unstubAllGlobals();
});

function renderCard(
  item: TaskItem,
  onAssign = vi.fn().mockResolvedValue(undefined),
  extra: Partial<Parameters<typeof TaskCard>[0]> = {},
) {
  render(
    <TaskCard
      item={item}
      members={members}
      busy={false}
      canMoveUp={false}
      canMoveDown={false}
      moveUpPosition={0}
      moveDownPosition={0}
      dropPosition={0}
      onStatusChange={vi.fn()}
      onMove={vi.fn()}
      onArchive={vi.fn()}
      onRemove={vi.fn()}
      onUpdateTask={vi.fn().mockResolvedValue(undefined)}
      onAssign={onAssign}
      {...extra}
    />,
  );
  return onAssign;
}

async function openDetails() {
  fireEvent.click(
    screen.getByRole("button", {
      name: t("tasks.details_toggle", { title: baseTask.title }),
    }),
  );
  return screen.findByRole("dialog", { name: baseTask.title });
}

describe("TaskCard assignment", () => {
  it("mengutamakan judul parent terbaru untuk label subtask", () => {
    const subtask: TaskItem = {
      ...baseTask,
      id: "subtask-1",
      title: "Tulis catatan rilis",
      parent_task_id: "parent-1",
      parent: { id: "parent-1", title: "Judul lama" },
    };
    renderCard(subtask, undefined, {
      allTasks: [{ ...baseTask, id: "parent-1", title: "Judul terbaru" }],
    });

    expect(
      screen.getByText(
        t("tasks.subtasks.parent_label", { title: "Judul terbaru" }),
      ),
    ).toBeTruthy();
  });

  it("menampilkan jumlah subtask di samping judul parent", () => {
    const children: TaskItem[] = [
      { ...baseTask, id: "child-1", parent_task_id: baseTask.id },
      { ...baseTask, id: "child-2", parent_task_id: baseTask.id },
    ];
    renderCard(baseTask, undefined, { allTasks: children });

    expect(
      screen.getByText(
        t("tasks.subtasks.card_count_many", {
          count: String(children.length),
        }),
      ),
    ).toBeTruthy();
    expect(
      screen.getByRole("button", {
        name: t("tasks.details_toggle_subtasks", {
          title: baseTask.title,
          count: String(children.length),
        }),
      }),
    ).toBeTruthy();
  });

  it("menjelaskan saat simpan dinonaktifkan karena belum ada perubahan", async () => {
    renderCard(baseTask);
    const dialog = await openDetails();
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: t("tasks.details_edit_tab"),
      }),
    );
    const save = within(dialog).getByRole("button", {
      name: t("tasks.details_save"),
    }) as HTMLButtonElement;

    expect(save.disabled).toBe(true);
    expect(
      within(dialog).getByRole("status").textContent,
    ).toBe(t("tasks.details_no_changes"));

    fireEvent.change(within(dialog).getByLabelText(t("tasks.title_label")), {
      target: { value: "Rencana mingguan terbaru" },
    });

    expect(save.disabled).toBe(false);
    expect(
      within(dialog).queryByText(t("tasks.details_no_changes")),
    ).toBeNull();
  });

  it("menambah subtask tanpa mengirim form edit parent", async () => {
    const onAddSubtask = vi.fn().mockResolvedValue(true);
    const onUpdateTask = vi.fn().mockResolvedValue(undefined);
    renderCard(baseTask, undefined, {
      onAddSubtask,
      onUpdateTask,
    });

    const dialog = await openDetails();
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: t("tasks.details_edit_tab"),
      }),
    );
    const addTitle = within(dialog).getByLabelText(
      t("tasks.subtasks.new_title"),
    );
    fireEvent.change(addTitle, { target: { value: "Tulis catatan rilis" } });
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: t("tasks.subtasks.add"),
      }),
    );

    await waitFor(() =>
      expect(onAddSubtask).toHaveBeenCalledWith(
        baseTask,
        "Tulis catatan rilis",
        null,
      ),
    );
    expect(onUpdateTask).not.toHaveBeenCalled();

    const forms = dialog.querySelectorAll("form");
    expect(
      Array.from(forms).every((form) => !form.parentElement?.closest("form")),
    ).toBe(true);
  });

  it("menyembunyikan caret avatar sampai hover atau fokus", () => {
    renderCard(baseTask);
    const trigger = screen.getByRole("button", {
      name: t("tasks.assignment.change", {
        assignee: t("tasks.assignment.none"),
      }),
    });
    const caret = trigger.querySelector(":scope > svg");

    expect(caret?.classList.contains("opacity-0")).toBe(true);
    expect(caret?.classList.contains("group-hover:opacity-100")).toBe(true);
    expect(caret?.classList.contains("group-focus-visible:opacity-100")).toBe(
      true,
    );
  });

  it("mengubah assignee langsung dari avatar kartu", async () => {
    const onAssign = renderCard(baseTask);
    const trigger = screen.getByRole("button", {
      name: t("tasks.assignment.change", {
        assignee: t("tasks.assignment.none"),
      }),
    });

    fireEvent.click(trigger);
    const option = screen.getByRole("menuitemradio", {
      name: "other@example.com",
    });
    expect(option.className).toContain("text-left");
    fireEvent.click(option);

    await waitFor(() =>
      expect(onAssign).toHaveBeenCalledWith(
        expect.objectContaining({ id: baseTask.id }),
        "user-2",
      ),
    );
  });

  it("menampilkan error saat assignment dari avatar gagal", async () => {
    const onAssign = vi.fn().mockRejectedValue(new Error("assign gagal"));
    renderCard(baseTask, onAssign);
    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.assignment.change", {
          assignee: t("tasks.assignment.none"),
        }),
      }),
    );
    fireEvent.click(
      screen.getByRole("menuitemradio", { name: "other@example.com" }),
    );

    expect(await screen.findByRole("alert")).toHaveProperty(
      "textContent",
      "assign gagal",
    );
    const avatar = screen
      .getByRole("button", {
        name: t("tasks.assignment.change", {
          assignee: t("tasks.assignment.none"),
        }),
      })
      .querySelector('[role="img"]');
    expect(avatar?.getAttribute("aria-label")).toBe(
      t("tasks.assignment.none"),
    );
  });

  it("menampilkan waktu relatif untuk metadata di modal", () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date("2026-12-01T11:00:00Z"));

    try {
      renderCard({
        ...baseTask,
        assignee: { id: "user-1", email: "member@example.com" },
        assigned_by: { id: "user-2", email: "owner@example.com" },
        assigned_at: "2026-12-01T10:00:00Z",
      });
      fireEvent.click(
        screen.getByRole("button", {
          name: t("tasks.details_toggle", { title: baseTask.title }),
        }),
      );
      const dialog = screen.getByRole("dialog", { name: baseTask.title });
      const relativeDate = new Intl.RelativeTimeFormat(getLang(), {
        numeric: "auto",
      }).format(-1, "hour");

      expect(
        within(dialog).getByText(
          t("tasks.created_at", { date: relativeDate }),
        ),
      ).toBeTruthy();
      expect(
        within(dialog).getByText(
          t("tasks.assignment.assigned_by", {
            email: "owner@example.com",
            date: relativeDate,
          }),
        ),
      ).toBeTruthy();
    } finally {
      cleanup();
      vi.useRealTimers();
    }
  });

  it("menampilkan assignee, pemberi assignment, dan waktu pada detail", async () => {
    renderCard({
      ...baseTask,
      assignee: { id: "user-1", email: "member@example.com" },
      assigned_by: { id: "user-2", email: "owner@example.com" },
      assigned_at: "2026-12-07T03:00:00Z",
    });
    const dialog = await openDetails();

    expect(
      within(dialog).getByRole("button", {
        name: t("tasks.assignment.change", {
          assignee: "member@example.com",
        }),
      }),
    ).toBeTruthy();
    expect(
      within(
        within(dialog).getByRole("button", {
          name: t("tasks.assignment.change", {
            assignee: "member@example.com",
          }),
        }),
      ).getByRole("img", { name: "member@example.com" }),
    ).toBeTruthy();
    expect(
      within(dialog).getAllByRole("img", { name: "member@example.com" }),
    ).toHaveLength(1);
    expect(within(dialog).getByText(/owner@example\.com/)).toBeTruthy();
    const separators = within(dialog).getAllByText("·");
    const assignmentButton = within(dialog).getByRole("button", {
      name: t("tasks.assignment.change", {
        assignee: "member@example.com",
      }),
    });
    const statusButton = within(dialog).getByRole("button", {
      name: t("tasks.move_status", { title: baseTask.title }),
    });
    const assignedBy = within(dialog).getByText(/owner@example\.com/);
    const createdAt = dialog.querySelector(
      `time[datetime="${baseTask.created_at}"]`,
    );
    expect(separators).toHaveLength(2);
    expect(statusButton.className).toContain("!h-7");
    expect(assignmentButton.className).toContain("!h-7");
    expect(createdAt).toBeTruthy();
    expect(createdAt?.parentElement?.firstElementChild?.contains(statusButton))
      .toBe(true);
    expect(
      statusButton.compareDocumentPosition(assignmentButton) &
        Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    expect(
      assignmentButton.compareDocumentPosition(createdAt!) &
        Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    expect(separators[1]?.parentElement?.contains(assignedBy)).toBe(true);
    expect(
      within(dialog).getByRole("button", {
        name: t("tasks.assignment.change", {
          assignee: "member@example.com",
        }),
      }),
    ).toBeTruthy();
  });

  it("mengubah status tugas langsung dari header modal", async () => {
    const onStatusChange = vi.fn();
    renderCard(baseTask, vi.fn(), { onStatusChange });
    const dialog = await openDetails();

    fireEvent.click(
      within(dialog).getByRole("button", {
        name: t("tasks.move_status", { title: baseTask.title }),
      }),
    );
    fireEvent.click(
      within(dialog).getByRole("menuitemradio", {
        name: t("tasks.status.short.done"),
      }),
    );

    expect(onStatusChange).toHaveBeenCalledWith(baseTask, "done");
  });

  it("mengunci status task Backlog di kartu dan modal detail", async () => {
    const backlogTask = { ...baseTask, sprint_id: null };
    renderCard(backlogTask);

    const cardStatus = screen.getByRole("button", {
      name: t("tasks.move_status", { title: backlogTask.title }),
    });
    expect(cardStatus).toHaveProperty("disabled", true);
    fireEvent.click(cardStatus);
    expect(screen.queryByRole("menu")).toBeNull();

    const dialog = await openDetails();
    expect(
      within(dialog).getByRole("button", {
        name: t("tasks.move_status", { title: backlogTask.title }),
      }),
    ).toHaveProperty("disabled", true);
  });

  it("tidak menampilkan avatar di modal edit saat tanpa assignment", async () => {
    renderCard(baseTask);
    const dialog = await openDetails();

    expect(
      within(dialog).queryByRole("img", { name: "member@example.com" }),
    ).toBeNull();
  });

  it("mengubah dan menghapus assignee lewat kontrol aksesibel", async () => {
    const onAssign = renderCard(baseTask);
    let dialog = await openDetails();
    const dropdown = within(dialog).getByRole("button", {
      name: t("tasks.assignment.change", {
        assignee: t("tasks.assignment.none"),
      }),
    });

    fireEvent.click(dropdown);
    fireEvent.click(
      within(dialog).getByRole("menuitemradio", { name: "other@example.com" }),
    );
    await waitFor(() =>
      expect(onAssign).toHaveBeenCalledWith(
        expect.objectContaining({ id: "task-1" }),
        "user-2",
      ),
    );

    cleanup();
    const assignedOnAssign = renderCard({
      ...baseTask,
      assignee: { id: "user-1", email: "member@example.com" },
      assigned_by: { id: "user-2", email: "owner@example.com" },
      assigned_at: "2026-12-07T03:00:00Z",
    });
    dialog = await openDetails();
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: t("tasks.assignment.change", {
          assignee: "member@example.com",
        }),
      }),
    );
    fireEvent.click(
      within(dialog).getByRole("menuitemradio", {
        name: t("tasks.assignment.none"),
      }),
    );
    await waitFor(() =>
      expect(assignedOnAssign).toHaveBeenCalledWith(
        expect.objectContaining({ id: "task-1" }),
        null,
      ),
    );
  });

  it("menampilkan error dan tidak mengubah assignment saat API gagal", async () => {
    const onAssign = vi.fn().mockRejectedValue(new Error("assign gagal"));
    renderCard(
      {
        ...baseTask,
        assignee: { id: "user-1", email: "member@example.com" },
        assigned_by: { id: "user-2", email: "owner@example.com" },
        assigned_at: "2026-12-07T03:00:00Z",
      },
      onAssign,
    );
    const dialog = await openDetails();
    const dropdown = within(dialog).getByRole("button", {
      name: t("tasks.assignment.change", {
        assignee: "member@example.com",
      }),
    });
    fireEvent.click(dropdown);
    fireEvent.click(
      within(dialog).getByRole("menuitemradio", { name: "other@example.com" }),
    );

    expect(await within(dialog).findByRole("alert")).toHaveProperty(
      "textContent",
      "assign gagal",
    );
    expect(
      within(dropdown).getByRole("img", { name: "member@example.com" }),
    ).toBeTruthy();
    expect(within(dialog).getByText(/owner@example\.com/)).toBeTruthy();
  });
});

describe("TaskCard board header", () => {
  it("places the delete button at the top-right of each board card", () => {
    renderCard(baseTask);
    const article = document.querySelector<HTMLElement>(
      `[data-task-id="${baseTask.id}"]`,
    );
    if (!article) throw new Error("task card not rendered");

    const title = within(article).getByRole("button", {
      name: t("tasks.details_toggle", { title: baseTask.title }),
    });
    const deleteButton = within(article).getByRole("button", {
      name: t("tasks.delete_aria", { title: baseTask.title }),
    });

    expect(deleteButton.parentElement).toBe(title.parentElement?.parentElement);
    expect(deleteButton.parentElement?.className).toContain("items-start");
    expect(deleteButton.className).toContain("-mt-1");
  });

  it("menampilkan waktu relatif dan memperbaruinya saat berlalu satu menit", () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date(baseTask.created_at));

    try {
      renderCard(baseTask);
      const timestamp = screen.getByRole("button", {
        name: t("tasks.details_toggle", { title: baseTask.title }),
      }).querySelector("time");
      const relativeTime = new Intl.RelativeTimeFormat(getLang(), {
        numeric: "auto",
      });

      expect(timestamp?.textContent).toBe(relativeTime.format(0, "second"));
      act(() => vi.advanceTimersByTime(60_000));
      expect(timestamp?.textContent).toBe(relativeTime.format(-1, "minute"));
    } finally {
      cleanup();
      vi.useRealTimers();
    }
  });

  it("menampilkan judul dan tanggal inline dengan separator yang dapat membungkus", () => {
    renderCard(baseTask);
    const title = screen.getByRole("button", {
      name: t("tasks.details_toggle", { title: baseTask.title }),
    });
    const timestamp = title.querySelector("time");

    expect(title.className).toContain("inline-block");
    expect(title.className).toContain("max-w-full");
    expect(title.textContent).toContain("·");
    expect(timestamp).toBeTruthy();
    expect(timestamp?.className).toContain("w-fit");
  });
});

describe("TaskCard modal layout", () => {
  it("does not use the logged-in username when the workspace owner is unavailable", async () => {
    renderCard(baseTask, vi.fn(), {
      members: [
        {
          id: "user-1",
          email: "member@example.com",
          role: "member",
          joined_at: "2026-12-01T00:00:00Z",
        },
      ],
      username: "member@example.com",
      workspaceID: "workspace-1",
    });
    const dialog = await openDetails();
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: t("tasks.details_edit_tab"),
      }),
    );
    const details = within(dialog).getByLabelText(
      t("tasks.details_label"),
    ) as HTMLTextAreaElement;

    expect(
      within(dialog).queryByLabelText(t("tasks.attachments.choose")),
    ).toBeNull();
    fireEvent.drop(details, {
      dataTransfer: {
        types: ["Files"],
        files: [new File(["data"], "task.txt", { type: "text/plain" })],
      },
    });
    expect(details.value).toBe(baseTask.title);
  });

  it("uses the workspace owner's namespace when editing task attachments", async () => {
    renderCard(baseTask, vi.fn(), {
      username: "member@example.com",
      workspaceID: "workspace-1",
    });
    const dialog = await openDetails();
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: t("tasks.details_edit_tab"),
      }),
    );
    const details = within(dialog).getByLabelText(
      t("tasks.details_label"),
    );
    fireEvent.drop(details, {
      dataTransfer: {
        types: ["Files"],
        files: [new File(["data"], "task.txt", { type: "text/plain" })],
      },
    });

    expect((details as HTMLTextAreaElement).value).toMatch(
      /\/other%40example\.com\/api\/tasks\/attachments\/workspace-1\/[^/]+\/task\.txt/,
    );
  });

  it("uploads task attachments before updating the task", async () => {
    const onUpdateTask = vi.fn().mockResolvedValue(undefined);
    const fetchMock = vi.fn((path: string) => {
      const attachmentID =
        path.match(/attachments\/workspace-1\/([^/]+)\//)?.[1] ?? "";
      return Promise.resolve({
        ok: true,
        json: () =>
          Promise.resolve({
            attachment: {
              id: attachmentID,
              workspace_id: "workspace-1",
              filename: "task.txt",
              url: path,
              content_type: "text/plain",
              size: 4,
              created_at: "2026-12-15T00:00:00Z",
            },
          }),
      });
    });
    vi.stubGlobal("fetch", fetchMock);
    renderCard(baseTask, vi.fn(), {
      username: "member@example.com",
      workspaceID: "workspace-1",
      onUpdateTask,
    });
    const dialog = await openDetails();
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: t("tasks.details_edit_tab"),
      }),
    );
    const details = within(dialog).getByLabelText(
      t("tasks.details_label"),
    ) as HTMLTextAreaElement;
    fireEvent.drop(details, {
      dataTransfer: {
        types: ["Files"],
        files: [new File(["data"], "task.txt", { type: "text/plain" })],
      },
    });
    const actualAttachmentID =
      details.value.match(/attachments\/workspace-1\/([^/]+)\//)?.[1];
    expect(actualAttachmentID).toBeTruthy();

    fireEvent.click(
      within(dialog).getByRole("button", { name: t("tasks.details_save") }),
    );

    await waitFor(() => expect(onUpdateTask).toHaveBeenCalledOnce());
    const attachmentCallIndex = fetchMock.mock.calls.findIndex(([path]) =>
      String(path).includes("/api/tasks/attachments/"),
    );
    expect(attachmentCallIndex).toBeGreaterThanOrEqual(0);
    expect(fetchMock.mock.invocationCallOrder[attachmentCallIndex]).toBeLessThan(
      onUpdateTask.mock.invocationCallOrder[0]!,
    );
    expect(onUpdateTask).toHaveBeenCalledWith(
      expect.objectContaining({ id: baseTask.id }),
      expect.objectContaining({
        details: expect.stringContaining(
          `/other%40example.com/api/tasks/attachments/workspace-1/${actualAttachmentID}/task.txt`,
        ),
      }),
    );
  });

  it("does not update a task when its attachment upload fails", async () => {
    const onUpdateTask = vi.fn().mockResolvedValue(undefined);
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        ok: false,
        json: () => Promise.resolve({ error: "Upload failed" }),
      }),
    );
    renderCard(baseTask, vi.fn(), {
      username: "member@example.com",
      workspaceID: "workspace-1",
      onUpdateTask,
    });
    const dialog = await openDetails();
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: t("tasks.details_edit_tab"),
      }),
    );
    fireEvent.drop(
      within(dialog).getByLabelText(t("tasks.details_label")),
      {
        dataTransfer: {
          types: ["Files"],
          files: [new File(["data"], "task.txt", { type: "text/plain" })],
        },
      },
    );

    fireEvent.click(
      within(dialog).getByRole("button", { name: t("tasks.details_save") }),
    );

    await waitFor(() =>
      expect(
        within(dialog)
          .getAllByRole("alert")
          .some((alert) => alert.textContent?.includes("Upload failed")),
      ).toBe(true),
    );
    expect(onUpdateTask).not.toHaveBeenCalled();
    expect(screen.getByRole("dialog")).toBeTruthy();
  });

  it("uses the task title as default detail in View and keeps subtask creation in Edit", async () => {
    renderCard(baseTask, vi.fn(), { onAddSubtask: vi.fn() });
    const dialog = await openDetails();

    expect(
      within(dialog).getByRole("heading", {
        name: t("tasks.details_label"),
      }),
    ).toBeTruthy();
    expect(within(dialog).getAllByText(baseTask.title).length).toBeGreaterThan(1);
    expect(
      within(dialog).queryByText(t("tasks.subtasks.title")),
    ).toBeNull();
    expect(
      within(dialog).queryByText(t("tasks.subtasks.empty")),
    ).toBeNull();

    fireEvent.click(
      within(dialog).getByRole("button", {
        name: t("tasks.details_edit_tab"),
      }),
    );
    expect(within(dialog).getByText(t("tasks.subtasks.title"))).toBeTruthy();
    expect(
      within(dialog).getByLabelText(t("tasks.subtasks.new_title")),
    ).toBeTruthy();
  });

  it("opens task details in read-only mode and shows forms in the Edit tab", async () => {
    const onUpdateTask = vi.fn().mockResolvedValue(undefined);
    const child = {
      ...baseTask,
      id: "child-1",
      title: "Siapkan bahan",
      parent_task_id: baseTask.id,
    };
    renderCard({
      ...baseTask,
      details: "# Catatan\n\n**Markdown**",
      due_date: "2026-12-03T10:00:00Z",
    }, vi.fn(), {
      allTasks: [child],
      onAddSubtask: vi.fn(),
      onUpdateTask,
    });

    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.details_toggle_subtasks", {
          title: baseTask.title,
          count: "1",
        }),
      }),
    );
    const dialog = await screen.findByRole("dialog", {
      name: baseTask.title,
    });
    const modeToggle = within(dialog).getByRole("button", {
      name: t("tasks.details_edit_tab"),
    });
    expect(modeToggle.getAttribute("aria-pressed")).toBe("false");
    expect(
      within(dialog).getByRole("heading", { name: baseTask.title }),
    ).toBeTruthy();
    expect(
      within(
        within(dialog).getByRole("heading", { name: baseTask.title })
          .parentElement!,
      ).getByRole("button", { name: t("tasks.details_edit_tab") }),
    ).toBeTruthy();
    expect(within(dialog).queryByRole("tablist")).toBeNull();
    expect(
      within(
        dialog,
      ).getByRole("tabpanel", { name: t("tasks.details_view_tab") })
        .querySelector("h2"),
    ).toBeNull();
    expect(within(dialog).getByRole("heading", { name: "Catatan" })).toBeTruthy();
    expect(within(dialog).getByText("Markdown").tagName).toBe("STRONG");
    expect(within(dialog).getByText("Siapkan bahan")).toBeTruthy();
    expect(within(dialog).queryByLabelText(t("tasks.title_label"))).toBeNull();
    expect(
      within(dialog).queryByLabelText(t("tasks.started_at_label")),
    ).toBeNull();
    expect(
      within(dialog).queryByRole("button", { name: t("tasks.details_save") }),
    ).toBeNull();
    expect(
      within(dialog).queryByRole("button", {
        name: t("tasks.subtasks.add"),
      }),
    ).toBeNull();

    fireEvent.click(
      within(dialog).getByRole("button", {
        name: t("tasks.details_edit_tab"),
      }),
    );
    expect(
      within(dialog)
        .getByRole("button", { name: t("tasks.details_view_tab") })
        .getAttribute("aria-pressed"),
    ).toBe("true");
    expect(document.getElementById(`task-title-${baseTask.id}`)).toBeTruthy();
    expect(
      document.getElementById(`task-started-at-${baseTask.id}`),
    ).toBeTruthy();
    expect(
      within(dialog).getByLabelText(t("tasks.subtasks.new_title")),
    ).toBeTruthy();
    expect(
      within(dialog).getByRole("tab", { name: t("tasks.details_preview") }),
    ).toBeTruthy();
    expect(
      within(dialog).getByRole("button", { name: t("tasks.details_save") }),
    ).toBeTruthy();

    fireEvent.change(document.getElementById(`task-title-${baseTask.id}`)!, {
      target: { value: "Rencana baru" },
    });
    expect(
      within(dialog).getByRole("heading", { name: "Rencana baru" }),
    ).toBeTruthy();
    fireEvent.click(
      within(dialog).getByRole("tab", { name: t("tasks.details_write") }),
    );
    fireEvent.change(
      document.getElementById(`task-details-${baseTask.id}`)!,
      { target: { value: "Detail baru" } },
    );
    fireEvent.click(
      within(dialog).getByRole("button", { name: t("tasks.details_save") }),
    );
    await waitFor(() =>
      expect(onUpdateTask).toHaveBeenCalledWith(
        expect.objectContaining({ id: baseTask.id }),
        expect.objectContaining({
          title: "Rencana baru",
          details: "Detail baru",
          due_date: expect.any(String),
        }),
      ),
    );
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  });

  it("uses task-main layout for top-level edit and leaves subtask edit unchanged", async () => {
    renderCard(baseTask);
    const topLevelDialog = await openDetails();
    expect(topLevelDialog.className).toContain("h-[90dvh]");
    expect(topLevelDialog.className).toContain("sm:h-[calc(100dvh-3rem)]");

    cleanup();
    renderCard(
      { ...baseTask, parent_task_id: "parent-1", parent: { id: "parent-1", title: "Parent" } },
    );
    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.details_toggle", { title: baseTask.title }),
      }),
    );
    const subtaskDialog = await screen.findByRole("dialog", {
      name: baseTask.title,
    });
    expect(subtaskDialog.classList.contains("h-[90dvh]")).toBe(false);
  });
});

describe("TaskCard shared card layout", () => {
  it("places schedule information below the task title", () => {
    renderCard(baseTask);
    const article = document.querySelector<HTMLElement>(
      `[data-task-id="${baseTask.id}"]`,
    );
    if (!article) throw new Error("task card not rendered");

    const title = within(article).getByRole("button", {
      name: t("tasks.details_toggle", { title: baseTask.title }),
    });
    const startedAt = article.querySelector(`time[datetime="${baseTask.started_at}"]`);

    expect(startedAt).toBeTruthy();
    expect(
      Boolean(title.compareDocumentPosition(startedAt!) & Node.DOCUMENT_POSITION_FOLLOWING),
    ).toBe(true);
  });

  it("keeps status and actions together below the full-width card title", () => {
    renderCard(baseTask);
    const article = document.querySelector<HTMLElement>(
      `[data-task-id="${baseTask.id}"]`,
    );
    if (!article) throw new Error("task card not rendered");

    const title = within(article).getByRole("button", {
      name: t("tasks.details_toggle", { title: baseTask.title }),
    });
    const deleteButton = within(article).getByRole("button", {
      name: t("tasks.delete_aria", { title: baseTask.title }),
    });
    const avatar = within(article).getByRole("img", {
      name: t("tasks.assignment.none"),
    });
    const status = within(article).getByRole("button", {
      name: t("tasks.move_status", { title: baseTask.title }),
    });
    const assignee = within(article).getByRole("button", {
      name: t("tasks.assignment.change", {
        assignee: t("tasks.assignment.none"),
      }),
    });
    const controls = status.parentElement?.parentElement?.nextElementSibling;

    expect(title.parentElement?.contains(status)).toBe(false);
    expect(controls).toBeTruthy();
    if (!(controls instanceof HTMLElement)) {
      throw new Error("task controls not rendered");
    }
    const moveUp = within(controls).getByRole("button", {
      name: t("tasks.move_up", { title: baseTask.title }),
    });
    expect(moveUp).toBeTruthy();
    expect(status.parentElement?.parentElement).toBe(
      assignee.parentElement?.parentElement,
    );
    expect(assignee.contains(avatar)).toBe(true);
    expect(title.parentElement?.contains(avatar)).toBe(false);
    expect(deleteButton.parentElement).toBe(title.parentElement?.parentElement);
    expect(controls.contains(deleteButton)).toBe(false);
  });
});

describe("TaskCard subtasks", () => {
  const parentLabel = t("tasks.subtasks.parent_label", {
    title: "Siapkan rilis",
  });

  it("menampilkan penanda dan judul parent pada kartu subtask", async () => {
    const addSubtask = vi.fn().mockResolvedValue(true);
    renderCard(
      {
        ...baseTask,
        id: "subtask-1",
        title: "Perbarui catatan rilis",
        parent_task_id: "parent-1",
        parent: { id: "parent-1", title: "Siapkan rilis" },
      },
      vi.fn().mockResolvedValue(undefined),
      { allTasks: [], onAddSubtask: addSubtask },
    );

    const article = document.querySelector<HTMLElement>(
      '[data-task-id="subtask-1"]',
    );
    if (!article) throw new Error("subtask card not rendered");
    expect(within(article).getByText(parentLabel)).toBeTruthy();
    expect(article.querySelector("[data-task-parent]")?.getAttribute("data-task-parent")).toBe(
      "parent-1",
    );

    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.details_toggle", { title: "Perbarui catatan rilis" }),
      }),
    );
    const dialog = await screen.findByRole("dialog", {
      name: "Perbarui catatan rilis",
    });
    expect(within(dialog).queryByText(t("tasks.subtasks.title"))).toBeNull();
    expect(
      within(dialog).queryByRole("button", { name: t("tasks.subtasks.add") }),
    ).toBeNull();
    expect(addSubtask).not.toHaveBeenCalled();
  });

  it("tidak menampilkan penanda parent pada task biasa", () => {
    renderCard(baseTask, vi.fn().mockResolvedValue(undefined), {
      allTasks: [],
      onAddSubtask: vi.fn().mockResolvedValue(true),
    });

    expect(screen.queryByText(parentLabel)).toBeNull();
    expect(document.querySelector("[data-task-parent]")).toBeNull();
  });

  it("menyediakan bagian subtask hanya pada modal parent", async () => {
    const addSubtask = vi.fn().mockResolvedValue(true);
    renderCard(baseTask, vi.fn().mockResolvedValue(undefined), {
      allTasks: [
        baseTask,
        {
          ...baseTask,
          id: "subtask-1",
          title: "Perbarui catatan rilis",
          parent_task_id: baseTask.id,
          parent: { id: baseTask.id, title: baseTask.title },
        },
      ],
      onAddSubtask: addSubtask,
    });

    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.details_toggle_subtasks", {
          title: baseTask.title,
          count: "1",
        }),
      }),
    );
    const dialog = await screen.findByRole("dialog", {
      name: baseTask.title,
    });
    expect(within(dialog).getByText(t("tasks.subtasks.title"))).toBeTruthy();
    expect(within(dialog).getByText("Perbarui catatan rilis")).toBeTruthy();
    expect(
      within(dialog).queryByRole("button", { name: t("tasks.subtasks.add") }),
    ).toBeNull();
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: t("tasks.details_edit_tab"),
      }),
    );
    expect(
      within(dialog).getByRole("button", { name: t("tasks.subtasks.add") }),
    ).toBeTruthy();
  });
});
