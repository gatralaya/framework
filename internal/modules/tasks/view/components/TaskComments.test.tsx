import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { t } from "../../../../modules/index/view/i18n";
import {
  createTaskComment,
  deleteTaskComment,
  listTaskComments,
  updateTaskComment,
} from "../api";
import type { TaskCommentThread } from "../types";
import { TaskComments } from "./TaskComments";

vi.mock("../api", () => ({
  createTaskComment: vi.fn(),
  deleteTaskComment: vi.fn(),
  listTaskComments: vi.fn(),
  updateTaskComment: vi.fn(),
}));

const root: TaskCommentThread = {
  id: "root-1",
  workspace_id: "ws-1",
  task_id: "subtask-1",
  parent_comment_id: null,
  reply_to_comment_id: null,
  body: "<img src=x onerror=alert(1)>\nline two",
  commented_at: "2026-12-10T10:00:00Z",
  edited_at: null,
  author: { id: "user-1", email: "author@example.com" },
  reply_count: 1,
  replies: [
    {
      id: "reply-1",
      workspace_id: "ws-1",
      task_id: "subtask-1",
      parent_comment_id: "root-1",
      reply_to_comment_id: "root-1",
      body: "A reply",
      commented_at: "2026-12-10T11:00:00Z",
      edited_at: null,
      author: { id: "user-2", email: "reply@example.com" },
    },
  ],
  has_more_replies: false,
};

function renderComments(props: Partial<Parameters<typeof TaskComments>[0]> = {}) {
  return render(
    <TaskComments
      taskID="subtask-1"
      taskTitle="Subtask"
      username="member@example.com"
      workspaceID="ws-1"
      currentUserID="user-1"
      isWorkspaceOwner={false}
      open
      {...props}
    />,
  );
}

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  vi.unstubAllGlobals();
});

describe("TaskComments", () => {
  it("loads the target task thread, preserves plain-text newlines, and gates author actions", async () => {
    vi.mocked(listTaskComments).mockResolvedValue({
      comments: [root],
      next_cursor: null,
    });
    const { container } = renderComments();

    expect(await screen.findByText(/<img src=x onerror=alert\(1\)>/)).toBeTruthy();
    expect(listTaskComments).toHaveBeenCalledWith(
      "member@example.com",
      "subtask-1",
      "ws-1",
      undefined,
    );
    expect(container.querySelector("img")).toBeNull();
    expect(container.querySelector("[data-comment-id='root-1'] p")?.className).toContain(
      "whitespace-pre-wrap",
    );
    expect(
      screen.getByRole("button", {
        name: t("tasks.comments.edit_for", { author: "author@example.com" }),
      }),
    ).toBeTruthy();
    expect(
      screen.getByRole("button", {
        name: t("tasks.comments.delete_for", { author: "author@example.com" }),
      }),
    ).toBeTruthy();
    expect(
      screen.getByRole("button", {
        name: t("tasks.comments.collapse_replies", { count: "1" }),
      }),
    ).toBeTruthy();
  });

  it("submits a root and a reply with its root and direct reply context", async () => {
    vi.mocked(listTaskComments).mockResolvedValue({
      comments: [root],
      next_cursor: null,
    });
    vi.mocked(createTaskComment)
      .mockResolvedValueOnce({
        comment: { ...root, id: "root-2", body: "Root note" },
      })
      .mockResolvedValueOnce({
        comment: {
          ...root.replies[0]!,
          id: "reply-2",
          body: "Response",
          reply_to_comment_id: "root-1",
        },
      })
      .mockResolvedValueOnce({
        comment: {
          ...root.replies[0]!,
          id: "reply-3",
          body: "Nested context reply",
          reply_to_comment_id: "reply-1",
        },
      });
    renderComments();

    const rootInput = await screen.findByLabelText(t("tasks.comments.new_label"));
    fireEvent.change(rootInput, { target: { value: "  Root note  " } });
    fireEvent.click(screen.getByRole("button", { name: t("tasks.comments.submit") }));
    await waitFor(() =>
      expect(createTaskComment).toHaveBeenCalledWith(
        "member@example.com",
        "subtask-1",
        "Root note",
        "ws-1",
      ),
    );

    fireEvent.click(
      within(document.querySelector("[data-comment-id='root-1']")!).getByRole(
        "button",
        { name: t("tasks.comments.reply_to", { author: "author@example.com" }) },
      ),
    );
    const replyInput = await screen.findByLabelText(
      t("tasks.comments.reply_label", { title: "Subtask" }),
    );
    fireEvent.change(replyInput, { target: { value: "Response" } });
    fireEvent.click(
      within(replyInput.closest("form")!).getByRole("button", {
        name: t("tasks.comments.reply"),
      }),
    );
    await waitFor(() =>
      expect(createTaskComment).toHaveBeenLastCalledWith(
        "member@example.com",
        "subtask-1",
        "Response",
        "ws-1",
        "root-1",
        "root-1",
      ),
    );
    await waitFor(() =>
      expect(
        screen.queryByLabelText(t("tasks.comments.reply_label", { title: "Subtask" })),
      ).toBeNull(),
    );

    fireEvent.click(
      within(document.querySelector("[data-comment-id='root-1']")!.parentElement!).getByRole("button", {
        name: t("tasks.comments.collapse_replies", { count: "2" }),
      }),
    );
    fireEvent.click(
      within(document.querySelector("[data-comment-id='root-1']")!.parentElement!).getByRole("button", {
        name: t("tasks.comments.expand_replies", { count: "2" }),
      }),
    );
    fireEvent.click(
      within(document.querySelector("[data-comment-id='reply-1']")!).getByRole(
        "button",
        { name: t("tasks.comments.reply_to", { author: "reply@example.com" }) },
      ),
    );
    expect(
      screen.getByText(
        t("tasks.comments.replying_to", { author: "reply@example.com" }),
      ),
    ).toBeTruthy();
    const replyToReplyForm = screen.getByLabelText(
      t("tasks.comments.reply_label", { title: "Subtask" }),
    ).closest("form")!;
    fireEvent.change(
      within(replyToReplyForm).getByLabelText(
        t("tasks.comments.reply_label", { title: "Subtask" }),
      ),
      { target: { value: "Nested context reply" } },
    );
    fireEvent.click(
      within(replyToReplyForm).getByRole("button", {
        name: t("tasks.comments.reply"),
      }),
    );
    await waitFor(() =>
      expect(createTaskComment).toHaveBeenLastCalledWith(
        "member@example.com",
        "subtask-1",
        "Nested context reply",
        "ws-1",
        "root-1",
        "reply-1",
      ),
    );
  });

  it("paginates root threads and shows API errors to the user", async () => {
    vi.mocked(listTaskComments)
      .mockResolvedValueOnce({ comments: [root], next_cursor: "20" })
      .mockResolvedValueOnce({ comments: [], next_cursor: null });
    renderComments();

    const more = await screen.findByRole("button", {
      name: t("tasks.comments.load_more"),
    });
    fireEvent.click(more);
    await waitFor(() => expect(listTaskComments).toHaveBeenCalledTimes(2));
    expect(listTaskComments).toHaveBeenLastCalledWith(
      "member@example.com",
      "subtask-1",
      "ws-1",
      "20",
    );
    expect(screen.queryByRole("button", { name: t("tasks.comments.load_more") })).toBeNull();

    vi.mocked(createTaskComment).mockRejectedValueOnce(new Error("not allowed"));
    fireEvent.change(screen.getByLabelText(t("tasks.comments.new_label")), {
      target: { value: "Rejected" },
    });
    fireEvent.click(screen.getByRole("button", { name: t("tasks.comments.submit") }));
    expect((await screen.findByRole("alert")).textContent).toContain("not allowed");
    expect(screen.queryByText(t("tasks.comments.empty"))).toBeNull();
  });

  it("does not mistake a failed initial load for an empty comment list", async () => {
    vi.mocked(listTaskComments).mockRejectedValue(new Error("offline"));
    renderComments();

    expect((await screen.findByRole("alert")).textContent).toContain("offline");
    expect(screen.queryByText(t("tasks.comments.empty"))).toBeNull();
    expect(screen.getByRole("button", { name: t("tasks.comments.retry") })).toBeTruthy();
  });

  it("allows workspace owners to delete others' comments but not edit them", async () => {
    vi.mocked(listTaskComments).mockResolvedValue({
      comments: [{ ...root, author: { id: "user-2", email: "other@example.com" } }],
      next_cursor: null,
    });
    vi.mocked(deleteTaskComment).mockResolvedValue({});
    vi.stubGlobal("confirm", vi.fn().mockReturnValue(true));
    renderComments({ currentUserID: "owner-id", isWorkspaceOwner: true });

    await screen.findByText(/<img src=x onerror=alert\(1\)>/);
    const rootArticle = within(document.querySelector("[data-comment-id='root-1']")!);
    expect(
      rootArticle.queryByRole("button", {
        name: t("tasks.comments.edit_for", { author: "other@example.com" }),
      }),
    ).toBeNull();
    fireEvent.click(
      rootArticle.getByRole("button", {
        name: t("tasks.comments.delete_for", { author: "other@example.com" }),
      }),
    );
    await waitFor(() => expect(deleteTaskComment).toHaveBeenCalledWith(
      "member@example.com",
      "subtask-1",
      "root-1",
      "ws-1",
    ));
  });

  it("edits an authored comment through the inline editor", async () => {
    vi.mocked(listTaskComments).mockResolvedValue({
      comments: [root],
      next_cursor: null,
    });
    vi.mocked(updateTaskComment).mockResolvedValue({
      comment: { ...root, body: "Updated comment", edited_at: "2026-12-11T00:00:00Z" },
    });
    renderComments();

    await screen.findByText(/<img src=x onerror=alert\(1\)>/);
    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.comments.edit_for", { author: "author@example.com" }),
      }),
    );
    const editor = screen.getByLabelText(t("tasks.comments.edit_label"));
    fireEvent.change(editor, { target: { value: "  Updated comment  " } });
    fireEvent.click(screen.getByRole("button", { name: t("tasks.comments.save") }));

    await waitFor(() =>
      expect(updateTaskComment).toHaveBeenCalledWith(
        "member@example.com",
        "subtask-1",
        "root-1",
        "Updated comment",
        "ws-1",
      ),
    );
    expect(await screen.findByText("Updated comment")).toBeTruthy();
  });

  it("offers only root-author edits and visibly surfaces deletion failures", async () => {
    vi.mocked(listTaskComments).mockResolvedValue({
      comments: [root],
      next_cursor: null,
    });
    vi.mocked(deleteTaskComment).mockRejectedValueOnce(new Error("root has replies"));
    vi.stubGlobal("confirm", vi.fn().mockReturnValue(true));
    renderComments({ currentUserID: "user-1", isWorkspaceOwner: false });

    await screen.findByText(/<img src=x onerror=alert\(1\)>/);
    const rootArticle = within(document.querySelector("[data-comment-id='root-1']")!);
    expect(
      rootArticle.getByRole("button", {
        name: t("tasks.comments.edit_for", { author: "author@example.com" }),
      }),
    ).toBeTruthy();
    fireEvent.click(
      rootArticle.getByRole("button", {
        name: t("tasks.comments.delete_for", { author: "author@example.com" }),
      }),
    );
    expect((await screen.findByRole("alert")).textContent).toContain("root has replies");
  });
});
