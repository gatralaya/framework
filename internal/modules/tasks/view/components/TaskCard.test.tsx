import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { t } from "../../../../modules/index/view/i18n";
import { TaskCard } from "./TaskCard";
import type { TaskItem, WorkspaceMember } from "../types";

const baseTask: TaskItem = {
  id: "task-1",
  title: "Rencana mingguan",
  details: "",
  status: "todo",
  position: 0,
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
});

function renderCard(
  item: TaskItem,
  onAssign = vi.fn().mockResolvedValue(undefined),
  variant: "board" | "list" = "board",
) {
  render(
    <TaskCard
      item={item}
      members={members}
      variant={variant}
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
  return screen.findByRole("dialog", { name: t("tasks.edit_task") });
}

describe("TaskCard assignment", () => {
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
        name: t("tasks.assignment.change"),
      }).textContent,
    ).toContain("member@example.com");
    expect(
      within(dialog).getByRole("img", { name: "member@example.com" }),
    ).toBeTruthy();
    expect(within(dialog).getByText(/owner@example\.com/)).toBeTruthy();
    expect(within(dialog).getAllByText("·")).toHaveLength(2);
    expect(
      within(dialog).getByRole("button", {
        name: t("tasks.assignment.change"),
      }),
    ).toBeTruthy();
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
      name: t("tasks.assignment.change"),
    });
    expect(dropdown.textContent).toContain(t("tasks.assignment.none"));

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
        name: t("tasks.assignment.change"),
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
      name: t("tasks.assignment.change"),
    });
    fireEvent.click(dropdown);
    fireEvent.click(
      within(dialog).getByRole("menuitemradio", { name: "other@example.com" }),
    );

    expect(await within(dialog).findByRole("alert")).toHaveProperty(
      "textContent",
      "assign gagal",
    );
    expect(dropdown.textContent).toContain("member@example.com");
    expect(within(dialog).getByText(/owner@example\.com/)).toBeTruthy();
  });
});

describe("TaskCard kanban header", () => {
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

describe("TaskCard list layout", () => {
  it("keeps status and actions together below the full-width title row", () => {
    renderCard(baseTask, undefined, "list");
    const article = document.querySelector<HTMLElement>(
      `[data-task-id="${baseTask.id}"]`,
    );
    if (!article) throw new Error("task card not rendered");

    const title = within(article).getByRole("button", {
      name: t("tasks.details_toggle", { title: baseTask.title }),
    });
    const status = within(article).getByRole("button", {
      name: t("tasks.move_status", { title: baseTask.title }),
    });
    const controls = status.parentElement?.parentElement;

    expect(title.parentElement?.contains(status)).toBe(false);
    expect(controls).toBeTruthy();
    if (!controls) throw new Error("task controls not rendered");
    expect(
      within(controls).getByRole("button", {
        name: t("tasks.move_up", { title: baseTask.title }),
      }),
    ).toBeTruthy();
  });
});
