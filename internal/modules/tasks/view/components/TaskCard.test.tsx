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
import { getLang, t } from "../../../../modules/index/view/i18n";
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
      const dialog = screen.getByRole("dialog", { name: t("tasks.edit_task") });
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
    const assignedBy = within(dialog).getByText(/owner@example\.com/);
    expect(separators).toHaveLength(2);
    expect(separators[0]?.parentElement?.contains(assignmentButton)).toBe(true);
    expect(separators[1]?.parentElement?.contains(assignedBy)).toBe(true);
    expect(
      within(dialog).getByRole("button", {
        name: t("tasks.assignment.change", {
          assignee: "member@example.com",
        }),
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

describe("TaskCard kanban header", () => {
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
