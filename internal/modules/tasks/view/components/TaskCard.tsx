import { useEffect, useState, type DragEvent } from "react";
import { t, getLang } from "../../../../modules/app/view/i18n";
import { Button } from "../../../../components/button";
import { CloseButton } from "../../../../components/close-button";
import { Dropdown } from "../../../../components/dropdown";
import { TextField } from "../../../../components/text-field";
import {
  MarkdownComposerModal,
  type MarkdownComposerValue,
} from "../../../../components/markdown-composer";
import { MarkdownPreview } from "../../../../components/markdown-composer/MarkdownPreview";
import {
  TASK_STATUSES,
  type TaskGroup,
  type TaskItem,
  type TaskStatus,
  type WorkspaceMember,
  fromDateTimeLocalValue,
  toDateTimeLocalValue,
} from "../types";
import { taskComposerLabels } from "./taskComposerLabels";
import { TaskStatusMenu } from "./TaskStatusMenu";
import { TaskSubtasks } from "./TaskSubtasks";
import { TaskComments } from "./TaskComments";
import { AssigneeAvatar } from "./AssigneeAvatar";
import { formatRelativeTime } from "../taskDate";
import { uploadTaskAttachment } from "../api";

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
  draggable?: boolean;
  onStatusChange: (item: TaskItem, status: TaskStatus) => void;
  onMove: (item: TaskItem, position: number) => void;
  onArchive: (id: string) => void;
  onRemove: (id: string) => void;
  onUpdateTask: (
    item: TaskItem,
    updates: {
      title: string;
      details: string;
      started_at: string | null;
      due_date: string | null;
    },
  ) => Promise<void>;
  onAssign?: (item: TaskItem, assigneeID: string | null) => Promise<void>;
  onDropTask?: (
    sourceID: string,
    status: TaskStatus,
    position: number,
  ) => void;
  /** Semua task aktif di workspace; dipakai untuk menghitung subtask parent. */
  allTasks?: TaskItem[];
  onAddSubtask?: (
    parent: TaskItem,
    title: string,
    assigneeID: string | null,
  ) => boolean | void | Promise<boolean | void>;
  loadingSubtasks?: boolean;
  username?: string;
  workspaceID?: string;
  currentUserID?: string;
  isWorkspaceOwner?: boolean;
};

function formatTaskDateTime(value: string) {
  return new Intl.DateTimeFormat(getLang(), {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(new Date(value));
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
  draggable = false,
  onStatusChange,
  onMove,
  onArchive,
  onRemove,
  onUpdateTask,
  onAssign,
  onDropTask,
  allTasks = [],
  onAddSubtask,
  loadingSubtasks = false,
  username = "",
  workspaceID = "",
  currentUserID,
  isWorkspaceOwner = false,
}: Props) {
  const [isEditing, setIsEditing] = useState(false);
  const [now, setNow] = useState(() => Date.now());
  const [titleDraft, setTitleDraft] = useState(item.title);
  const [detailsDraft, setDetailsDraft] = useState(
    item.details.trim() ? item.details : item.title,
  );
  const [startedAtDraft, setStartedAtDraft] = useState(() =>
    toDateTimeLocalValue(item.started_at ?? ""),
  );
  const [dueDateDraft, setDueDateDraft] = useState(() =>
    toDateTimeLocalValue(item.due_date ?? ""),
  );
  const [assigning, setAssigning] = useState(false);
  const [assignError, setAssignError] = useState("");
  const ownerNamespace =
    members.find((member) => member.role === "owner")?.email ?? "";

  // Subtask adalah task biasa: relasinya berasal dari data workspace, bukan state duplikat.
  const subtasks = item.parent_task_id
    ? []
    : allTasks.filter((task) => task.parent_task_id === item.id);
  const parentTitle = item.parent_task_id
    ? allTasks.find((task) => task.id === item.parent_task_id)?.title ??
      item.parent?.title ??
      t("tasks.subtasks.parent_unknown")
    : "";

  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 60_000);
    return () => window.clearInterval(timer);
  }, []);

  const openDetails = () => {
    setTitleDraft(item.title);
    setDetailsDraft(item.details.trim() ? item.details : item.title);
    setStartedAtDraft(toDateTimeLocalValue(item.started_at ?? ""));
    setDueDateDraft(toDateTimeLocalValue(item.due_date ?? ""));
    setIsEditing(true);
  };

  const saveTask = ({ title, content }: MarkdownComposerValue) => {
    const trimmedTitle = title?.trim();
    if (!trimmedTitle) throw new Error(t("err.empty_title"));
    return onUpdateTask(item, {
      title: trimmedTitle,
      details: content.trim() ? content : trimmedTitle,
      started_at: startedAtDraft ? fromDateTimeLocalValue(startedAtDraft) : null,
      due_date: dueDateDraft
        ? fromDateTimeLocalValue(dueDateDraft)
        : null,
    });
  };

  const detailsUnchanged =
    titleDraft === item.title &&
    detailsDraft === (item.details.trim() ? item.details : item.title) &&
    startedAtDraft === toDateTimeLocalValue(item.started_at ?? "") &&
    dueDateDraft === toDateTimeLocalValue(item.due_date ?? "");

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

  const assigneeOptions = [
    { value: "", label: t("tasks.assignment.none") },
    ...members.map((member) => ({
      value: member.id,
      label: member.email,
    })),
  ];

  const renderAssigneeDropdown = (
    id: string,
    align: "left" | "right",
    triggerClassName: string,
    showCaretOnHover = false,
  ) => (
    <Dropdown
      id={id}
      ariaLabel={t("tasks.assignment.change", {
        assignee: item.assignee?.email ?? t("tasks.assignment.none"),
      })}
      value={item.assignee?.id ?? ""}
      options={assigneeOptions}
      disabled={busy || assigning}
      onChange={(value) => void changeAssignee(value)}
      align={align}
      showCaretOnHover={showCaretOnHover}
      triggerClassName={triggerClassName}
      renderTrigger={(option) => (
        <AssigneeAvatar email={option?.value ? option.label : undefined} />
      )}
    />
  );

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
      disabled={busy || !item.sprint_id}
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
      aria-label={
        subtasks.length > 0
          ? t("tasks.details_toggle_subtasks", {
              title: item.title,
              count: String(subtasks.length),
            })
          : t("tasks.details_toggle", { title: item.title })
      }
      aria-haspopup="dialog"
      className="inline-block max-w-full min-w-0 break-words text-left text-sm font-medium leading-5 text-slate-800 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:text-slate-100"
    >
      {item.title}
      {subtasks.length > 0 && (
        <span className="whitespace-nowrap font-normal text-[11px] leading-4 text-slate-400 dark:text-slate-500">
          <span aria-hidden="true"> · </span>
          {t(
            subtasks.length === 1
              ? "tasks.subtasks.card_count_one"
              : "tasks.subtasks.card_count_many",
            {
            count: String(subtasks.length),
            },
          )}
        </span>
      )}
      <span className="whitespace-nowrap font-normal text-[11px] leading-4 text-slate-400 dark:text-slate-500">
        <span aria-hidden="true"> · </span>
        {timestamp}
      </span>
    </button>
  );

  const assigneeAvatar = (
    <AssigneeAvatar email={item.assignee?.email} />
  );

  const cardAssignee =
    onAssign && members.length > 0
      ? renderAssigneeDropdown(
          `task-card-assignee-${item.id}`,
        "left",
          "!gap-0.5 !border-transparent !p-0.5",
          true,
        )
      : assigneeAvatar;

  const deleteButton = (
    <CloseButton
      disabled={busy}
      onClick={() => onRemove(item.id)}
      aria-label={t("tasks.delete_aria", { title: item.title })}
      className="-mt-1 text-slate-400 hover:text-red-600 dark:hover:text-red-400"
    />
  );

  const taskSubtasks = (readOnly: boolean) =>
    !item.parent_task_id && onAddSubtask ? (
      <TaskSubtasks
        parent={item}
        subtasks={subtasks}
        groups={groups}
        members={members}
        busy={busy}
        loading={loadingSubtasks}
        readOnly={readOnly}
        username={username}
        workspaceID={workspaceID || item.workspace_id || ""}
        currentUserID={currentUserID}
        isWorkspaceOwner={isWorkspaceOwner}
        onAdd={onAddSubtask}
        onUpdate={onUpdateTask}
        onStatusChange={onStatusChange}
        onAssign={onAssign}
        onRemove={onRemove}
      />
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
        className={`rounded-none border border-slate-200 bg-white p-3 shadow-sm transition-shadow hover:shadow-md dark:border-slate-800 dark:bg-slate-950${draggable ? " cursor-grab active:cursor-grabbing" : ""}`}
      >
        <div className="min-w-0">
          <div className="flex min-w-0 items-start gap-2">
            <div className="min-w-0 flex-1">
              {titleButton}
            </div>
            {deleteButton}
          </div>
          {item.parent_task_id && (
            <p
              data-task-parent={item.parent_task_id}
              className="mt-1 text-[11px] leading-4 text-slate-500 dark:text-slate-400"
            >
              {t("tasks.subtasks.parent_label", {
                title: parentTitle,
              })}
            </p>
          )}
          {(item.started_at || item.due_date) && (
            <div className="mt-1 flex flex-wrap gap-x-3 gap-y-1 text-[11px] leading-4 text-slate-500 dark:text-slate-400">
              {item.started_at && (
                <time dateTime={item.started_at}>
                  {t("tasks.started_at", {
                    date: formatTaskDateTime(item.started_at),
                  })}
                </time>
              )}
              {item.due_date && (
                <time dateTime={item.due_date}>
                  {t("tasks.due_date", {
                    date: formatTaskDateTime(item.due_date),
                  })}
                </time>
              )}
            </div>
          )}
        </div>
        <div className="mt-2 flex items-center justify-between gap-2">
          <div className="flex min-w-0 items-center gap-2">
            {statusMenu}
            {cardAssignee}
          </div>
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
          </div>
        </div>
        {assignError && !isEditing && (
          <p role="alert" className="mt-2 text-xs text-red-600 dark:text-red-400">
            {assignError}
          </p>
        )}
      </article>
      <MarkdownComposerModal
        id={`task-details-${item.id}`}
        open={isEditing}
        title={
          isEditing
            ? titleDraft.trim() || t("tasks.edit_task")
            : t("tasks.edit_task")
        }
        layout={item.parent_task_id ? "default" : "task-main"}
        detailView={{
          viewLabel: t("tasks.details_view_tab"),
          editLabel: t("tasks.details_edit_tab"),
          content: (
            <div className="space-y-3">
              <div>
                {(item.started_at || item.due_date) && (
                  <div className="mt-1 flex flex-wrap gap-x-3 gap-y-1 text-xs text-slate-500 dark:text-slate-400">
                    {item.started_at && (
                      <time dateTime={item.started_at}>
                        {t("tasks.started_at", {
                          date: formatTaskDateTime(item.started_at),
                        })}
                      </time>
                    )}
                    {item.due_date && (
                      <time dateTime={item.due_date}>
                        {t("tasks.due_date", {
                          date: formatTaskDateTime(item.due_date),
                        })}
                      </time>
                    )}
                  </div>
                )}
              </div>
              {(item.details.trim() !== "" || item.title.trim() !== "") && (
                <section aria-labelledby={`task-details-view-${item.id}`}>
                  <h3
                    id={`task-details-view-${item.id}`}
                    className="mb-1 text-xs font-semibold text-slate-700 dark:text-slate-200"
                  >
                    {t("tasks.details_label")}
                  </h3>
                  <div className="border border-slate-200 p-2.5 dark:border-slate-800">
                    <MarkdownPreview
                      content={item.details.trim() ? item.details : item.title}
                      emptyLabel={t("tasks.preview_empty")}
                      attachmentViewer={{
                        openLabel: t("tasks.attachments.viewer_open"),
                        title: t("tasks.attachments.viewer_title"),
                        closeLabel: t("tasks.attachments.viewer_close"),
                        errorLabel: t("tasks.attachments.viewer_error"),
                      }}
                    />
                  </div>
                </section>
              )}
              {(loadingSubtasks || subtasks.length > 0) && taskSubtasks(true)}
            </div>
          ),
        }}
        initialPreview
        description={
          <div className="space-y-1">
            <div className="flex items-center gap-x-1.5 gap-y-1 text-[11px] whitespace-nowrap">
              <TaskStatusMenu
                taskID={item.id}
                idSuffix="details"
                taskTitle={item.title}
                status={item.status}
                groups={groups}
                disabled={busy || !item.sprint_id}
                triggerClassName="!h-7 !gap-1 !px-1.5 !py-1 !text-[11px]"
                onChange={(status) => onStatusChange(item, status)}
              />
              {onAssign && members.length > 0 && (
                <>
                  <div className="inline-flex min-w-0 items-center gap-1.5">
                    {renderAssigneeDropdown(
                      `task-assignee-${item.id}`,
                      "left",
                      "!h-7 !gap-1 !p-1 !text-[11px]",
                    )}
                  </div>
                  <span aria-hidden="true" className="shrink-0">·</span>
                </>
              )}
              <time
                dateTime={item.created_at}
                className="text-slate-500 dark:text-slate-400 md:whitespace-nowrap"
              >
                {t("tasks.created_at", {
                  date: formatRelativeTime(item.created_at, now),
                })}
              </time>
              {(!onAssign || members.length === 0) && (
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
        fields={
          <>
            <div className="mb-3 grid gap-3 sm:grid-cols-2">
              <TextField
                id={`task-started-at-${item.id}`}
                type="datetime-local"
                step="1"
                label={t("tasks.started_at_label")}
                value={startedAtDraft}
                onChange={(event) => setStartedAtDraft(event.target.value)}
                controlClassName="h-9 text-sm shadow-none"
              />
              <TextField
                id={`task-due-date-${item.id}`}
                type="datetime-local"
                step="1"
                label={t("tasks.due_date_label")}
                value={dueDateDraft}
                onChange={(event) => setDueDateDraft(event.target.value)}
                controlClassName="h-9 text-sm shadow-none"
              />
            </div>
          </>
        }
        afterForm={
          taskSubtasks(false)
        }
        persistentContent={
          <TaskComments
            taskID={item.id}
            taskTitle={item.title}
            username={username}
            workspaceID={workspaceID || item.workspace_id || ""}
            currentUserID={currentUserID}
            isWorkspaceOwner={isWorkspaceOwner}
            open={isEditing}
          />
        }
        value={detailsDraft}
        onChange={setDetailsDraft}
        saveDisabled={
          titleDraft.trim() === "" || detailsUnchanged
        }
        saveDisabledMessage={
          titleDraft.trim() !== "" && detailsUnchanged
            ? t("tasks.details_no_changes")
            : undefined
        }
        labels={taskComposerLabels(
          t("tasks.details_save"),
          t("tasks.details_saving"),
          t("tasks.error_update"),
        )}
        attachment={
          (workspaceID || item.workspace_id) && ownerNamespace
            ? {
                workspaceID: workspaceID || item.workspace_id || "",
                ownerNamespace,
              }
            : undefined
        }
        uploadAttachment={
          (workspaceID || item.workspace_id) && ownerNamespace
            ? (pending) =>
                uploadTaskAttachment(
                  ownerNamespace,
                  workspaceID || item.workspace_id || "",
                  pending.id,
                  pending.file,
                ).then(() => undefined)
            : undefined
        }
        onSave={saveTask}
        onClose={() => setIsEditing(false)}
      />
    </>
  );
}
