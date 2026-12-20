import {
  cleanup,
  fireEvent,
  render,
  screen,
  within,
  waitFor,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { t } from "../../../../modules/app/view/i18n";
import { listTaskComments } from "../api";
import { TaskArchive } from "./TaskArchive";

vi.mock("../api", () => ({
  createTaskComment: vi.fn(),
  deleteTaskComment: vi.fn(),
  listTaskComments: vi.fn(),
  updateTaskComment: vi.fn(),
}));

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
  vi.clearAllMocks();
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
    Object.defineProperty(HTMLDialogElement.prototype, "close", closeDescriptor);
  } else {
    Reflect.deleteProperty(HTMLDialogElement.prototype, "close");
  }
});

describe("TaskArchive", () => {
  it("menampilkan skeleton arsip saat data masih dimuat", () => {
    render(
      <TaskArchive
        items={[]}
        loading
        busy={false}
        onRestore={vi.fn()}
        onDelete={vi.fn()}
      />,
    );

    const skeleton = screen.getByRole("status", {
      name: t("auth.form.loading"),
    });
    expect(skeleton.getAttribute("aria-busy")).toBe("true");
    expect(skeleton.querySelector('[aria-hidden="true"]')).not.toBeNull();
    expect(skeleton.querySelector(".animate-pulse")).toBeNull();
    expect(screen.queryByText(t("tasks.archive.empty"))).toBeNull();
  });

  it("menampilkan pesan kosong saat tidak ada task terarsip", () => {
    render(
      <TaskArchive
        items={[]}
        loading={false}
        busy={false}
        onRestore={vi.fn()}
        onDelete={vi.fn()}
      />,
    );

    expect(screen.getByText(t("tasks.archive.empty"))).toBeTruthy();
  });

  it("menampilkan baris arsip dengan ruang dan aksi responsif", () => {
    const onDelete = vi.fn();
    render(
      <TaskArchive
        items={[
          {
            id: "archived-task",
            title: "Archived task",
            details: "Archived details",
            status: "done",
            position: 0,
            started_at: null,
            archived_at: "2026-12-10T12:00:00Z",
            created_at: "2026-12-01T10:00:00Z",
            updated_at: "2026-12-10T12:00:00Z",
          },
        ]}
        loading={false}
        busy={false}
        onRestore={vi.fn()}
        onDelete={onDelete}
      />,
    );

    const row = screen.getByRole("article");
    const archiveList = row.parentElement as HTMLElement;
    expect(archiveList.classList.contains("rounded")).toBe(true);
    expect(archiveList.style.borderRadius).toBe("4px");
    expect(row.className).toContain("min-h-20");
    expect(row.className).toContain("sm:grid-cols-[minmax(0,1fr)_auto]");
    expect(row.className).toContain("sm:py-4");
    expect(row.className).toContain("relative");
    expect(row.className).toContain("pr-12");
    expect(row.querySelector("h3")?.className).toContain("sm:text-base");
    const moreActionsButton = within(row).getByRole("button", {
      name: t("tasks.archive.more_actions", { title: "Archived task" }),
    });
    expect(moreActionsButton.className).toContain("inline-flex");
    expect(moreActionsButton.className).toContain("items-center");
    expect(moreActionsButton.className).toContain("justify-center");
    const actionsWrapper = moreActionsButton.parentElement
      ?.parentElement as HTMLElement;
    expect(actionsWrapper.className).toContain("absolute");
    expect(actionsWrapper.className).toContain("right-3");
    expect(actionsWrapper.className).toContain("top-3");
    expect(actionsWrapper.className).toContain("sm:static");
    fireEvent.click(moreActionsButton);
    const menu = screen.getByRole("menu");
    expect(menu.parentElement).toBe(document.body);
    expect(menu.className).toContain("fixed");
    expect(menu.className).toContain("z-[70]");
    expect(screen.getAllByRole("menuitem")).toHaveLength(3);
    fireEvent.click(
      screen.getByRole("menuitem", {
        name: t("tasks.delete_aria", { title: "Archived task" }),
      }),
    );
    expect(onDelete).toHaveBeenCalledWith("archived-task");
    expect(screen.queryByRole("menu")).toBeNull();
  });

  it("membedakan arsip tanpa hasil pencarian dari arsip kosong", () => {
    render(
      <TaskArchive
        items={[]}
        loading={false}
        busy={false}
        searchEmpty
        onRestore={vi.fn()}
        onDelete={vi.fn()}
      />,
    );

    expect(screen.getByRole("status").textContent).toBe(
      t("tasks.search.no_results"),
    );
    expect(screen.queryByText(t("tasks.archive.empty"))).toBeNull();
  });

  it("membuka komentar arsip dengan balasan tanpa kontrol mutasi", async () => {
    vi.mocked(listTaskComments).mockResolvedValue({
      comments: [
        {
          id: "archived-root",
          workspace_id: "ws-1",
          task_id: "archived-task",
          parent_comment_id: null,
          reply_to_comment_id: null,
          body: "Archived root comment",
          commented_at: "2026-12-10T10:00:00Z",
          edited_at: null,
          author: { id: "user-1", email: "author@example.com" },
          reply_count: 1,
          replies: [
            {
              id: "archived-reply",
              workspace_id: "ws-1",
              task_id: "archived-task",
              parent_comment_id: "archived-root",
              reply_to_comment_id: "archived-root",
              body: "Archived reply",
              commented_at: "2026-12-10T11:00:00Z",
              edited_at: null,
              author: { id: "user-1", email: "author@example.com" },
            },
          ],
          has_more_replies: false,
        },
      ],
      next_cursor: null,
    });

    render(
      <TaskArchive
        items={[
          {
            id: "archived-task",
            workspace_id: "ws-1",
            title: "Archived task",
            details: "Archived details",
            status: "done",
            position: 0,
            started_at: null,
            archived_at: "2026-12-10T12:00:00Z",
            created_at: "2026-12-01T10:00:00Z",
            updated_at: "2026-12-10T12:00:00Z",
          },
        ]}
        loading={false}
        busy={false}
        username="member@example.com"
        workspaceID="ws-1"
        currentUserID="user-1"
        isWorkspaceOwner
        onRestore={vi.fn()}
        onDelete={vi.fn()}
      />,
    );

    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.archive.more_actions", { title: "Archived task" }),
      }),
    );
    fireEvent.click(
      screen.getByRole("menuitem", {
        name: t("tasks.archive.view_task", { title: "Archived task" }),
      }),
    );

    expect(await screen.findByText("Archived root comment")).toBeTruthy();
    expect(await screen.findByText("Archived reply")).toBeTruthy();
    expect(await screen.findByText(t("tasks.comments.read_only"))).toBeTruthy();
    expect(listTaskComments).toHaveBeenCalledWith(
      "member@example.com",
      "archived-task",
      "ws-1",
      undefined,
    );
    expect(screen.queryByLabelText(t("tasks.comments.new_label"))).toBeNull();
    expect(
      screen.queryByRole("button", {
        name: t("tasks.comments.reply_to", { author: "author@example.com" }),
      }),
    ).toBeNull();
    expect(
      screen.queryByRole("button", {
        name: t("tasks.comments.edit_for", { author: "author@example.com" }),
      }),
    ).toBeNull();
    expect(
      screen.queryByRole("button", {
        name: t("tasks.comments.delete_for", { author: "author@example.com" }),
      }),
    ).toBeNull();
    await waitFor(() => expect(screen.getByRole("dialog")).toBeTruthy());
  });
});
