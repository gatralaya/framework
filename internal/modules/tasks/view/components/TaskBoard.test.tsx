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
import { TaskBoard } from "./TaskBoard";
import type { TaskItem } from "../types";

const task: TaskItem = {
  id: "task-1",
  title: "Rencana mingguan",
  details: "",
  status: "todo",
  position: 0,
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

describe("TaskBoard", () => {
  it("membuka modal Markdown saat tombol tambah kolom ditekan", async () => {
    const onAddTask = vi.fn().mockResolvedValue(true);
    render(
      <TaskBoard
        items={[]}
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

    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.add_to_status", {
          status: t("tasks.status.in_progress"),
        }),
      }),
    );
    const dialog = await screen.findByRole("dialog", {
      name: t("tasks.add_to_status", {
        status: t("tasks.status.in_progress"),
      }),
    });
    fireEvent.change(within(dialog).getByLabelText(t("tasks.title_label")), {
      target: { value: "Tugas Board" },
    });
    fireEvent.change(
      within(dialog).getByLabelText(t("tasks.details_label")),
      { target: { value: "**Detail Markdown**" } },
    );
    fireEvent.click(
      within(dialog).getByRole("button", { name: t("tasks.add") }),
    );

    await waitFor(() =>
      expect(onAddTask).toHaveBeenCalledWith(
        "Tugas Board",
        "in_progress",
        "**Detail Markdown**",
      ),
    );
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
});
