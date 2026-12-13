import {
  cleanup,
  fireEvent,
  render,
  screen,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { t } from "../../../../modules/index/view/i18n";
import { TaskCreateModal } from "./TaskCreateModal";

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

describe("TaskCreateModal layout", () => {
  it("applies the task-main opt-in without changing modal content", async () => {
    render(
      <TaskCreateModal
        status="todo"
        loading={false}
        onAdd={vi.fn().mockResolvedValue(true)}
        onCancel={vi.fn()}
      />,
    );

    const dialog = await screen.findByRole("dialog", {
      name: t("tasks.add_to_status", {
        status: t("tasks.status.todo"),
      }),
    });
    expect(dialog.className).toContain("h-[90dvh]");
    expect(dialog.className).toContain("sm:h-[calc(100dvh-3rem)]");
    expect(dialog.className).toContain("sm:max-w-none");
    expect(
      dialog.querySelector('[role="tab"][aria-selected="true"]')?.textContent,
    ).toBe(t("tasks.details_write"));
  });
});

describe("TaskCreateModal empty detail", () => {
  it("mengirim detail kosong saat detail tidak diisi", async () => {
    const onAdd = vi.fn().mockResolvedValue(true);
    render(
      <TaskCreateModal
        status="todo"
        loading={false}
        onAdd={onAdd}
        onCancel={vi.fn()}
      />,
    );

    fireEvent.change(
      await screen.findByRole("textbox", { name: t("tasks.title_label") }),
      { target: { value: "Rencanakan minggu pertama" } },
    );
    fireEvent.click(screen.getByRole("button", { name: t("tasks.add") }));

    expect(onAdd).toHaveBeenCalledWith(
      "Rencanakan minggu pertama",
      "todo",
      "",
      null,
      null,
    );
  });
});
