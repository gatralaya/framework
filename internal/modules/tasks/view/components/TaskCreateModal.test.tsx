import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { t } from "../../../../modules/app/view/i18n";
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
  vi.unstubAllGlobals();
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

  it("adds pending files under the workspace owner's namespace", () => {
    render(
      <TaskCreateModal
        status="todo"
        loading={false}
        workspaceID="workspace-1"
        ownerNamespace="owner@example.com"
        onAdd={vi.fn().mockResolvedValue(true)}
        onCancel={vi.fn()}
      />,
    );
    const details = screen.getByLabelText(t("tasks.details_label"));
    fireEvent.drop(details, {
      dataTransfer: {
        types: ["Files"],
        files: [new File(["data"], "brief.txt", { type: "text/plain" })],
      },
    });

    expect((details as HTMLTextAreaElement).value).toMatch(
      /^\[brief\.txt\]\(\/owner%40example\.com\/api\/tasks\/attachments\/workspace-1\/[^/]+\/brief\.txt\)$/,
    );
  });

  it("uploads pending files before creating the task", async () => {
    const onAdd = vi.fn().mockResolvedValue(true);
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    render(
      <TaskCreateModal
        status="todo"
        loading={false}
        workspaceID="workspace-1"
        ownerNamespace="owner@example.com"
        onAdd={onAdd}
        onCancel={vi.fn()}
      />,
    );
    fireEvent.change(
      screen.getByRole("textbox", { name: t("tasks.title_label") }),
      { target: { value: "Rencanakan minggu pertama" } },
    );
    fireEvent.drop(screen.getByLabelText(t("tasks.details_label")), {
      dataTransfer: {
        types: ["Files"],
        files: [new File(["data"], "brief.txt", { type: "text/plain" })],
      },
    });
    const attachmentID = (
      (screen.getByLabelText(t("tasks.details_label")) as HTMLTextAreaElement)
        .value.match(/attachments\/workspace-1\/([^/]+)\//)?.[1]
    );
    expect(attachmentID).toBeTruthy();
    fetchMock.mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve({
          attachment: {
            id: attachmentID,
            workspace_id: "workspace-1",
            filename: "brief.txt",
            url: `/owner%40example.com/api/tasks/attachments/workspace-1/${attachmentID}/brief.txt`,
            content_type: "text/plain",
            size: 4,
            created_at: "2026-12-15T00:00:00Z",
          },
        }),
    });

    fireEvent.click(screen.getByRole("button", { name: t("tasks.add") }));

    await waitFor(() => expect(onAdd).toHaveBeenCalledOnce());
    expect(fetchMock).toHaveBeenCalledOnce();
    expect(fetchMock.mock.invocationCallOrder[0]).toBeLessThan(
      onAdd.mock.invocationCallOrder[0]!,
    );
  });

  it("creates the task after retry validates an attachment committed before response loss", async () => {
    const onAdd = vi.fn().mockResolvedValue(true);
    const fetchMock = vi
      .fn()
      .mockRejectedValueOnce(new TypeError("response lost"))
      .mockResolvedValueOnce({
        ok: false,
        status: 409,
        json: () => Promise.resolve({ error: "attachment already exists" }),
      })
      .mockResolvedValueOnce({
        ok: true,
        arrayBuffer: () =>
          Promise.resolve(new TextEncoder().encode("data").buffer),
      });
    vi.stubGlobal("fetch", fetchMock);
    render(
      <TaskCreateModal
        status="todo"
        loading={false}
        workspaceID="workspace-1"
        ownerNamespace="owner@example.com"
        onAdd={onAdd}
        onCancel={vi.fn()}
      />,
    );
    fireEvent.change(
      screen.getByRole("textbox", { name: t("tasks.title_label") }),
      { target: { value: "Rencanakan minggu pertama" } },
    );
    fireEvent.drop(screen.getByLabelText(t("tasks.details_label")), {
      dataTransfer: {
        types: ["Files"],
        files: [new File(["data"], "brief.txt", { type: "text/plain" })],
      },
    });

    fireEvent.click(screen.getByRole("button", { name: t("tasks.add") }));
    expect(await screen.findByRole("alert")).toHaveProperty(
      "textContent",
      "response lost",
    );
    expect(onAdd).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole("button", { name: t("tasks.add") }));

    await waitFor(() => expect(onAdd).toHaveBeenCalledOnce());
    expect(fetchMock).toHaveBeenCalledTimes(3);
    expect(fetchMock.mock.calls[2]?.[1]).toEqual(
      expect.objectContaining({ method: "GET", credentials: "include" }),
    );
  });

  it("keeps create modal open and does not create when upload fails", async () => {
    const onAdd = vi.fn().mockResolvedValue(true);
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        ok: false,
        json: () => Promise.resolve({ error: "Upload failed" }),
      }),
    );
    render(
      <TaskCreateModal
        status="todo"
        loading={false}
        workspaceID="workspace-1"
        ownerNamespace="owner@example.com"
        onAdd={onAdd}
        onCancel={vi.fn()}
      />,
    );
    fireEvent.change(
      screen.getByRole("textbox", { name: t("tasks.title_label") }),
      { target: { value: "Rencanakan minggu pertama" } },
    );
    fireEvent.drop(screen.getByLabelText(t("tasks.details_label")), {
      dataTransfer: {
        types: ["Files"],
        files: [new File(["data"], "brief.txt", { type: "text/plain" })],
      },
    });

    fireEvent.click(screen.getByRole("button", { name: t("tasks.add") }));

    expect(await screen.findByRole("alert")).toHaveProperty(
      "textContent",
      "Upload failed",
    );
    expect(onAdd).not.toHaveBeenCalled();
    expect(screen.getByRole("dialog")).toBeTruthy();
    expect(screen.getByRole("status").textContent).toBe(
      t("tasks.attachments.pending_status_one", { count: "1" }),
    );
  });
});
