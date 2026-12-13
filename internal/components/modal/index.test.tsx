import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Modal } from "./index";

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

describe("Modal", () => {
  it("shows a labeled dialog and reports close requests", async () => {
    const onClose = vi.fn();
    render(
      <Modal
        open
        title="Task details"
        description="Created today"
        closeLabel="Close task details"
        onClose={onClose}
      >
        <p>Task notes</p>
      </Modal>,
    );

    const dialog = await screen.findByRole("dialog", { name: "Task details" });
    expect(dialog.getAttribute("aria-modal")).toBe("true");
    expect(screen.getByText("Created today")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Close task details" }));
    expect(onClose).toHaveBeenCalledOnce();
  });

  it("menempatkan elemen penanda di kiri judul dan deskripsi", async () => {
    render(
      <Modal
        open
        title="Edit task"
        leading={<span role="img" aria-label="member@example.com">M</span>}
        description="Created today"
        closeLabel="Close edit task"
        onClose={vi.fn()}
      >
        <p>Task notes</p>
      </Modal>,
    );

    const dialog = await screen.findByRole("dialog", { name: "Edit task" });
    const avatar = within(dialog).getByRole("img", {
      name: "member@example.com",
    });
    const heading = within(dialog).getByRole("heading", { name: "Edit task" });
    const description = within(dialog).getByText("Created today");

    expect(
      avatar.compareDocumentPosition(heading) &
        Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    expect(
      avatar.compareDocumentPosition(description) &
        Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
  });

  it("menempatkan titleAction sejajar dengan title", async () => {
    render(
      <Modal
        open
        title="Rencanakan minggu pertama"
        titleAction={<button type="button">Lihat</button>}
        closeLabel="Close task details"
        onClose={vi.fn()}
      >
        <p>Task notes</p>
      </Modal>,
    );

    const dialog = await screen.findByRole("dialog");
    const heading = within(dialog).getByRole("heading", {
      name: "Rencanakan minggu pertama",
    });
    const action = within(dialog).getByRole("button", { name: "Lihat" });

    expect(heading.parentElement?.className).toContain("items-start");
    expect(
      heading.compareDocumentPosition(action) &
        Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
  });

  it("mengikuti panel utama hanya saat layout task-main dipilih", async () => {
    const main = document.createElement("section");
    main.setAttribute("data-app-shell-main", "true");
    main.getBoundingClientRect = () =>
      ({
        left: 320,
        right: 960,
        top: 64,
        bottom: 768,
        width: 640,
        height: 704,
        x: 320,
        y: 64,
        toJSON: () => {},
      }) as DOMRect;
    document.body.appendChild(main);

    try {
      render(
        <Modal
          open
          title="Task details"
          closeLabel="Close task details"
          layout="task-main"
          onClose={vi.fn()}
        >
          <p>Task notes</p>
        </Modal>,
      );

      const dialog = await screen.findByRole("dialog", { name: "Task details" });
      expect(dialog.className).toContain("h-[90dvh]");
      expect(dialog.className).toContain("sm:h-[calc(100dvh-3rem)]");
      expect(dialog.style.left).toBe("320px");
      expect(dialog.style.width).toBe("640px");
      expect(dialog.style.height).toBe("calc(100dvh - 3rem)");
      expect(dialog.style.top).toBe("1.5rem");
      expect(dialog.style.maxWidth).toBe("none");

      cleanup();
      render(
        <Modal
          open
          title="Other dialog"
          closeLabel="Close dialog"
          size="wide"
          onClose={vi.fn()}
        >
          <p>Other notes</p>
        </Modal>,
      );
      const other = await screen.findByRole("dialog", { name: "Other dialog" });
      expect(other.classList.contains("h-[90dvh]")).toBe(false);
      expect(other.style.width).toBe("");
    } finally {
      main.remove();
    }
  });
});
