import { useEffect, useState, type FormEvent } from "react";
import { Button } from "../../../../components/button";
import { t, getLang } from "../../../../modules/index/view/i18n";
import {
  createTaskComment,
  deleteTaskComment,
  listTaskComments,
  updateTaskComment,
} from "../api";
import type { TaskComment, TaskCommentThread } from "../types";

type Props = {
  taskID: string;
  taskTitle: string;
  username: string;
  workspaceID: string;
  currentUserID?: string;
  isWorkspaceOwner: boolean;
  open: boolean;
  readOnly?: boolean;
};

function relativeTime(value: string) {
  const difference = (new Date(value).getTime() - Date.now()) / 1000;
  const absolute = Math.abs(difference);
  const units: {
    unit: Intl.RelativeTimeFormatUnit;
    seconds: number;
    threshold: number;
  }[] = [
    { unit: "minute", seconds: 60, threshold: 45 * 60 },
    { unit: "hour", seconds: 3600, threshold: 22 * 3600 },
    { unit: "day", seconds: 86400, threshold: 26 * 86400 },
    { unit: "month", seconds: 30 * 86400, threshold: 320 * 86400 },
    { unit: "year", seconds: 365 * 86400, threshold: Infinity },
  ];
  if (absolute < 45) {
    return new Intl.RelativeTimeFormat(getLang(), { numeric: "auto" }).format(
      0,
      "second",
    );
  }
  const { unit, seconds } =
    units.find(({ threshold }) => absolute < threshold) ?? units[units.length - 1]!;
  return new Intl.RelativeTimeFormat(getLang(), { numeric: "auto" }).format(
    Math.round(difference / seconds),
    unit,
  );
}

function authorName(comment: TaskComment) {
  return comment.author?.email ?? t("tasks.comments.unknown_author");
}

function CommentBody({
  comment,
}: {
  comment: TaskComment;
}) {
  return (
    <div className="min-w-0">
      <p className="whitespace-pre-wrap break-words text-sm text-slate-700 dark:text-slate-300">
        {comment.body}
      </p>
    </div>
  );
}

export function TaskComments({
  taskID,
  taskTitle,
  username,
  workspaceID,
  currentUserID,
  isWorkspaceOwner,
  open,
  readOnly = false,
}: Props) {
  const [threads, setThreads] = useState<TaskCommentThread[]>([]);
  const [nextCursor, setNextCursor] = useState<string | null>(null);
  const [pageCount, setPageCount] = useState(1);
  const [loading, setLoading] = useState(false);
  const [loadingMore, setLoadingMore] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");
  const [draft, setDraft] = useState("");
  const [replyDraft, setReplyDraft] = useState("");
  const [replyingTo, setReplyingTo] = useState<{
    parentID: string;
    replyToID: string;
    author: string;
  } | null>(null);
  const [editing, setEditing] = useState<{ id: string; body: string } | null>(
    null,
  );
  const [expanded, setExpanded] = useState<Record<string, boolean>>({});

  const fetchPages = async (count: number) => {
    let cursor: string | undefined;
    const result: TaskCommentThread[] = [];
    let pagesLoaded = 0;
    for (let page = 0; page < count; page += 1) {
      const response = await listTaskComments(username, taskID, workspaceID, cursor);
      pagesLoaded += 1;
      result.push(...(response.comments ?? []));
      cursor = response.next_cursor ?? undefined;
      if (!cursor) break;
    }
    return { threads: result, nextCursor: cursor ?? null, pagesLoaded };
  };

  const reload = async (count = pageCount) => {
    setError("");
    setLoading(true);
    try {
      const response = await fetchPages(count);
      setThreads(response.threads);
      setNextCursor(response.nextCursor);
      setPageCount(Math.max(1, response.pagesLoaded));
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : t("tasks.comments.error_load"));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (!open || !username || !workspaceID) return;
    void reload(1);
  }, [open, taskID, username, workspaceID]);

  const loadMore = async () => {
    if (!nextCursor || loadingMore) return;
    setLoadingMore(true);
    setError("");
    try {
      const response = await listTaskComments(
        username,
        taskID,
        workspaceID,
        nextCursor,
      );
      setThreads((current) => {
        const byID = new Map(current.map((thread) => [thread.id, thread]));
        for (const thread of response.comments ?? []) byID.set(thread.id, thread);
        return [...byID.values()].sort((a, b) =>
          a.commented_at.localeCompare(b.commented_at),
        );
      });
      setNextCursor(response.next_cursor ?? null);
      setPageCount((current) => current + 1);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : t("tasks.comments.error_load"));
    } finally {
      setLoadingMore(false);
    }
  };

  const submitRoot = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const body = draft.trim();
    if (readOnly || !body || submitting) return;
    setSubmitting(true);
    setError("");
    try {
      const { comment } = await createTaskComment(username, taskID, body, workspaceID);
      setDraft("");
      const thread: TaskCommentThread = {
        ...comment,
        reply_count: 0,
        replies: [],
        has_more_replies: false,
      };
      setThreads((current) =>
        [...current.filter((item) => item.id !== comment.id), thread].sort((a, b) =>
          a.commented_at.localeCompare(b.commented_at),
        ),
      );
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : t("tasks.comments.error_submit"));
    } finally {
      setSubmitting(false);
    }
  };

  const submitReply = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const body = replyDraft.trim();
    if (readOnly || !body || !replyingTo || submitting) return;
    setSubmitting(true);
    setError("");
    try {
      const { comment } = await createTaskComment(
        username,
        taskID,
        body,
        workspaceID,
        replyingTo.parentID,
        replyingTo.replyToID,
      );
      setReplyDraft("");
      setReplyingTo(null);
      setExpanded((current) => ({ ...current, [replyingTo.parentID]: true }));
      setThreads((current) =>
        current.map((thread) => {
          if (thread.id !== replyingTo.parentID) return thread;
          const replies = [...thread.replies.filter((reply) => reply.id !== comment.id), comment]
            .sort((a, b) => a.commented_at.localeCompare(b.commented_at));
          const replyCount = thread.reply_count + 1;
          return {
            ...thread,
            replies,
            reply_count: replyCount,
            has_more_replies: thread.has_more_replies || replyCount > replies.length,
          };
        }),
      );
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : t("tasks.comments.error_submit"));
    } finally {
      setSubmitting(false);
    }
  };

  const saveEdit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const body = editing?.body.trim();
    if (readOnly || !editing || !body || submitting) return;
    setSubmitting(true);
    setError("");
    try {
      const { comment } = await updateTaskComment(
        username,
        taskID,
        editing.id,
        body,
        workspaceID,
      );
      setEditing(null);
      setThreads((current) =>
        current.map((thread) => ({
          ...thread,
          ...(thread.id === comment.id ? comment : {}),
          replies: thread.replies.map((reply) =>
            reply.id === comment.id ? comment : reply,
          ),
        })),
      );
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : t("tasks.comments.error_update"));
    } finally {
      setSubmitting(false);
    }
  };

  const removeComment = async (comment: TaskComment) => {
    if (readOnly) return;
    if (!window.confirm(t("tasks.comments.delete_confirm"))) return;
    setSubmitting(true);
    setError("");
    try {
      await deleteTaskComment(username, taskID, comment.id, workspaceID);
      if (editing?.id === comment.id) setEditing(null);
      if (replyingTo?.replyToID === comment.id) setReplyingTo(null);
      setThreads((current) =>
        current.flatMap((thread) => {
          if (thread.id === comment.id) return [];
          if (comment.parent_comment_id !== thread.id) return [thread];
          const replies = thread.replies.filter((reply) => reply.id !== comment.id);
          return [{
            ...thread,
            replies,
            reply_count: Math.max(0, thread.reply_count - 1),
            has_more_replies: thread.has_more_replies || thread.reply_count > replies.length,
          }];
        }),
      );
      await reload(pageCount);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : t("tasks.comments.error_delete"));
    } finally {
      setSubmitting(false);
    }
  };

  const canEdit = (comment: TaskComment) =>
    Boolean(currentUserID && comment.author?.id === currentUserID);
  const canDelete = (comment: TaskComment) =>
    canEdit(comment) || isWorkspaceOwner;
  const beginReply = (root: TaskComment, target: TaskComment) => {
    setReplyingTo({
      parentID: root.id,
      replyToID: target.id,
      author: authorName(target),
    });
    setReplyDraft("");
    setError("");
    setExpanded((current) => ({ ...current, [root.id]: true }));
  };

  const renderComment = (comment: TaskComment, root?: TaskComment) => {
    const ownComment = canEdit(comment);
    return (
      <article
        key={comment.id}
        className="min-w-0"
        data-comment-id={comment.id}
      >
        <div className="flex items-start gap-2">
          <span
            role="img"
            aria-label={authorName(comment)}
            className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-sky-500 to-indigo-600 text-xs font-bold text-white"
          >
            {authorName(comment).charAt(0).toUpperCase()}
          </span>
          <div className="min-w-0 flex-1">
            <div className="flex flex-wrap items-baseline gap-x-2">
              <span className="text-xs font-semibold text-slate-800 dark:text-slate-200">
                {authorName(comment)}
              </span>
              <time
                dateTime={comment.commented_at}
                title={new Intl.DateTimeFormat(getLang(), {
                  dateStyle: "medium",
                  timeStyle: "short",
                }).format(new Date(comment.commented_at))}
                className="text-[11px] text-slate-400 dark:text-slate-500"
              >
                {relativeTime(comment.commented_at)}
              </time>
              {comment.edited_at && (
                <span className="text-[11px] text-slate-400 dark:text-slate-500">
                  {t("tasks.comments.edited")}
                </span>
              )}
            </div>
            {editing?.id === comment.id && !readOnly ? (
              <form onSubmit={(event) => void saveEdit(event)} className="mt-1 space-y-1">
                <label className="sr-only" htmlFor={`comment-edit-${comment.id}`}>
                  {t("tasks.comments.edit_label")}
                </label>
                <textarea
                  id={`comment-edit-${comment.id}`}
                  value={editing.body}
                  maxLength={2000}
                  disabled={submitting}
                  onChange={(event) =>
                    setEditing((current) =>
                      current ? { ...current, body: event.target.value } : current,
                    )
                  }
                  className="min-h-20 w-full resize-y border border-slate-300 bg-white p-2 text-sm text-slate-800 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                />
                <div className="flex gap-2">
                  <Button
                    type="submit"
                    variant="secondary"
                    disabled={submitting || !editing.body.trim()}
                    className="px-2 py-1 text-xs"
                  >
                    {submitting ? t("tasks.comments.saving") : t("tasks.comments.save")}
                  </Button>
                  <Button
                    variant="bare"
                    disabled={submitting}
                    onClick={() => setEditing(null)}
                    className="px-2 py-1 text-xs text-slate-600 dark:text-slate-300"
                  >
                    {t("tasks.comments.cancel")}
                  </Button>
                </div>
              </form>
            ) : (
              <>
                <CommentBody comment={comment} />
                {!readOnly && <div className="mt-1 flex flex-wrap gap-x-3">
                  <Button
                    variant="bare"
                    disabled={submitting}
                    aria-label={t("tasks.comments.reply_to", {
                      author: authorName(comment),
                    })}
                    onClick={() => beginReply(root ?? comment, comment)}
                    className="text-xs text-indigo-600 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:text-indigo-400"
                  >
                    {t("tasks.comments.reply")}
                  </Button>
                  {ownComment && (
                    <Button
                      variant="bare"
                      disabled={submitting}
                      aria-label={t("tasks.comments.edit_for", {
                        author: authorName(comment),
                      })}
                      onClick={() => setEditing({ id: comment.id, body: comment.body })}
                      className="text-xs text-slate-600 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:text-slate-400"
                    >
                      {t("tasks.comments.edit")}
                    </Button>
                  )}
                  {canDelete(comment) && (
                    <Button
                      variant="bare"
                      disabled={submitting}
                      aria-label={t("tasks.comments.delete_for", {
                        author: authorName(comment),
                      })}
                      onClick={() => void removeComment(comment)}
                      className="text-xs text-red-600 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-red-500 dark:text-red-400"
                    >
                      {t("tasks.comments.delete")}
                    </Button>
                  )}
                </div>}
              </>
            )}
          </div>
        </div>
      </article>
    );
  };

  return (
    <section
      aria-labelledby={`task-comments-${taskID}-heading`}
      className="-mx-3 mt-4 border-t border-slate-200 px-3 pt-3 dark:border-slate-800 sm:-mx-4 sm:px-4"
      aria-busy={loading || loadingMore || submitting}
    >
      <div className="mb-3 flex items-center justify-between gap-2">
        <h3
          id={`task-comments-${taskID}-heading`}
          className="text-xs font-semibold text-slate-700 dark:text-slate-200"
        >
          {t("tasks.comments.title")}
        </h3>
        {!loading && (
          <span className="text-xs text-slate-500 dark:text-slate-400">
            {t("tasks.comments.count", {
              count: String(threads.reduce((total, thread) => total + thread.reply_count + 1, 0)),
            })}
          </span>
        )}
      </div>
      {readOnly && (
        <p className="mb-3 text-xs text-slate-500 dark:text-slate-400">
          {t("tasks.comments.read_only")}
        </p>
      )}

      {error && (
        <p role="alert" className="mb-2 text-xs text-red-600 dark:text-red-400">
          {error}
          {!loading && (
            <Button
              variant="bare"
              onClick={() => void reload()}
              className="ml-2 underline"
            >
              {t("tasks.comments.retry")}
            </Button>
          )}
        </p>
      )}

      {loading ? (
        <p role="status" aria-busy="true" className="mb-3 text-xs text-slate-500 dark:text-slate-400">
          {t("tasks.comments.loading")}
        </p>
      ) : threads.length === 0 && !error ? (
        <p className="mb-3 text-xs text-slate-500 dark:text-slate-400">
          {t("tasks.comments.empty")}
        </p>
      ) : threads.length > 0 ? (
        <ol className="space-y-4">
          {threads.map((thread) => {
            const isExpanded = expanded[thread.id] ?? thread.reply_count <= 3;
            const repliesID = `task-comment-replies-${thread.id}`;
            return (
              <li key={thread.id} className="min-w-0">
                {renderComment(thread)}
                {thread.reply_count > 0 && (
                  <div className="ml-9 mt-1">
                    <Button
                      variant="bare"
                      aria-expanded={isExpanded}
                      aria-controls={repliesID}
                      onClick={() =>
                        setExpanded((current) => ({
                          ...current,
                          [thread.id]: !isExpanded,
                        }))
                      }
                      className="text-xs font-medium text-indigo-600 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:text-indigo-400"
                    >
                      {t(
                        isExpanded
                          ? "tasks.comments.collapse_replies"
                          : "tasks.comments.expand_replies",
                        { count: String(thread.reply_count) },
                      )}
                    </Button>
                    <ol
                      id={repliesID}
                      hidden={!isExpanded}
                      className="mt-2 space-y-3 border-l-2 border-slate-200 pl-3 dark:border-slate-700"
                    >
                      {thread.replies.map((reply) => renderComment(reply, thread))}
                      {thread.has_more_replies && (
                        <li className="text-xs text-slate-500 dark:text-slate-400">
                          {t("tasks.comments.replies_limit")}
                        </li>
                      )}
                    </ol>
                  </div>
                )}
                {!readOnly && replyingTo?.parentID === thread.id && (
                  <form
                    onSubmit={(event) => void submitReply(event)}
                    className="ml-9 mt-2 space-y-1.5"
                  >
                    <p className="text-xs text-slate-500 dark:text-slate-400">
                      {t("tasks.comments.replying_to", { author: replyingTo.author })}
                    </p>
                    <label className="sr-only" htmlFor={`comment-reply-${thread.id}`}>
                      {t("tasks.comments.reply_label", { title: taskTitle })}
                    </label>
                    <textarea
                      id={`comment-reply-${thread.id}`}
                      value={replyDraft}
                      maxLength={2000}
                      disabled={submitting}
                      onChange={(event) => setReplyDraft(event.target.value)}
                      placeholder={t("tasks.comments.reply_placeholder")}
                      className="min-h-16 w-full resize-y border border-slate-300 bg-white p-2 text-sm text-slate-800 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                    />
                    <div className="flex gap-2">
                      <Button
                        type="submit"
                        variant="secondary"
                        disabled={submitting || !replyDraft.trim()}
                        className="px-2 py-1 text-xs"
                      >
                        {submitting ? t("tasks.comments.submitting") : t("tasks.comments.reply")}
                      </Button>
                      <Button
                        variant="bare"
                        disabled={submitting}
                        onClick={() => setReplyingTo(null)}
                        className="px-2 py-1 text-xs text-slate-600 dark:text-slate-300"
                      >
                        {t("tasks.comments.cancel")}
                      </Button>
                    </div>
                  </form>
                )}
              </li>
            );
          })}
        </ol>
      ) : null}

      {nextCursor && (
        <div className="my-3 text-center">
          <Button
            variant="bare"
            disabled={loadingMore}
            onClick={() => void loadMore()}
            className="px-2 py-1 text-xs font-medium text-indigo-600 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:text-indigo-400"
          >
            {loadingMore ? t("tasks.comments.loading_more") : t("tasks.comments.load_more")}
          </Button>
        </div>
      )}

      {!readOnly && (
        <form onSubmit={(event) => void submitRoot(event)} className="mt-3 space-y-1.5">
        <label className="text-xs font-medium text-slate-700 dark:text-slate-300" htmlFor={`comment-new-${taskID}`}>
          {t("tasks.comments.new_label")}
        </label>
        <textarea
          id={`comment-new-${taskID}`}
          value={draft}
          maxLength={2000}
          disabled={submitting}
          onChange={(event) => setDraft(event.target.value)}
          placeholder={t("tasks.comments.placeholder")}
          className="min-h-20 w-full resize-y border border-slate-300 bg-white p-2 text-sm text-slate-800 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
        />
        <div className="flex items-center justify-between gap-2">
          <span className="text-[11px] text-slate-400 dark:text-slate-500">
            {t("tasks.comments.character_count", {
              count: String(draft.length),
              max: "2000",
            })}
          </span>
          <Button
            type="submit"
            variant="primary"
            disabled={submitting || !draft.trim()}
            className="px-3 py-1.5 text-xs"
          >
            {submitting ? t("tasks.comments.submitting") : t("tasks.comments.submit")}
          </Button>
        </div>
        </form>
      )}
    </section>
  );
}
