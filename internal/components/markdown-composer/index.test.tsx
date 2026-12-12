import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { useState } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  MarkdownComposerModal,
  type MarkdownComposerLabels,
  type MarkdownComposerValue,
} from "./index";

const labels: MarkdownComposerLabels = {
  contentLabel: "Description",
  placeholder: "Write details",
  previewEmpty: "Nothing to preview",
  write: "Write",
  preview: "Preview",
  tabsLabel: "Description view",
  toolbarLabel: "Markdown formatting",
  formats: {
    heading: "Heading",
    bold: "Bold",
    italic: "Italic",
    quote: "Quote",
    code: "Inline code",
    link: "Insert link",
    "unordered-list": "Bulleted list",
    "ordered-list": "Numbered list",
    "task-list": "Task list",
  },
  cancel: "Cancel",
  save: "Save",
  saving: "Saving",
  saveErrorFallback: "Save failed",
};

function ComposerHarness({
  initialValue,
  initialTitle,
  onSave = vi.fn().mockResolvedValue(undefined),
}: {
  initialValue: string;
  initialTitle?: string;
  onSave?: (value: MarkdownComposerValue) => Promise<void>;
}) {
  const [value, setValue] = useState(initialValue);
  const [title, setTitle] = useState(initialTitle ?? "");
  const [open, setOpen] = useState(true);
  return (
    <MarkdownComposerModal
      id="composer"
      open={open}
      title="Compose details"
      closeLabel="Close composer"
      value={value}
      onChange={setValue}
      titleField={
        initialTitle === undefined
          ? undefined
          : {
              id: "composer-title",
              label: "Title",
              placeholder: "Task title",
              value: title,
              required: true,
              onChange: setTitle,
            }
      }
      labels={labels}
      onSave={onSave}
      onClose={() => setOpen(false)}
    />
  );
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

describe("MarkdownComposerModal", () => {
  it("keeps the shared wide modal layout when no task-main opt-in is provided", () => {
    render(<ComposerHarness initialValue="Rencana" />);
    const dialog = screen.getByRole("dialog");
    expect(dialog.classList.contains("h-[90dvh]")).toBe(false);
    expect(dialog.classList.contains("sm:h-[calc(100dvh-3rem)]")).toBe(false);
  });

  it("orders Preview before Write and matches Home/End keyboard navigation", () => {
    render(<ComposerHarness initialValue="Rencana" />);
    const tablist = screen.getByRole("tablist", { name: "Description view" });
    const tabs = within(tablist).getAllByRole("tab");
    const previewTab = within(tablist).getByRole("tab", { name: "Preview" });
    const writeTab = within(tablist).getByRole("tab", { name: "Write" });

    expect(tabs.map((tab) => tab.textContent)).toEqual(["Preview", "Write"]);

    fireEvent.keyDown(writeTab, { key: "Home" });
    expect(previewTab.getAttribute("aria-selected")).toBe("true");
    expect(document.activeElement).toBe(previewTab);

    fireEvent.keyDown(previewTab, { key: "End" });
    expect(writeTab.getAttribute("aria-selected")).toBe("true");
    expect(document.activeElement).toBe(writeTab);
  });

  it("formats selected text and restores the selection", () => {
    render(<ComposerHarness initialValue="Rencana" />);
    const textarea = screen.getByLabelText("Description") as HTMLTextAreaElement;
    textarea.setSelectionRange(0, 7);
    fireEvent.select(textarea);

    fireEvent.click(screen.getByRole("button", { name: "Bold" }));

    expect(textarea.value).toBe("**Rencana**");
    expect(textarea.selectionStart).toBe(2);
    expect(textarea.selectionEnd).toBe(9);
  });

  it("numbers selected lines and preserves the Markdown source", () => {
    render(<ComposerHarness initialValue={"Satu\nDua"} />);
    const textarea = screen.getByLabelText("Description") as HTMLTextAreaElement;
    textarea.setSelectionRange(0, textarea.value.length);
    fireEvent.select(textarea);

    fireEvent.click(screen.getByRole("button", { name: "Numbered list" }));

    expect(textarea.value).toBe("1. Satu\n2. Dua");
  });

  it("inserts a link and selects its URL placeholder", () => {
    render(<ComposerHarness initialValue="Dokumentasi" />);
    const textarea = screen.getByLabelText("Description") as HTMLTextAreaElement;
    textarea.setSelectionRange(0, textarea.value.length);
    fireEvent.select(textarea);

    fireEvent.click(screen.getByRole("button", { name: "Insert link" }));

    expect(textarea.value).toBe("[Dokumentasi](url)");
    expect(textarea.selectionStart).toBe(14);
    expect(textarea.selectionEnd).toBe(17);
  });

  it("shows a Markdown preview and submits the latest draft", async () => {
    const onSave = vi.fn().mockResolvedValue(undefined);
    render(<ComposerHarness initialValue="old text" onSave={onSave} />);
    const dialog = screen.getByRole("dialog");
    const textarea = within(dialog).getByLabelText("Description");
    fireEvent.change(textarea, {
      target: { value: "## Catatan\n\n**Prioritas**" },
    });
    fireEvent.click(within(dialog).getByRole("tab", { name: "Preview" }));

    expect(within(dialog).getByRole("heading", { name: "Catatan" })).toBeTruthy();
    expect(within(dialog).getByText("Prioritas").tagName).toBe("STRONG");

    fireEvent.click(within(dialog).getByRole("tab", { name: "Write" }));
    fireEvent.click(within(dialog).getByRole("button", { name: "Save" }));

    await waitFor(() =>
      expect(onSave).toHaveBeenCalledWith({
        content: "## Catatan\n\n**Prioritas**",
      }),
    );
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  });

  it("edits and submits an optional title field with the content", async () => {
    const onSave = vi.fn().mockResolvedValue(undefined);
    render(
      <ComposerHarness
        initialTitle="Old title"
        initialValue="Details"
        onSave={onSave}
      />,
    );
    fireEvent.change(screen.getByLabelText("Title"), {
      target: { value: "New title" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Save" }));

    await waitFor(() =>
      expect(onSave).toHaveBeenCalledWith({
        title: "New title",
        content: "Details",
      }),
    );
  });

  it("keeps the composer open and shows save errors", async () => {
    const onSave = vi.fn().mockRejectedValue(new Error("Save failed"));
    render(<ComposerHarness initialValue="Some details" onSave={onSave} />);

    fireEvent.click(screen.getByRole("button", { name: "Save" }));

    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toBe("Save failed");
    expect(screen.getByRole("dialog")).toBeTruthy();
  });
});
