import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { getLang, t } from "../../../../modules/index/view/i18n";
import { TaskList, type TaskItem } from "./TaskList";

const task: TaskItem = {
  id: "task-1",
  title: "Rencana mingguan",
  details: "",
  done: false,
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

describe("TaskList", () => {
  it("menampilkan timestamp lalu membuka modal untuk mengedit detail tugas", async () => {
    const onUpdateTask = vi.fn().mockResolvedValue(undefined);
    const { container } = render(
      <TaskList
        items={[task]}
        onToggle={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={onUpdateTask}
      />,
    );

    const time = container.querySelector("time");
    expect(time?.getAttribute("dateTime")).toBe(task.created_at);
    expect(time?.textContent).toContain(
      new Intl.DateTimeFormat(getLang(), {
        dateStyle: "short",
        timeStyle: "short",
      }).format(new Date(task.created_at)),
    );

    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.details_toggle", { title: task.title }),
      }),
    );
    const dialog = await screen.findByRole("dialog");
    expect(screen.getByRole("heading", { name: t("tasks.edit_task") })).toBeTruthy();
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
      }),
    );
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  });

  it("menampilkan pratinjau Markdown dari draft tanpa menghapus teks saat kembali mengedit", async () => {
    render(
      <TaskList
        items={[task]}
        onToggle={vi.fn()}
        onRemove={vi.fn()}
        onUpdateTask={vi.fn()}
      />,
    );

    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.details_toggle", { title: task.title }),
      }),
    );
    const dialog = await screen.findByRole("dialog");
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
});
