import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import type { ComponentProps } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { t } from "../../../../modules/app/view/i18n";
import { listTaskComments, uploadTaskAttachment } from "../api";
import type { TaskGroup, TaskItem, WorkspaceMember } from "../types";
import { TaskSubtasks } from "./TaskSubtasks";

vi.mock("../api", () => ({
  createTaskComment: vi.fn(),
  deleteTaskComment: vi.fn(),
  listTaskComments: vi.fn(),
  updateTaskComment: vi.fn(),
  uploadTaskAttachment: vi.fn(),
}));

const parent: TaskItem = {
  id: "parent-1",
  sprint_id: "sprint-1",
  title: "Siapkan rilis",
  details: "",
  status: "in_progress",
  position: 0,
  started_at: "2026-12-01T10:00:00Z",
  created_at: "2026-12-01T10:00:00Z",
  updated_at: "2026-12-01T10:00:00Z",
};

const subtasks: TaskItem[] = [
  {
    id: "sub-1",
    sprint_id: "sprint-1",
    title: "Tulis catatan rilis",
    details: "",
    status: "todo",
    position: 0,
    started_at: "2026-12-01T10:00:00Z",
    due_date: "2026-12-05T10:00:00Z",
    created_at: "2026-12-01T10:00:00Z",
    updated_at: "2026-12-01T10:00:00Z",
  },
  {
    id: "sub-2",
    sprint_id: "sprint-1",
    title: "Uji staging",
    details: "Detail lama",
    status: "done",
    position: 1,
    started_at: "2026-12-02T10:00:00Z",
    due_date: null,
    created_at: "2026-12-01T10:00:00Z",
    updated_at: "2026-12-01T10:00:00Z",
  },
  {
    id: "sub-3",
    sprint_id: "sprint-1",
    title: "Publikasikan",
    details: "",
    status: "done",
    position: 2,
    started_at: null,
    due_date: null,
    created_at: "2026-12-01T10:00:00Z",
    updated_at: "2026-12-01T10:00:00Z",
  },
];

const groups: TaskGroup[] = [
  {
    id: "todo",
    name: "todo",
    position: 0,
    is_done: false,
    is_default: true,
    created_at: "",
    updated_at: "",
  },
  {
    id: "in_progress",
    name: "in_progress",
    position: 1,
    is_done: false,
    is_default: true,
    created_at: "",
    updated_at: "",
  },
  {
    id: "done",
    name: "done",
    position: 2,
    is_done: true,
    is_default: true,
    created_at: "",
    updated_at: "",
  },
];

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
    Object.defineProperty(HTMLDialogElement.prototype, "close", closeDescriptor);
  } else {
    Reflect.deleteProperty(HTMLDialogElement.prototype, "close");
  }
});

function renderSubtasks(
  overrides: Partial<ComponentProps<typeof TaskSubtasks>> = {},
) {
  const callbacks = {
    onAdd: vi.fn().mockResolvedValue(true),
    onUpdate: vi.fn().mockResolvedValue(undefined),
    onStatusChange: vi.fn(),
    onAssign: vi.fn().mockResolvedValue(undefined),
    onRemove: vi.fn().mockResolvedValue(undefined),
  };
  render(
    <TaskSubtasks
      parent={parent}
      subtasks={subtasks}
      groups={groups}
      members={members}
      {...callbacks}
      {...overrides}
    />,
  );
  return { ...callbacks, ...overrides } as typeof callbacks;
}

function rowFor(id: string) {
  const row = document.querySelector<HTMLElement>(`[data-subtask-id="${id}"]`);
  if (!row) throw new Error(`subtask ${id} tidak ditemukan`);
  return row;
}

describe("TaskSubtasks", () => {
  it("does not use the logged-in username when the workspace owner is unavailable", async () => {
    const subtask = subtasks[1]!;
    renderSubtasks({
      subtasks: [subtask],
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
    fireEvent.click(
      within(rowFor(subtask.id)).getByRole("button", {
        name: t("tasks.subtasks.edit", { title: subtask.title }),
      }),
    );
    const dialog = await screen.findByRole("dialog");
    fireEvent.click(
      within(dialog).getByRole("tab", { name: t("tasks.details_write") }),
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
        files: [new File(["data"], "subtask.txt", { type: "text/plain" })],
      },
    });
    expect(details.value).toBe("Detail lama");
  });

  it("uses the workspace owner's namespace when editing subtask attachments", async () => {
    const subtask = subtasks[1]!;
    renderSubtasks({
      subtasks: [subtask],
      username: "member@example.com",
      workspaceID: "workspace-1",
    });
    fireEvent.click(
      within(rowFor(subtask.id)).getByRole("button", {
        name: t("tasks.subtasks.edit", { title: subtask.title }),
      }),
    );
    const dialog = await screen.findByRole("dialog");
    fireEvent.click(
      within(dialog).getByRole("tab", { name: t("tasks.details_write") }),
    );
    const details = within(dialog).getByLabelText(t("tasks.details_label"));
    fireEvent.drop(details, {
      dataTransfer: {
        types: ["Files"],
        files: [new File(["data"], "subtask.txt", { type: "text/plain" })],
      },
    });

    expect((details as HTMLTextAreaElement).value).toMatch(
      /\/other%40example\.com\/api\/tasks\/attachments\/workspace-1\/[^/]+\/subtask\.txt/,
    );
  });

  it("uploads subtask attachments before updating the subtask", async () => {
    const subtask = subtasks[1]!;
    vi.mocked(listTaskComments).mockResolvedValue({
      comments: [],
      next_cursor: null,
    });
    vi.mocked(uploadTaskAttachment).mockResolvedValue({});
    const callbacks = renderSubtasks({
      subtasks: [subtask],
      username: "member@example.com",
      workspaceID: "workspace-1",
    });
    fireEvent.click(
      within(rowFor(subtask.id)).getByRole("button", {
        name: t("tasks.subtasks.edit", { title: subtask.title }),
      }),
    );
    const dialog = await screen.findByRole("dialog");
    fireEvent.click(
      within(dialog).getByRole("tab", { name: t("tasks.details_write") }),
    );
    const details = within(dialog).getByLabelText(
      t("tasks.details_label"),
    ) as HTMLTextAreaElement;
    fireEvent.drop(details, {
      dataTransfer: {
        types: ["Files"],
        files: [new File(["data"], "subtask.txt", { type: "text/plain" })],
      },
    });
    const attachmentID =
      details.value.match(/attachments\/workspace-1\/([^/]+)\//)?.[1];
    expect(attachmentID).toBeTruthy();

    fireEvent.click(
      within(dialog).getByRole("button", { name: t("tasks.details_save") }),
    );

    await waitFor(() => expect(callbacks.onUpdate).toHaveBeenCalledOnce());
    expect(uploadTaskAttachment).toHaveBeenCalledWith(
      "other@example.com",
      "workspace-1",
      attachmentID,
      expect.objectContaining({ name: "subtask.txt" }),
    );
    expect(
      vi.mocked(uploadTaskAttachment).mock.invocationCallOrder[0],
    ).toBeLessThan(callbacks.onUpdate.mock.invocationCallOrder[0]!);
    expect(callbacks.onUpdate).toHaveBeenCalledWith(
      expect.objectContaining({ id: subtask.id }),
      expect.objectContaining({
        details: expect.stringContaining(
          `/other%40example.com/api/tasks/attachments/workspace-1/${attachmentID}/subtask.txt`,
        ),
      }),
    );
  });

  it("does not update a subtask when its attachment upload fails", async () => {
    const subtask = subtasks[1]!;
    vi.mocked(listTaskComments).mockResolvedValue({
      comments: [],
      next_cursor: null,
    });
    const callbacks = renderSubtasks({
      subtasks: [subtask],
      username: "member@example.com",
      workspaceID: "workspace-1",
    });
    vi.mocked(uploadTaskAttachment).mockRejectedValue(
      new Error("Upload failed"),
    );
    fireEvent.click(
      within(rowFor(subtask.id)).getByRole("button", {
        name: t("tasks.subtasks.edit", { title: subtask.title }),
      }),
    );
    const dialog = await screen.findByRole("dialog");
    fireEvent.click(
      within(dialog).getByRole("tab", { name: t("tasks.details_write") }),
    );
    fireEvent.drop(
      within(dialog).getByLabelText(t("tasks.details_label")),
      {
        dataTransfer: {
          types: ["Files"],
          files: [new File(["data"], "subtask.txt", { type: "text/plain" })],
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
    expect(callbacks.onUpdate).not.toHaveBeenCalled();
    expect(screen.getByRole("dialog")).toBeTruthy();
  });

  it("menampilkan empty state dan menyembunyikan progres saat tanpa subtask", () => {
    renderSubtasks({ subtasks: [] });

    expect(screen.getByText(t("tasks.subtasks.empty"))).toBeTruthy();
    expect(screen.getByText(t("tasks.subtasks.title"))).toBeTruthy();
    expect(
      screen.queryByLabelText(
        t("tasks.subtasks.progress_label", { done: "0", total: "0" }),
      ),
    ).toBeNull();
  });

  it("menghitung progres dari grup is_done tanpa field tersimpan", () => {
    renderSubtasks();

    expect(
      screen.getByLabelText(
        t("tasks.subtasks.progress_label", { done: "2", total: "3" }),
      ).textContent,
    ).toBe(t("tasks.subtasks.progress", { done: "2", total: "3" }));
  });

  it("mengunci status subtask Backlog sampai task masuk sprint", () => {
    const subtask = subtasks[0];
    if (!subtask) throw new Error("subtask tidak ditemukan");
    renderSubtasks({
      subtasks: [{ ...subtask, sprint_id: null }],
    });

    expect(
      screen.getByRole("button", {
        name: t("tasks.move_status", { title: subtask.title }),
      }),
    ).toHaveProperty("disabled", true);
  });

  it("membuka detail subtask pada tab Lihat saat judul dipilih", async () => {
    const subtask = subtasks[1]!;
    renderSubtasks({ subtasks: [subtask], readOnly: true });

    fireEvent.click(
      within(rowFor(subtask.id)).getByRole("button", {
        name: t("tasks.subtasks.open_details", { title: subtask.title }),
      }),
    );
    const dialog = await screen.findByRole("dialog", {
      name: subtask.title,
    });

    const modeToggle = within(dialog).getByRole("button", {
      name: t("tasks.details_edit_tab"),
    });
    expect(modeToggle.getAttribute("aria-pressed")).toBe("false");
    expect(within(dialog).getByText("Detail lama")).toBeTruthy();
    expect(
      within(dialog).queryByLabelText(t("tasks.title_label")),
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
    expect(
      document.getElementById(`subtask-edit-title-${parent.id}`),
    ).toBeTruthy();
  });

  it("menggunakan judul sebagai detail subtask saat detail kosong", async () => {
    const subtask = subtasks[0]!;
    renderSubtasks({ subtasks: [subtask], readOnly: true });

    fireEvent.click(
      within(rowFor(subtask.id)).getByRole("button", {
        name: t("tasks.subtasks.open_details", { title: subtask.title }),
      }),
    );
    const dialog = await screen.findByRole("dialog", {
      name: subtask.title,
    });

    expect(within(dialog).getAllByText(subtask.title).length).toBeGreaterThan(1);

    fireEvent.click(
      within(dialog).getByRole("button", {
        name: t("tasks.details_edit_tab"),
      }),
    );
    expect(
      within(dialog).getByLabelText(t("tasks.details_label")),
    ).toHaveProperty("value", subtask.title);
  });

  it("menampilkan status, assignee, dan metadata waktu pada detail subtask", async () => {
    const subtask = {
      ...subtasks[1]!,
      assignee: { id: "user-2", email: "other@example.com" },
      assigned_by: { id: "user-1", email: "member@example.com" },
      assigned_at: "2026-12-02T10:00:00Z",
    };
    renderSubtasks({ subtasks: [subtask], readOnly: true });

    fireEvent.click(
      within(rowFor(subtask.id)).getByRole("button", {
        name: t("tasks.subtasks.open_details", { title: subtask.title }),
      }),
    );
    const dialog = await screen.findByRole("dialog", { name: subtask.title });

    expect(
      within(dialog).getByRole("button", {
        name: t("tasks.move_status", { title: subtask.title }),
      }),
    ).toBeTruthy();
    expect(
      within(dialog).getByRole("button", {
        name: t("tasks.assignment.change", { assignee: "other@example.com" }),
      }),
    ).toBeTruthy();
    expect(
      dialog.querySelector(`time[datetime="${subtask.created_at}"]`),
    ).toBeTruthy();
    expect(
      [...dialog.querySelectorAll("span")].some(
        (element) =>
          element.textContent?.includes("member@example.com") &&
          element.textContent.includes("·"),
      ),
    ).toBe(true);
  });

  it("menyinkronkan status detail dengan baris subtask setelah perubahan", async () => {
    const subtask = subtasks[0]!;
    const props: ComponentProps<typeof TaskSubtasks> = {
      parent,
      subtasks: [subtask],
      groups,
      members,
      readOnly: true,
      onAdd: vi.fn(),
      onUpdate: vi.fn().mockResolvedValue(undefined),
      onStatusChange: vi.fn(),
      onAssign: vi.fn().mockResolvedValue(undefined),
      onRemove: vi.fn().mockResolvedValue(undefined),
    };
    const view = render(<TaskSubtasks {...props} />);

    fireEvent.click(
      within(rowFor(subtask.id)).getByRole("button", {
        name: t("tasks.subtasks.open_details", { title: subtask.title }),
      }),
    );
    const dialog = await screen.findByRole("dialog", { name: subtask.title });
    const detailStatus = within(dialog).getByRole("button", {
      name: t("tasks.move_status", { title: subtask.title }),
    });

    fireEvent.click(detailStatus);
    fireEvent.click(
      screen.getByRole("menuitemradio", {
        name: t("tasks.status.short.done"),
      }),
    );
    expect(props.onStatusChange).toHaveBeenCalledWith(subtask, "done");

    const updatedSubtask = { ...subtask, status: "done" };
    view.rerender(
      <TaskSubtasks {...props} subtasks={[updatedSubtask]} />,
    );

    expect(
      within(dialog)
        .getByRole("button", {
          name: t("tasks.move_status", { title: subtask.title }),
        })
        .textContent,
    ).toContain(t("tasks.status.short.done"));
    expect(
      within(rowFor(subtask.id))
        .getByRole("button", {
          name: t("tasks.move_status", { title: subtask.title }),
        })
        .textContent,
    ).toContain(t("tasks.status.short.done"));
  });

  it("memuat komentar untuk subtask yang detailnya dibuka", async () => {
    const subtask = subtasks[0]!;
    vi.mocked(listTaskComments).mockResolvedValue({
      comments: [],
      next_cursor: null,
    });
    renderSubtasks({
      subtasks: [subtask],
      readOnly: true,
      username: "member@example.com",
      workspaceID: "ws-1",
      currentUserID: "user-1",
    });

    fireEvent.click(
      within(rowFor(subtask.id)).getByRole("button", {
        name: t("tasks.subtasks.open_details", { title: subtask.title }),
      }),
    );
    const dialog = await screen.findByRole("dialog", { name: subtask.title });

    expect(
      await within(dialog).findByLabelText(t("tasks.comments.new_label")),
    ).toBeTruthy();
    await waitFor(() =>
      expect(listTaskComments).toHaveBeenCalledWith(
        "member@example.com",
        subtask.id,
        "ws-1",
        undefined,
      ),
    );
  });

  it("mengubah status dan assignee subtask dari mode Lihat", async () => {
    const subtask = subtasks[0]!;
    const callbacks = renderSubtasks({ subtasks: [subtask], readOnly: true });

    fireEvent.click(
      within(rowFor(subtask.id)).getByRole("button", {
        name: t("tasks.move_status", { title: subtask.title }),
      }),
    );
    fireEvent.click(
      screen.getByRole("menuitemradio", {
        name: t("tasks.status.short.done"),
      }),
    );
    expect(callbacks.onStatusChange).toHaveBeenCalledWith(subtask, "done");

    const assignee = within(rowFor(subtask.id)).getByRole("button", {
      name: t("tasks.assignment.change", {
        assignee: t("tasks.assignment.none"),
      }),
    });
    expect(assignee.textContent).toContain(t("tasks.assignment.none"));
    fireEvent.click(assignee);
    fireEvent.click(
      screen.getByRole("menuitemradio", { name: "other@example.com" }),
    );
    await waitFor(() =>
      expect(callbacks.onAssign).toHaveBeenCalledWith(subtask, "user-2"),
    );

    expect(
      within(rowFor(subtask.id)).queryByRole("button", {
        name: t("tasks.subtasks.edit", { title: subtask.title }),
      }),
    ).toBeNull();
    expect(
      within(rowFor(subtask.id)).queryByRole("button", {
        name: t("tasks.subtasks.remove", { title: subtask.title }),
      }),
    ).toBeNull();
  });

  it("menambah subtask lewat judul dan assignee tanpa mengirim status", async () => {
    const callbacks = renderSubtasks();

    const newAssigneeTrigger = screen.getByRole("button", {
      name: t("tasks.subtasks.new_assignee"),
    });
    expect(
      within(newAssigneeTrigger).getByRole("img", {
        name: t("tasks.assignment.none"),
      }),
    ).toBeTruthy();
    expect(
      within(rowFor("sub-1")).getByRole("img", {
        name: t("tasks.assignment.none"),
      }),
    ).toBeTruthy();

    fireEvent.change(screen.getByLabelText(t("tasks.subtasks.new_title")), {
      target: { value: "Perbarui screenshot" },
    });
    fireEvent.click(newAssigneeTrigger);
    const newAssigneeMenu = document.getElementById(
      `${newAssigneeTrigger.id}-menu`,
    );
    expect(newAssigneeMenu?.className).toContain("right-0");
    fireEvent.click(
      screen.getByRole("menuitemradio", { name: "other@example.com" }),
    );
    expect(
      within(newAssigneeTrigger).getByRole("img", {
        name: "other@example.com",
      }).textContent,
    ).toBe("O");
    fireEvent.click(
      screen.getByRole("button", { name: t("tasks.subtasks.add") }),
    );

    await waitFor(() =>
      expect(callbacks.onAdd).toHaveBeenCalledWith(
        parent,
        "Perbarui screenshot",
        "user-2",
      ),
    );
    expect(callbacks.onAdd.mock.calls[0]).toHaveLength(3);
  });

  it("menjelaskan saat penyimpanan subtask dinonaktifkan tanpa perubahan", async () => {
    renderSubtasks();
    fireEvent.click(
      within(rowFor("sub-2")).getByRole("button", {
        name: t("tasks.subtasks.edit", { title: subtasks[1]!.title }),
      }),
    );
    const dialog = await screen.findByRole("dialog");
    expect(
      within(dialog)
        .getByRole("tab", { name: t("tasks.details_preview") })
        .getAttribute("aria-selected"),
    ).toBe("true");
    expect(
      within(
        within(dialog).getByRole("tabpanel", {
          name: t("tasks.details_preview"),
        }),
      ).getByText("Detail lama"),
    ).toBeTruthy();
    fireEvent.click(
      within(dialog).getByRole("tab", { name: t("tasks.details_write") }),
    );
    const save = within(dialog).getByRole("button", {
      name: t("tasks.details_save"),
    }) as HTMLButtonElement;

    expect(save.disabled).toBe(true);
    expect(
      within(dialog).getByRole("status").textContent,
    ).toBe(t("tasks.details_no_changes"));

    fireEvent.change(within(dialog).getByLabelText(t("tasks.details_label")), {
      target: { value: "Detail diperbarui" },
    });

    expect(save.disabled).toBe(false);
    expect(
      within(dialog).queryByText(t("tasks.details_no_changes")),
    ).toBeNull();
  });

  it("memanggil status, assignee, edit, dan hapus untuk subtask yang benar", async () => {
    const callbacks = renderSubtasks();

    fireEvent.click(
      within(rowFor("sub-1")).getByRole("button", {
        name: t("tasks.move_status", { title: subtasks[0]!.title }),
      }),
    );
    fireEvent.click(
      screen.getByRole("menuitemradio", {
        name: t("tasks.status.short.done"),
      }),
    );
    expect(callbacks.onStatusChange).toHaveBeenCalledWith(subtasks[0], "done");

    fireEvent.click(
      within(rowFor("sub-1")).getByRole("button", {
        name: t("tasks.assignment.change", {
          assignee: t("tasks.assignment.none"),
        }),
      }),
    );
    fireEvent.click(
      within(rowFor("sub-1")).getByRole("menuitemradio", {
        name: "other@example.com",
      }),
    );
    await waitFor(() =>
      expect(callbacks.onAssign).toHaveBeenCalledWith(subtasks[0], "user-2"),
    );

    fireEvent.click(
      within(rowFor("sub-2")).getByRole("button", {
        name: t("tasks.subtasks.edit", { title: subtasks[1]!.title }),
      }),
    );
    const dialog = await screen.findByRole("dialog");
    fireEvent.click(
      within(dialog).getByRole("tab", { name: t("tasks.details_write") }),
    );
    fireEvent.change(within(dialog).getByLabelText(t("tasks.title_label")), {
      target: { value: "Uji staging revisi" },
    });
    fireEvent.change(within(dialog).getByLabelText(t("tasks.details_label")), {
      target: { value: "Detail baru" },
    });
    fireEvent.click(
      within(dialog).getByRole("button", { name: t("tasks.details_save") }),
    );
    await waitFor(() =>
      expect(callbacks.onUpdate).toHaveBeenCalledWith(
        subtasks[1],
        expect.objectContaining({
          title: "Uji staging revisi",
          details: "Detail baru",
        }),
      ),
    );

    fireEvent.click(
      within(rowFor("sub-3")).getByRole("button", {
        name: t("tasks.subtasks.remove", { title: subtasks[2]!.title }),
      }),
    );
    await waitFor(() => expect(callbacks.onRemove).toHaveBeenCalledWith("sub-3"));
  });

  it("menampilkan loading yang dapat diakses dan menyembunyikan form tambah", () => {
    renderSubtasks({ loading: true });

    const status = screen.getByRole("status");
    expect(status.getAttribute("aria-busy")).toBe("true");
    expect(status.textContent).toBe(t("tasks.subtasks.loading"));
    expect(
      screen.queryByRole("button", { name: t("tasks.subtasks.add") }),
    ).toBeNull();
  });

  it("menampilkan error dari induk dan saat tambah gagal", async () => {
    const { unmount } = render(
      <TaskSubtasks
        parent={parent}
        subtasks={subtasks}
        groups={groups}
        members={members}
        error="Gagal memuat data"
        onAdd={vi.fn().mockResolvedValue(true)}
        onUpdate={vi.fn().mockResolvedValue(undefined)}
        onStatusChange={vi.fn()}
        onAssign={vi.fn().mockResolvedValue(undefined)}
        onRemove={vi.fn().mockResolvedValue(undefined)}
      />,
    );
    expect(screen.getByRole("alert").textContent).toBe("Gagal memuat data");
    unmount();

    const callbacks = renderSubtasks({ onAdd: vi.fn().mockResolvedValue(false) });
    fireEvent.change(screen.getByLabelText(t("tasks.subtasks.new_title")), {
      target: { value: "Subtask gagal" },
    });
    fireEvent.click(
      screen.getByRole("button", { name: t("tasks.subtasks.add") }),
    );
    expect(await screen.findByRole("alert")).toHaveProperty(
      "textContent",
      t("tasks.subtasks.error_add"),
    );
    expect(callbacks.onAdd).toHaveBeenCalledTimes(1);
  });

  it("menonaktifkan aksi saat busy", () => {
    renderSubtasks({ busy: true });

    const add = screen.getByRole("button", {
      name: t("tasks.subtasks.add"),
    }) as HTMLButtonElement;
    const status = within(rowFor("sub-1")).getByRole("button", {
      name: t("tasks.move_status", { title: subtasks[0]!.title }),
    }) as HTMLButtonElement;
    const remove = within(rowFor("sub-1")).getByRole("button", {
      name: t("tasks.subtasks.remove", { title: subtasks[0]!.title }),
    }) as HTMLButtonElement;

    expect(add.disabled).toBe(true);
    expect(status.disabled).toBe(true);
    expect(remove.disabled).toBe(true);
  });
});
