import { useEffect, useState, type DragEvent } from "react";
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

function formatRelativeTime(value: string, now: number) {
  const differenceInSeconds = (new Date(value).getTime() - now) / 1000;
  const absoluteDifference = Math.abs(differenceInSeconds);
  const relativeTime = new Intl.RelativeTimeFormat(getLang(), {
    numeric: "auto",
  });

  if (absoluteDifference < 45) return relativeTime.format(0, "second");

  const units: {
    unit: Intl.RelativeTimeFormatUnit;
    seconds: number;
    threshold: number;
  }[] = [
    { unit: "minute", seconds: 60, threshold: 45 * 60 },
    { unit: "hour", seconds: 60 * 60, threshold: 22 * 60 * 60 },
    { unit: "day", seconds: 24 * 60 * 60, threshold: 26 * 24 * 60 * 60 },
    { unit: "month", seconds: 30 * 24 * 60 * 60, threshold: 320 * 24 * 60 * 60 },
    { unit: "year", seconds: 365 * 24 * 60 * 60, threshold: Infinity },
  ];
  const { unit, seconds } =
    units.find(({ threshold }) => absoluteDifference < threshold) ??
    units[units.length - 1]!;

  return relativeTime.format(
    Math.round(differenceInSeconds / seconds),
    unit,
  );
}

function AssigneeAvatar({
  email,
  size = 20,
}: {
  email?: string;
  size?: number;
}) {
  const label = email ?? t("tasks.assignment.none");

  return (
    <span
      role="img"
      aria-label={label}
      title={label}
      style={{ width: size, height: size, fontSize: Math.round(size * 0.45) }}
      className={`flex shrink-0 items-center justify-center rounded-full font-bold ${
        email
          ? "bg-gradient-to-br from-sky-500 to-indigo-600 text-white"
          : "bg-slate-200 text-slate-500 dark:bg-slate-700 dark:text-slate-300"
      }`}
    >
      {email ? (
        email.charAt(0).toUpperCase()
      ) : (
        <svg
          aria-hidden="true"
          viewBox="0 0 16 16"
          className="h-3.5 w-3.5"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.4"
        >
          <circle cx="8" cy="5" r="2.5" />
          <path d="M3.5 13c.3-2.2 2.1-3.5 4.5-3.5s4.2 1.3 4.5 3.5" />
        </svg>
      )}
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
  const [now, setNow] = useState(() => Date.now());
  const [titleDraft, setTitleDraft] = useState(item.title);
  const [detailsDraft, setDetailsDraft] = useState(item.details);
  const [assigning, setAssigning] = useState(false);
  const [assignError, setAssignError] = useState("");

  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 60_000);
    return () => window.clearInterval(timer);
  }, []);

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
      {formatRelativeTime(item.created_at, now)}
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
      <span className="whitespace-nowrap font-normal text-[11px] leading-4 text-slate-400 dark:text-slate-500">
        <span aria-hidden="true"> · </span>
        {timestamp}
      </span>
    </button>
  );

  const assigneeAvatar = (
    <AssigneeAvatar email={item.assignee?.email} />
  );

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
            : `rounded-lg border border-slate-200 bg-white p-3 shadow-sm transition-shadow hover:shadow-md dark:border-slate-800 dark:bg-slate-950${draggable ? " cursor-grab active:cursor-grabbing" : ""}`
        }
      >
        <div className="min-w-0">
          {variant === "list" ? (
            <div className="flex min-w-0 items-baseline gap-2">
              <span className="shrink-0 self-center">{assigneeAvatar}</span>
              {titleButton}
            </div>
          ) : (
            <div className="flex min-w-0 items-start gap-2">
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
              : "mt-2 justify-between"
          }`}
        >
          {statusMenu}
          <div className="flex shrink-0 items-center">
            {variant === "board" && (
              <span className="mr-1">{assigneeAvatar}</span>
            )}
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
        description={
          <div className="space-y-1">
            <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-[11px] md:flex-nowrap">
              <time
                dateTime={item.created_at}
                className="text-slate-500 dark:text-slate-400 md:whitespace-nowrap"
              >
                {t("tasks.created_at", {
                  date: formatRelativeTime(item.created_at, now),
                })}
              </time>
              {onAssign && members.length > 0 ? (
                <div className="inline-flex min-w-0 items-center gap-1.5">
                  <span aria-hidden="true" className="shrink-0">·</span>
                  <Dropdown
                    id={`task-assignee-${item.id}`}
                    ariaLabel={t("tasks.assignment.change", {
                      assignee:
                        item.assignee?.email ?? t("tasks.assignment.none"),
                    })}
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
                    triggerClassName="!gap-1 !p-1 !text-[11px]"
                    renderTrigger={(option) => (
                      <AssigneeAvatar
                        email={option?.value ? option.label : undefined}
                      />
                    )}
                  />
                </div>
              ) : (
                <span className="inline-flex items-center gap-1.5 text-slate-500 dark:text-slate-400 md:whitespace-nowrap">
                  <span aria-hidden="true" className="shrink-0">·</span>
                  {item.assignee
                    ? `${t("tasks.assignment.label")}: ${item.assignee.email}`
                    : t("tasks.assignment.unassigned")}
                </span>
              )}
              {item.assignee && item.assigned_by && item.assigned_at && (
                <span className="inline-flex min-w-0 items-center gap-1.5 text-slate-500 dark:text-slate-400 md:whitespace-nowrap">
                  <span aria-hidden="true" className="shrink-0">·</span>
                  {t("tasks.assignment.assigned_by", {
                    email: item.assigned_by.email,
                    date: formatRelativeTime(item.assigned_at, now),
                  })}
                </span>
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
