import { useState, type FormEvent } from "react";
import { Button } from "../../../../components/button";
import { CloseButton } from "../../../../components/close-button";
import { Dropdown } from "../../../../components/dropdown";
import {
  MarkdownComposerModal,
  type MarkdownComposerValue,
} from "../../../../components/markdown-composer";
import { MarkdownPreview } from "../../../../components/markdown-composer/MarkdownPreview";
import { TextField } from "../../../../components/text-field";
import { getLang, t } from "../../../../modules/app/view/i18n";
import { TaskComments } from "./TaskComments";
import { formatRelativeTime } from "../taskDate";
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
import { AssigneeAvatar } from "./AssigneeAvatar";
import { uploadTaskAttachment } from "../api";

export type TaskSubtaskUpdates = {
  title: string;
  details: string;
  started_at: string | null;
  due_date: string | null;
};

type Props = {
  parent: TaskItem;
  subtasks: TaskItem[];
  groups?: TaskGroup[];
  members?: WorkspaceMember[];
  busy?: boolean;
  loading?: boolean;
  readOnly?: boolean;
  username?: string;
  workspaceID?: string;
  currentUserID?: string;
  isWorkspaceOwner?: boolean;
  error?: string;
  /** Status awal dan relasi ditentukan server; klien hanya mengirim judul + assignee. */
  onAdd: (
    parent: TaskItem,
    title: string,
    assigneeID: string | null,
  ) => boolean | void | Promise<boolean | void>;
  onUpdate: (item: TaskItem, updates: TaskSubtaskUpdates) => Promise<void>;
  onStatusChange: (item: TaskItem, status: TaskStatus) => void;
  onAssign?: (item: TaskItem, assigneeID: string | null) => Promise<void>;
  onRemove: (id: string) => void | Promise<void>;
};

const DEFAULT_GROUPS: TaskGroup[] = TASK_STATUSES.map((id, position) => ({
  id,
  name: id,
  position,
  is_done: id === "done",
  is_default: true,
  created_at: "",
  updated_at: "",
}));

function actionError(error: unknown, fallback: string) {
  return error instanceof Error ? error.message : fallback;
}

function formatTaskDateTime(value: string) {
  return new Intl.DateTimeFormat(getLang(), {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(new Date(value));
}

export function TaskSubtasks({
  parent,
  subtasks,
  groups = DEFAULT_GROUPS,
  members = [],
  busy = false,
  loading = false,
  readOnly = false,
  username = "",
  workspaceID = "",
  currentUserID,
  isWorkspaceOwner = false,
  error = "",
  onAdd,
  onUpdate,
  onStatusChange,
  onAssign,
  onRemove,
}: Props) {
  const [newTitle, setNewTitle] = useState("");
  const [newAssignee, setNewAssignee] = useState("");
  const [adding, setAdding] = useState(false);
  const [editing, setEditing] = useState<TaskItem | null>(null);
  const [initialTab, setInitialTab] = useState<"view" | "edit">("view");
  const [editTitle, setEditTitle] = useState("");
  const [editDetails, setEditDetails] = useState("");
  const [editStartedAt, setEditStartedAt] = useState("");
  const [editDueDate, setEditDueDate] = useState("");
  const [assigningID, setAssigningID] = useState<string | null>(null);
  const [removingID, setRemovingID] = useState<string | null>(null);
  const [localError, setLocalError] = useState("");

  const doneStatuses = new Set(
    groups.filter((group) => group.is_done).map((group) => group.id),
  );
  const doneCount = subtasks.filter((item) => doneStatuses.has(item.status)).length;
  const total = subtasks.length;
  const progressVars = { done: String(doneCount), total: String(total) };
  const isBusy = busy || adding || assigningID !== null || removingID !== null;
  const activeEditing = editing
    ? subtasks.find((item) => item.id === editing.id) ?? editing
    : null;
  const editUnchanged =
    activeEditing !== null &&
    editTitle === activeEditing.title &&
    editDetails ===
      (activeEditing.details.trim()
        ? activeEditing.details
        : activeEditing.title) &&
    editStartedAt === toDateTimeLocalValue(activeEditing.started_at ?? "") &&
    editDueDate === toDateTimeLocalValue(activeEditing.due_date ?? "");

  const memberOptions = [
    { value: "", label: t("tasks.assignment.none") },
    ...members.map((member) => ({ value: member.id, label: member.email })),
  ];

  const submitNew = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const title = newTitle.trim();
    if (!title) return;
    setAdding(true);
    setLocalError("");
    try {
      const ok = await onAdd(parent, title, newAssignee === "" ? null : newAssignee);
      if (ok === false) {
        setLocalError(t("tasks.subtasks.error_add"));
        return;
      }
      setNewTitle("");
      setNewAssignee("");
    } catch (err: unknown) {
      setLocalError(actionError(err, t("tasks.subtasks.error_add")));
    } finally {
      setAdding(false);
    }
  };

  const openDetails = (item: TaskItem, tab: "view" | "edit") => {
    setLocalError("");
    setEditing(item);
    setInitialTab(tab);
    setEditTitle(item.title);
    setEditDetails(item.details.trim() ? item.details : item.title);
    setEditStartedAt(toDateTimeLocalValue(item.started_at ?? ""));
    setEditDueDate(toDateTimeLocalValue(item.due_date ?? ""));
  };

  const saveEdit = async ({ title, content }: MarkdownComposerValue) => {
    if (!activeEditing) return;
    const trimmedTitle = title?.trim();
    if (!trimmedTitle) throw new Error(t("err.empty_title"));
    try {
      await onUpdate(activeEditing, {
        title: trimmedTitle,
        details: content.trim() ? content : trimmedTitle,
        started_at: editStartedAt
          ? fromDateTimeLocalValue(editStartedAt)
          : null,
        due_date: editDueDate ? fromDateTimeLocalValue(editDueDate) : null,
      });
    } catch (err: unknown) {
      setLocalError(actionError(err, t("tasks.subtasks.error_update")));
      throw err;
    }
  };

  const changeStatus = (item: TaskItem, status: TaskStatus) => {
    setLocalError("");
    try {
      onStatusChange(item, status);
    } catch (err: unknown) {
      setLocalError(actionError(err, t("tasks.subtasks.error_status")));
    }
  };

  const changeAssignee = async (item: TaskItem, value: string) => {
    if (!onAssign) return;
    setAssigningID(item.id);
    setLocalError("");
    try {
      await onAssign(item, value === "" ? null : value);
    } catch (err: unknown) {
      setLocalError(actionError(err, t("tasks.subtasks.error_assign")));
    } finally {
      setAssigningID(null);
    }
  };

  const removeSubtask = async (item: TaskItem) => {
    setRemovingID(item.id);
    setLocalError("");
    try {
      await onRemove(item.id);
    } catch (err: unknown) {
      setLocalError(actionError(err, t("tasks.subtasks.error_remove")));
    } finally {
      setRemovingID(null);
    }
  };

  const headingID = `subtasks-${parent.id}-heading`;
  const commentsWorkspaceID =
    workspaceID || activeEditing?.workspace_id || parent.workspace_id || "";
  const ownerNamespace =
    members.find((member) => member.role === "owner")?.email ?? "";
  const detailsDescription = activeEditing ? (
    <div className="space-y-1">
      <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-[11px] md:flex-nowrap">
        <TaskStatusMenu
          taskID={activeEditing.id}
          idSuffix="details"
          taskTitle={activeEditing.title}
          status={activeEditing.status}
          groups={groups}
          disabled={isBusy || !activeEditing.sprint_id}
          triggerClassName="!h-7 !gap-1 !px-1.5 !py-1 !text-[11px]"
          onChange={(status) => changeStatus(activeEditing, status)}
        />
        {onAssign && members.length > 0 ? (
          <>
            <Dropdown
              id={`subtask-detail-assignee-${activeEditing.id}`}
              ariaLabel={t("tasks.assignment.change", {
                assignee: activeEditing.assignee?.email ?? t("tasks.assignment.none"),
              })}
              value={activeEditing.assignee?.id ?? ""}
              options={memberOptions}
              disabled={isBusy}
              onChange={(value) => void changeAssignee(activeEditing, value)}
              align="left"
              triggerClassName="!h-7 !gap-1 !p-1 !text-[11px]"
              renderTrigger={(option) => (
                <AssigneeAvatar email={option?.value ? option.label : undefined} />
              )}
            />
            <span aria-hidden="true" className="shrink-0">
              ·
            </span>
          </>
        ) : (
          <span className="inline-flex items-center gap-1.5 text-slate-500 dark:text-slate-400 md:whitespace-nowrap">
            <span aria-hidden="true" className="shrink-0">
              ·
            </span>
            {activeEditing.assignee
              ? `${t("tasks.assignment.label")}: ${activeEditing.assignee.email}`
              : t("tasks.assignment.unassigned")}
          </span>
        )}
        <time
          dateTime={activeEditing.created_at}
          className="text-slate-500 dark:text-slate-400 md:whitespace-nowrap"
        >
          {t("tasks.created_at", {
            date: formatRelativeTime(activeEditing.created_at),
          })}
        </time>
        {activeEditing.assignee &&
          activeEditing.assigned_by &&
          activeEditing.assigned_at && (
          <span className="inline-flex min-w-0 items-center gap-1.5 text-slate-500 dark:text-slate-400 md:whitespace-nowrap">
            <span aria-hidden="true" className="shrink-0">
              ·
            </span>
            {t("tasks.assignment.assigned_by", {
              email: activeEditing.assigned_by.email,
              date: formatRelativeTime(activeEditing.assigned_at),
            })}
          </span>
          )}
      </div>
    </div>
  ) : undefined;

  return (
    <section
      aria-labelledby={headingID}
      className={`border-t border-slate-200 dark:border-slate-800 ${
        readOnly ? "mt-3 pt-2.5" : "mt-4 pt-3"
      }`}
    >
      <div
        className={`flex items-center gap-1.5 whitespace-nowrap ${
          readOnly ? "mb-1.5" : "mb-2"
        }`}
      >
        <h3
          id={headingID}
          className="text-xs font-semibold text-slate-700 dark:text-slate-200"
        >
          {t("tasks.subtasks.title")}
        </h3>
        {!loading && total > 0 && (
          <>
            <span aria-hidden="true" className="text-xs text-slate-400">
              ·
            </span>
            <p
              aria-label={t("tasks.subtasks.progress_label", progressVars)}
              className="text-xs text-slate-500 dark:text-slate-400"
            >
              {t("tasks.subtasks.progress", progressVars)}
            </p>
          </>
        )}
      </div>

      {(localError || error) && (
        <p role="alert" className="mb-2 text-xs text-red-600 dark:text-red-400">
          {localError || error}
        </p>
      )}

      {loading ? (
        <p
          role="status"
          aria-busy="true"
          className="mb-2 text-xs text-slate-500 dark:text-slate-400"
        >
          {t("tasks.subtasks.loading")}
        </p>
      ) : total === 0 ? (
        <p className="mb-2 text-xs text-slate-500 dark:text-slate-400">
          {t("tasks.subtasks.empty")}
        </p>
      ) : (
        <>
          <ul
            aria-label={t("tasks.subtasks.title")}
            className={readOnly ? "space-y-1.5" : "space-y-2"}
          >
            {subtasks.map((item) => (
              <li
                key={item.id}
                data-subtask-id={item.id}
                className={`flex flex-wrap items-center gap-2 border border-slate-200 dark:border-slate-800 ${
                  readOnly ? "px-2 py-1.5" : "p-2"
                }`}
              >
                <button
                  type="button"
                  aria-label={t("tasks.subtasks.open_details", {
                    title: item.title,
                  })}
                  aria-haspopup="dialog"
                  onClick={() => openDetails(item, "view")}
                  className="min-w-0 flex-1 break-words text-left text-sm text-slate-800 hover:text-sky-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-500 dark:text-slate-100 dark:hover:text-sky-300"
                >
                  {item.title}
                </button>
                <TaskStatusMenu
                  taskID={item.id}
                  taskTitle={item.title}
                  status={item.status}
                  groups={groups}
                  disabled={isBusy || removingID === item.id || !item.sprint_id}
                  onChange={(status) => changeStatus(item, status)}
                />
                {readOnly && onAssign ? (
                  <Dropdown
                    id={`subtask-assignee-${item.id}`}
                    ariaLabel={t("tasks.assignment.change", {
                      assignee: item.assignee?.email ?? t("tasks.assignment.none"),
                    })}
                    value={item.assignee?.id ?? ""}
                    options={memberOptions}
                    disabled={isBusy || assigningID === item.id}
                    onChange={(value) => void changeAssignee(item, value)}
                    align="right"
                    triggerClassName="!gap-1 !border-transparent !px-0 !py-0 !text-slate-500 dark:!text-slate-400"
                    renderTrigger={(option) => (
                      <span className="max-w-40 truncate">
                        {option?.label ?? t("tasks.assignment.none")}
                      </span>
                    )}
                  />
                ) : readOnly ? (
                  <span className="text-xs text-slate-500 dark:text-slate-400">
                    {item.assignee?.email ?? t("tasks.assignment.none")}
                  </span>
                ) : onAssign ? (
                  <Dropdown
                    id={`subtask-assignee-${item.id}`}
                    ariaLabel={t("tasks.assignment.change", {
                      assignee: item.assignee?.email ?? t("tasks.assignment.none"),
                    })}
                    value={item.assignee?.id ?? ""}
                    options={memberOptions}
                    disabled={isBusy || assigningID === item.id}
                    onChange={(value) => void changeAssignee(item, value)}
                    align="right"
                    triggerClassName="w-14 !justify-end !gap-1 !px-1.5"
                    renderTrigger={(option) => (
                      <AssigneeAvatar email={option?.value ? option.label : undefined} />
                    )}
                  />
                ) : null}
                {!readOnly && (
                  <>
                    <Button
                      variant="bare"
                      disabled={isBusy}
                      aria-label={t("tasks.subtasks.edit", { title: item.title })}
                      title={t("tasks.subtasks.edit", { title: item.title })}
                      onClick={() => openDetails(item, "edit")}
                      className="px-1.5 py-1 text-xs text-slate-600 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:text-slate-300"
                    >
                      ✎
                    </Button>
                    <CloseButton
                      disabled={isBusy}
                      onClick={() => void removeSubtask(item)}
                      aria-label={t("tasks.subtasks.remove", { title: item.title })}
                      className="text-slate-400 hover:text-red-600 dark:hover:text-red-400"
                    />
                  </>
                )}
              </li>
            ))}
          </ul>
        </>
      )}

      {!readOnly && !loading && (
        <form
          onSubmit={(event) => void submitNew(event)}
          className="mt-2 flex min-w-0 items-center gap-1.5"
        >
          <TextField
            id={`subtask-new-title-${parent.id}`}
            label={t("tasks.subtasks.new_title")}
            hideLabel
            placeholder={t("tasks.subtasks.new_title_ph")}
            value={newTitle}
            disabled={isBusy}
            maxLength={200}
            onChange={(event) => setNewTitle(event.target.value)}
            className="min-w-0 flex-1"
            controlClassName="h-8 text-xs shadow-none"
          />
          <Dropdown
            id={`subtask-new-assignee-${parent.id}`}
            ariaLabel={t("tasks.subtasks.new_assignee")}
            value={newAssignee}
            options={memberOptions}
            disabled={isBusy}
            onChange={setNewAssignee}
            align="right"
            triggerClassName="h-8 w-14 shrink-0 !justify-end !gap-1 !px-1.5"
            renderTrigger={(option) => (
              <AssigneeAvatar email={option?.value ? option.label : undefined} />
            )}
          />
          <Button
            type="submit"
            variant="secondary"
            disabled={isBusy || !newTitle.trim()}
            aria-label={t("tasks.subtasks.add")}
            title={t("tasks.subtasks.add")}
            className="h-8 w-8 shrink-0 p-0"
          >
            <svg
              aria-hidden="true"
              viewBox="0 0 16 16"
              className="mx-auto h-4 w-4"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.7"
            >
              <path d="M8 3v10M3 8h10" />
            </svg>
          </Button>
        </form>
      )}

      {editing && (
        <MarkdownComposerModal
          id={`subtask-edit-${parent.id}`}
          open
          title={
            editTitle.trim() ||
            t("tasks.subtasks.details_title", { title: editing.title })
          }
          detailView={{
            viewLabel: t("tasks.details_view_tab"),
            editLabel: t("tasks.details_edit_tab"),
            initialTab,
            content: (
              <div className="space-y-4">
                <div>
                  {(editing.started_at || editing.due_date) && (
                    <div className="mt-1 flex flex-wrap gap-x-3 gap-y-1 text-xs text-slate-500 dark:text-slate-400">
                      {editing.started_at && (
                        <time dateTime={editing.started_at}>
                          {t("tasks.started_at", {
                            date: formatTaskDateTime(editing.started_at),
                          })}
                        </time>
                      )}
                      {editing.due_date && (
                        <time dateTime={editing.due_date}>
                          {t("tasks.due_date", {
                            date: formatTaskDateTime(editing.due_date),
                          })}
                        </time>
                      )}
                    </div>
                  )}
                </div>
                {(editing.details.trim() !== "" || editing.title.trim() !== "") && (
                  <section
                    aria-labelledby={`subtask-details-view-${editing.id}`}
                  >
                    <h3
                      id={`subtask-details-view-${editing.id}`}
                      className="mb-1 text-xs font-semibold text-slate-700 dark:text-slate-200"
                    >
                      {t("tasks.details_label")}
                    </h3>
                    <div className="border border-slate-200 p-2 dark:border-slate-800">
                      <MarkdownPreview
                        content={editing.details.trim() ? editing.details : editing.title}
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
              </div>
            ),
          }}
          initialPreview
          description={detailsDescription}
          closeLabel={t("tasks.details_close", { title: editing.title })}
          titleField={{
            id: `subtask-edit-title-${parent.id}`,
            label: t("tasks.title_label"),
            placeholder: t("tasks.title_ph"),
            value: editTitle,
            required: true,
            onChange: setEditTitle,
          }}
          fields={
            <div className="mb-3 grid gap-3 sm:grid-cols-2">
              <TextField
                id={`subtask-edit-started-at-${parent.id}`}
                type="datetime-local"
                step="1"
                label={t("tasks.started_at_label")}
                value={editStartedAt}
                onChange={(event) => setEditStartedAt(event.target.value)}
                controlClassName="h-9 text-sm shadow-none"
              />
              <TextField
                id={`subtask-edit-due-date-${parent.id}`}
                type="datetime-local"
                step="1"
                label={t("tasks.due_date_label")}
                value={editDueDate}
                onChange={(event) => setEditDueDate(event.target.value)}
                controlClassName="h-9 text-sm shadow-none"
              />
            </div>
          }
          value={editDetails}
          onChange={setEditDetails}
          saveDisabled={editing === null || editTitle.trim() === "" || editUnchanged}
          saveDisabledMessage={
            editing !== null && editTitle.trim() !== "" && editUnchanged
              ? t("tasks.details_no_changes")
              : undefined
          }
          labels={taskComposerLabels(
            t("tasks.details_save"),
            t("tasks.details_saving"),
            t("tasks.subtasks.error_update"),
          )}
          attachment={
            commentsWorkspaceID && ownerNamespace
              ? { workspaceID: commentsWorkspaceID, ownerNamespace }
              : undefined
          }
          uploadAttachment={
            commentsWorkspaceID && ownerNamespace
              ? (pending) =>
                  uploadTaskAttachment(
                    ownerNamespace,
                    commentsWorkspaceID,
                    pending.id,
                    pending.file,
                  ).then(() => undefined)
              : undefined
          }
          onSave={saveEdit}
          onClose={() => setEditing(null)}
          persistentContent={
            username && commentsWorkspaceID ? (
              <TaskComments
                key={editing.id}
                taskID={editing.id}
                taskTitle={editTitle.trim() || editing.title}
                username={username}
                workspaceID={commentsWorkspaceID}
                currentUserID={currentUserID}
                isWorkspaceOwner={isWorkspaceOwner}
                open
              />
            ) : undefined
          }
        />
      )}
    </section>
  );
}
