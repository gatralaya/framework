import { useState, type DragEvent } from "react";
import { t, getLang } from "../../../../modules/index/view/i18n";
import { Button } from "../../../../components/button";
import { CloseButton } from "../../../../components/close-button";
import { Dropdown } from "../../../../components/dropdown";
import {
  MarkdownComposerModal,
  type MarkdownComposerValue,
} from "../../../../components/markdown-composer";
import {
  TASK_STATUSES,
  type TaskGroup,
  type TaskItem,
  type TaskStatus,
  type WorkspaceMember,
} from "../types";
import { taskComposerLabels } from "./taskComposerLabels";
import { TaskStatusMenu } from "./TaskStatusMenu";

type Props = {
  item: TaskItem;
  groups?: TaskGroup[];
  members?: WorkspaceMember[];
  busy: boolean;
  canMoveUp: boolean;
  canMoveDown: boolean;
  moveUpPosition: number;
  moveDownPosition: number;
  dropPosition: number;
  variant?: "board" | "list";
  draggable?: boolean;
  onStatusChange: (item: TaskItem, status: TaskStatus) => void;
  onMove: (item: TaskItem, position: number) => void;
  onArchive: (id: string) => void;
  onRemove: (id: string) => void;
  onUpdateTask: (
    item: TaskItem,
    updates: { title: string; details: string },
  ) => Promise<void>;
  onAssign?: (item: TaskItem, assigneeID: string | null) => Promise<void>;
  onDropTask?: (
    sourceID: string,
    status: TaskStatus,
    position: number,
  ) => void;
};

function formatCreatedAt(value: string) {
  return new Intl.DateTimeFormat(getLang(), {
    dateStyle: "short",
    timeStyle: "short",
  }).format(new Date(value));
}

function AssigneeAvatar({
  email,
  size = 20,
}: {
  email: string;
  size?: number;
}) {
  return (
    <span
      role="img"
      aria-label={email}
      title={email}
      style={{ width: size, height: size, fontSize: Math.round(size * 0.45) }}
      className="flex shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-sky-500 to-indigo-600 font-bold text-white"
    >
      {email.charAt(0).toUpperCase()}
    </span>
  );
}

export function TaskCard({
  item,
  groups = TASK_STATUSES.map((id, position) => ({
    id,
    name: id,
    position,
    is_done: id === "done",
    is_default: true,
    created_at: "",
    updated_at: "",
  })),
  members = [],
  busy,
  canMoveUp,
  canMoveDown,
  moveUpPosition,
  moveDownPosition,
  dropPosition,
  variant = "board",
  draggable = false,
  onStatusChange,
  onMove,
  onArchive,
  onRemove,
  onUpdateTask,
  onAssign,
  onDropTask,
}: Props) {
  const [isEditing, setIsEditing] = useState(false);
  const [titleDraft, setTitleDraft] = useState(item.title);
  const [detailsDraft, setDetailsDraft] = useState(item.details);
  const [assigning, setAssigning] = useState(false);
  const [assignError, setAssignError] = useState("");

  const openDetails = () => {
    setTitleDraft(item.title);
    setDetailsDraft(item.details);
    setIsEditing(true);
  };

  const saveTask = ({ title, content }: MarkdownComposerValue) => {
    const trimmedTitle = title?.trim();
    if (!trimmedTitle) throw new Error(t("err.empty_title"));
    return onUpdateTask(item, { title: trimmedTitle, details: content });
  };

  const changeAssignee = async (value: string) => {
    if (!onAssign) return;
    setAssigning(true);
    setAssignError("");
    try {
      await onAssign(item, value === "" ? null : value);
    } catch (err: unknown) {
      setAssignError(
        err instanceof Error ? err.message : t("tasks.assignment.assign_failed"),
      );
    } finally {
      setAssigning(false);
    }
  };

  const handleDrop = (event: DragEvent<HTMLElement>) => {
    if (!onDropTask) return;
    event.preventDefault();
    event.stopPropagation();
    const sourceID = event.dataTransfer.getData("text/plain");
    if (sourceID) onDropTask(sourceID, item.status, dropPosition);
  };

  const statusMenu = (
    <TaskStatusMenu
      taskID={item.id}
      taskTitle={item.title}
      status={item.status}
      groups={groups}
      disabled={busy}
      onChange={(status) => onStatusChange(item, status)}
    />
  );

  const timestamp = (
    <time
      dateTime={item.created_at}
      className="inline-block w-fit max-w-max shrink-0 whitespace-nowrap text-[11px] leading-4 text-slate-400 dark:text-slate-500"
    >
      {formatCreatedAt(item.created_at)}
    </time>
  );

  const titleButton = (
    <button
      type="button"
      onClick={openDetails}
      aria-label={t("tasks.details_toggle", { title: item.title })}
      aria-haspopup="dialog"
      className={`min-w-0 break-words text-left text-sm font-medium leading-5 text-slate-800 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:text-slate-100 ${
        variant === "list" ? "flex-1" : "inline-block max-w-full"
      }`}
    >
      {item.title}
      {variant === "board" && (
        <span className="whitespace-nowrap font-normal text-[11px] leading-4 text-slate-400 dark:text-slate-500">
          <span aria-hidden="true"> · </span>
          {timestamp}
        </span>
      )}
    </button>
  );

  const assigneeAvatar = item.assignee ? (
    <AssigneeAvatar email={item.assignee.email} />
  ) : null;

  return (
    <>
      <article
        data-task-id={item.id}
        draggable={draggable && !busy}
        onDragStart={(event) => {
          event.dataTransfer.setData("text/plain", item.id);
          event.dataTransfer.effectAllowed = "move";
        }}
        onDragOver={(event) => {
          if (!onDropTask) return;
          event.preventDefault();
          event.dataTransfer.dropEffect = "move";
        }}
        onDrop={handleDrop}
        className={
          variant === "list"
            ? "grid gap-x-2 gap-y-1 px-2.5 py-1.5 sm:px-3 xl:grid-cols-[minmax(0,1fr)_auto] xl:items-center"
            : `border border-slate-100 bg-white p-2 dark:border-slate-800/70 dark:bg-slate-950${draggable ? " cursor-grab active:cursor-grabbing" : ""}`
        }
      >
        <div className="min-w-0">
          {variant === "list" ? (
            <div className="flex min-w-0 items-baseline gap-2">
              {assigneeAvatar && (
                <span className="shrink-0 self-center">{assigneeAvatar}</span>
              )}
              {titleButton}
              {timestamp}
            </div>
          ) : (
            <div className="flex min-w-0 items-start gap-2">
              {assigneeAvatar && (
                <span className="mt-0.5 shrink-0">{assigneeAvatar}</span>
              )}
              <div className="min-w-0 flex-1">
                {titleButton}
              </div>
            </div>
          )}
        </div>
        <div
          className={`flex items-center gap-2 ${
            variant === "list"
              ? "justify-between"
              : "mt-1.5 justify-between"
          }`}
        >
          {statusMenu}
          <div className="flex shrink-0 items-center">
            <Button
              variant="bare"
              disabled={busy || !canMoveUp}
              aria-label={t("tasks.move_up", { title: item.title })}
              onClick={() => onMove(item, moveUpPosition)}
              className="h-6 w-6 text-slate-500 hover:bg-slate-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:text-slate-400 dark:hover:bg-slate-800"
            >
              ↑
            </Button>
            <Button
              variant="bare"
              disabled={busy || !canMoveDown}
              aria-label={t("tasks.move_down", { title: item.title })}
              onClick={() => onMove(item, moveDownPosition)}
              className="h-6 w-6 text-slate-500 hover:bg-slate-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:text-slate-400 dark:hover:bg-slate-800"
            >
              ↓
            </Button>
            {item.status === "done" && (
              <Button
                variant="bare"
                disabled={busy}
                aria-label={t("tasks.archive.archive_task", {
                  title: item.title,
                })}
                onClick={() => onArchive(item.id)}
                className="inline-flex h-7 w-7 items-center justify-center text-slate-500 hover:bg-slate-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:text-slate-400 dark:hover:bg-slate-800"
              >
                <svg
                  aria-hidden="true"
                  viewBox="0 0 16 16"
                  className="h-4 w-4"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="1.4"
                >
                  <path d="M2.5 5.5h11v8h-11zM1.5 2.5h13v3h-13zM6 8.5h4" />
                </svg>
              </Button>
            )}
            <CloseButton
              disabled={busy}
              onClick={() => onRemove(item.id)}
              aria-label={t("tasks.delete_aria", { title: item.title })}
              className="text-slate-400 hover:text-red-600 dark:hover:text-red-400"
            />
          </div>
        </div>
      </article>
      <MarkdownComposerModal
        id={`task-details-${item.id}`}
        open={isEditing}
        title={t("tasks.edit_task")}
        leading={
          item.assignee ? (
            <AssigneeAvatar email={item.assignee.email} size={32} />
          ) : undefined
        }
        description={
          <div className="space-y-1">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
              <time
                dateTime={item.created_at}
                className="text-slate-500 dark:text-slate-400"
              >
                {t("tasks.created_at", { date: formatCreatedAt(item.created_at) })}
              </time>
              {onAssign && members.length > 0 ? (
                <>
                  <span aria-hidden="true">·</span>
                  <div className="inline-flex min-w-0 items-center gap-1.5">
                    <span className="shrink-0 text-slate-500 dark:text-slate-400">
                      {t("tasks.assignment.label")}
                    </span>
                    <Dropdown
                      id={`task-assignee-${item.id}`}
                      ariaLabel={t("tasks.assignment.change")}
                      value={item.assignee?.id ?? ""}
                      options={[
                        { value: "", label: t("tasks.assignment.none") },
                        ...members.map((member) => ({
                          value: member.id,
                          label: member.email,
                        })),
                      ]}
                      disabled={busy || assigning}
                      onChange={(value) => void changeAssignee(value)}
                      triggerClassName="max-w-56"
                      renderTrigger={(option) => (
                        <span className="truncate">
                          {option?.label ?? t("tasks.assignment.none")}
                        </span>
                      )}
                    />
                  </div>
                </>
              ) : (
                <>
                  <span aria-hidden="true">·</span>
                  <span className="text-slate-500 dark:text-slate-400">
                    {item.assignee
                      ? `${t("tasks.assignment.label")}: ${item.assignee.email}`
                      : t("tasks.assignment.unassigned")}
                  </span>
                </>
              )}
              {item.assignee && item.assigned_by && item.assigned_at && (
                <>
                  <span aria-hidden="true">·</span>
                  <span className="text-slate-500 dark:text-slate-400">
                    {t("tasks.assignment.assigned_by", {
                      email: item.assigned_by.email,
                      date: formatCreatedAt(item.assigned_at),
                    })}
                  </span>
                </>
              )}
            </div>
            {assignError && (
              <p role="alert" className="text-red-600 dark:text-red-400">
                {assignError}
              </p>
            )}
          </div>
        }
        closeLabel={t("tasks.details_close", { title: item.title })}
        titleField={{
          id: `task-title-${item.id}`,
          label: t("tasks.title_label"),
          placeholder: t("tasks.title_ph"),
          value: titleDraft,
          required: true,
          onChange: setTitleDraft,
        }}
        value={detailsDraft}
        onChange={setDetailsDraft}
        saveDisabled={
          titleDraft.trim() === "" ||
          (titleDraft === item.title && detailsDraft === item.details)
        }
        labels={taskComposerLabels(
          t("tasks.details_save"),
          t("tasks.details_saving"),
          t("tasks.error_update"),
        )}
        onSave={saveTask}
        onClose={() => setIsEditing(false)}
      />
    </>
  );
}
