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

function renderCard(item: TaskItem, onAssign = vi.fn().mockResolvedValue(undefined)) {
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
      within(dialog).getByText(
        `${t("tasks.assignment.label")}: member@example.com`,
      ),
    ).toBeTruthy();
    expect(
      within(dialog).getByRole("img", { name: "member@example.com" }),
    ).toBeTruthy();
    expect(within(dialog).getByText(/owner@example\.com/)).toBeTruthy();
    expect(
      within(dialog).getByLabelText(t("tasks.assignment.change")),
    ).toHaveProperty("value", "user-1");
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
    const select = within(dialog).getByLabelText(
      t("tasks.assignment.change"),
    );
    expect(select).toHaveProperty("value", "");

    fireEvent.change(select, { target: { value: "user-2" } });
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
    fireEvent.change(
      within(dialog).getByLabelText(t("tasks.assignment.change")),
      { target: { value: "" } },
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
    const select = within(dialog).getByLabelText(
      t("tasks.assignment.change"),
    );
    fireEvent.change(select, { target: { value: "user-2" } });

    expect(await within(dialog).findByRole("alert")).toHaveProperty(
      "textContent",
      "assign gagal",
    );
    expect(select).toHaveProperty("value", "user-1");
    expect(within(dialog).getByText(/owner@example\.com/)).toBeTruthy();
  });
});
