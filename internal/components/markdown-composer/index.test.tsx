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
  MAX_ATTACHMENT_BYTES,
  MarkdownComposerModal,
  type MarkdownComposerLabels,
  type MarkdownComposerValue,
  type PendingAttachment,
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
  attachments: {
    label: "Attachments",
    choose: "Choose files",
    drop: "Drop files here or choose files",
    pendingStatus: "{count} pending attachments",
    pendingStatusOne: "{count} pending attachment",
    pendingList: "Pending attachments",
    remove: "Remove {name}",
    previewAlt: "Preview of {name}",
    unknownType: "Unknown type",
    metadata: "{type} · {size}",
    tooLarge: "{name} is larger than 10 MB and was not added.",
  },
};

function ComposerHarness({
  initialValue,
  initialTitle,
  onSave = vi.fn().mockResolvedValue(undefined),
  attachment = false,
  uploadAttachment,
}: {
  initialValue: string;
  initialTitle?: string;
  onSave?: (value: MarkdownComposerValue) => Promise<void>;
  attachment?: boolean;
  uploadAttachment?: (attachment: PendingAttachment) => Promise<void>;
}) {
  const [value, setValue] = useState(initialValue);
  const [title, setTitle] = useState(initialTitle ?? "");
  const [open, setOpen] = useState(true);
  return (
    <>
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
        attachment={
          attachment
            ? { ownerNamespace: "owner@example.com", workspaceID: "workspace-1" }
            : undefined
        }
        uploadAttachment={uploadAttachment}
        onSave={onSave}
        onClose={() => setOpen(false)}
      />
      <output data-testid="draft-value">{value}</output>
    </>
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
const createObjectURLDescriptor = Object.getOwnPropertyDescriptor(
  URL,
  "createObjectURL",
);
const revokeObjectURLDescriptor = Object.getOwnPropertyDescriptor(
  URL,
  "revokeObjectURL",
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
  Object.defineProperty(URL, "createObjectURL", {
    configurable: true,
    value: vi.fn((file: File) => `blob:${file.name}`),
  });
  Object.defineProperty(URL, "revokeObjectURL", {
    configurable: true,
    value: vi.fn(),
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
  if (createObjectURLDescriptor) {
    Object.defineProperty(URL, "createObjectURL", createObjectURLDescriptor);
  } else {
    Reflect.deleteProperty(URL, "createObjectURL");
  }
  if (revokeObjectURLDescriptor) {
    Object.defineProperty(URL, "revokeObjectURL", revokeObjectURLDescriptor);
  } else {
    Reflect.deleteProperty(URL, "revokeObjectURL");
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

  it("uploads every pending attachment before saving", async () => {
    const uploadAttachment = vi.fn().mockResolvedValue(undefined);
    const onSave = vi.fn().mockResolvedValue(undefined);
    render(
      <ComposerHarness
        initialValue=""
        attachment
        uploadAttachment={uploadAttachment}
        onSave={onSave}
      />,
    );
    fireEvent.drop(screen.getByLabelText("Description"), {
      dataTransfer: {
        types: ["Files"],
        files: [
          new File(["one"], "one.txt", { type: "text/plain" }),
          new File(["two"], "two.txt", { type: "text/plain" }),
        ],
      },
    });

    fireEvent.click(screen.getByRole("button", { name: "Save" }));

    await waitFor(() => expect(onSave).toHaveBeenCalledOnce());
    expect(uploadAttachment).toHaveBeenCalledTimes(2);
    expect(
      uploadAttachment.mock.calls.map(([pending]) => pending.file.name),
    ).toEqual(["one.txt", "two.txt"]);
    expect(
      uploadAttachment.mock.invocationCallOrder[1],
    ).toBeLessThan(onSave.mock.invocationCallOrder[0]!);
  });

  it("keeps pending attachments and the modal after a partial upload failure", async () => {
    const uploadAttachment = vi
      .fn()
      .mockResolvedValueOnce(undefined)
      .mockRejectedValueOnce(new Error("Upload failed"))
      .mockResolvedValueOnce(undefined);
    const onSave = vi.fn().mockResolvedValue(undefined);
    render(
      <ComposerHarness
        initialValue=""
        attachment
        uploadAttachment={uploadAttachment}
        onSave={onSave}
      />,
    );
    fireEvent.drop(screen.getByLabelText("Description"), {
      dataTransfer: {
        types: ["Files"],
        files: [
          new File(["one"], "one.txt", { type: "text/plain" }),
          new File(["two"], "two.txt", { type: "text/plain" }),
        ],
      },
    });

    fireEvent.click(screen.getByRole("button", { name: "Save" }));

    expect(await screen.findByRole("alert")).toHaveProperty(
      "textContent",
      "Upload failed",
    );
    expect(onSave).not.toHaveBeenCalled();
    expect(screen.getByRole("dialog")).toBeTruthy();
    expect(within(screen.getByRole("dialog")).getByRole("status").textContent).toBe(
      "2 pending attachments",
    );

    fireEvent.click(screen.getByRole("button", { name: "Save" }));

    await waitFor(() => expect(onSave).toHaveBeenCalledOnce());
    expect(
      uploadAttachment.mock.calls.map(([pending]) => pending.file.name),
    ).toEqual(["one.txt", "two.txt", "two.txt"]);
  });

  it("adds dropped files at the caret with the owner workspace target", () => {
    render(<ComposerHarness initialValue="Before after" attachment />);
    const textarea = screen.getByLabelText("Description") as HTMLTextAreaElement;
    textarea.setSelectionRange(6, 6);
    fireEvent.select(textarea);

    fireEvent.drop(textarea, {
      dataTransfer: {
        types: ["Files"],
        files: [new File(["report"], "report.pdf", { type: "application/pdf" })],
      },
    });

    expect(textarea.value).toMatch(
      /^Before\n\[report\.pdf\]\(\/owner%40example\.com\/api\/tasks\/attachments\/workspace-1\/[^/]+\/report\.pdf\)\n after$/,
    );
    expect(within(screen.getByRole("dialog")).getByRole("status").textContent).toBe(
      "1 pending attachment",
    );
  });

  it("adds selected files at the end and shows metadata fallback", () => {
    render(<ComposerHarness initialValue="Notes" attachment />);
    const input = screen.getByLabelText("Choose files") as HTMLInputElement;
    const file = new File(["data"], "archive.bin");

    fireEvent.change(input, { target: { files: [file] } });

    expect(
      (screen.getByLabelText("Description") as HTMLTextAreaElement).value,
    ).toMatch(
      /^Notes\n\[archive\.bin\]\(\/owner%40example\.com\/api\/tasks\/attachments\/workspace-1\/[^/]+\/archive\.bin\)$/,
    );
    const pendingList = screen.getByRole("list", {
      name: "Pending attachments",
    });
    expect(within(pendingList).getByText("archive.bin")).toBeTruthy();
    expect(within(pendingList).getByText("Unknown type · 4 B")).toBeTruthy();
  });

  it("exposes attachment controls and status to keyboard and screen readers", () => {
    render(<ComposerHarness initialValue="" attachment />);
    const textarea = screen.getByLabelText("Description");
    const chooseButton = screen.getByRole("button", { name: "Choose files" });
    const fileInput = screen.getByLabelText("Choose files", {
      selector: "input",
    });
    const status = within(screen.getByRole("dialog")).getByRole("status");

    expect(chooseButton.tagName).toBe("BUTTON");
    expect(chooseButton.tabIndex).toBe(0);
    expect(fileInput.getAttribute("type")).toBe("file");
    expect(fileInput.getAttribute("multiple")).toBe("");
    expect(textarea.getAttribute("aria-describedby")).toContain(
      "composer-attachments-help",
    );
    expect(status.getAttribute("aria-live")).toBe("polite");
    expect(status.textContent).toBe("0 pending attachments");
  });

  it("adds pasted images as Markdown images with a local preview", () => {
    render(<ComposerHarness initialValue="" attachment />);
    const textarea = screen.getByLabelText("Description") as HTMLTextAreaElement;
    const image = new File(["image"], "screenshot.png", {
      type: "image/png",
    });

    fireEvent.paste(textarea, {
      clipboardData: { files: [image] },
    });

    expect(textarea.value).toMatch(
      /^!\[screenshot\.png\]\(\/owner%40example\.com\/api\/tasks\/attachments\/workspace-1\/[^/]+\/screenshot\.png\)$/,
    );
    expect(
      screen
        .getByRole("img", { name: "Preview of screenshot.png" })
        .getAttribute("src"),
    ).toBe("blob:screenshot.png");
  });

  it("removes a pending attachment and every matching Markdown link", () => {
    render(<ComposerHarness initialValue="" attachment />);
    const textarea = screen.getByLabelText("Description") as HTMLTextAreaElement;
    const file = new File(["data"], "notes]draft.txt", {
      type: "text/plain",
    });

    fireEvent.drop(textarea, {
      dataTransfer: { types: ["Files"], files: [file] },
    });
    const link = textarea.value.match(/!?\[[^\r\n]*\]\([^)]+\)/)?.[0];
    expect(link).toBeTruthy();
    fireEvent.change(textarea, {
      target: { value: `${textarea.value}\n${link}\n${link}` },
    });

    fireEvent.click(
      screen.getByRole("button", { name: "Remove notes]draft.txt" }),
    );

    expect(textarea.value).toBe("\n\n");
    expect(screen.queryByText("notes]draft.txt")).toBeNull();
    expect(URL.revokeObjectURL).toHaveBeenCalledWith("blob:notes]draft.txt");
  });

  it("rejects files larger than 10 MB without inserting Markdown", () => {
    render(<ComposerHarness initialValue="Notes" attachment />);
    const textarea = screen.getByLabelText("Description") as HTMLTextAreaElement;
    const tooLarge = new File(
      [new Uint8Array(MAX_ATTACHMENT_BYTES + 1)],
      "large.bin",
    );

    fireEvent.drop(textarea, {
      dataTransfer: { types: ["Files"], files: [tooLarge] },
    });

    expect(textarea.value).toBe("Notes");
    expect(screen.getByRole("alert").textContent).toBe(
      "large.bin is larger than 10 MB and was not added.",
    );
    expect(within(screen.getByRole("dialog")).getByRole("status").textContent).toBe(
      "0 pending attachments",
    );
  });

  it("discards pending links and previews when canceled", () => {
    const onSave = vi.fn().mockResolvedValue(undefined);
    const uploadAttachment = vi.fn().mockResolvedValue(undefined);
    render(
      <ComposerHarness
        initialValue=""
        attachment
        onSave={onSave}
        uploadAttachment={uploadAttachment}
      />,
    );
    const textarea = screen.getByLabelText("Description") as HTMLTextAreaElement;
    fireEvent.drop(textarea, {
      dataTransfer: {
        types: ["Files"],
        files: [new File(["data"], "draft.txt", { type: "text/plain" })],
      },
    });
    expect(textarea.value).toContain("[draft.txt]");

    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));

    expect(screen.getByTestId("draft-value").textContent).toBe("");
    expect(URL.revokeObjectURL).toHaveBeenCalledWith("blob:draft.txt");
    expect(uploadAttachment).not.toHaveBeenCalled();
    expect(onSave).not.toHaveBeenCalled();
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("discards pending links and previews when closed", () => {
    const onSave = vi.fn().mockResolvedValue(undefined);
    const uploadAttachment = vi.fn().mockResolvedValue(undefined);
    render(
      <ComposerHarness
        initialValue=""
        attachment
        onSave={onSave}
        uploadAttachment={uploadAttachment}
      />,
    );
    const textarea = screen.getByLabelText("Description") as HTMLTextAreaElement;
    fireEvent.drop(textarea, {
      dataTransfer: {
        types: ["Files"],
        files: [new File(["data"], "draft.txt", { type: "text/plain" })],
      },
    });

    fireEvent.click(screen.getByRole("button", { name: "Close composer" }));

    expect(screen.getByTestId("draft-value").textContent).toBe("");
    expect(URL.revokeObjectURL).toHaveBeenCalledWith("blob:draft.txt");
    expect(uploadAttachment).not.toHaveBeenCalled();
    expect(onSave).not.toHaveBeenCalled();
    expect(screen.queryByRole("dialog")).toBeNull();
  });
});
