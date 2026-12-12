import { useState, type FormEvent } from "react";
import { Button } from "../../../../components/button";
import { CloseButton } from "../../../../components/close-button";
import { Dropdown } from "../../../../components/dropdown";
import {
  MarkdownComposerModal,
  type MarkdownComposerValue,
} from "../../../../components/markdown-composer";
import { TextField } from "../../../../components/text-field";
import { t } from "../../../../modules/index/view/i18n";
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

export function TaskSubtasks({
  parent,
  subtasks,
  groups = DEFAULT_GROUPS,
  members = [],
  busy = false,
  loading = false,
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
  const editUnchanged =
    editing !== null &&
    editTitle === editing.title &&
    editDetails === editing.details &&
    editStartedAt === toDateTimeLocalValue(editing.started_at ?? "") &&
    editDueDate === toDateTimeLocalValue(editing.due_date ?? "");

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

  const openEdit = (item: TaskItem) => {
    setLocalError("");
    setEditing(item);
    setEditTitle(item.title);
    setEditDetails(item.details);
    setEditStartedAt(toDateTimeLocalValue(item.started_at ?? ""));
    setEditDueDate(toDateTimeLocalValue(item.due_date ?? ""));
  };

  const saveEdit = async ({ title, content }: MarkdownComposerValue) => {
    if (!editing) return;
    const trimmedTitle = title?.trim();
    if (!trimmedTitle) throw new Error(t("err.empty_title"));
    try {
      await onUpdate(editing, {
        title: trimmedTitle,
        details: content,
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

  return (
    <section
      aria-labelledby={headingID}
      className="mt-4 border-t border-slate-200 pt-3 dark:border-slate-800"
    >
      <div className="mb-2 flex items-center gap-1.5 whitespace-nowrap">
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
          <ul aria-label={t("tasks.subtasks.title")} className="space-y-2">
            {subtasks.map((item) => (
              <li
                key={item.id}
                data-subtask-id={item.id}
                className="flex flex-wrap items-center gap-2 border border-slate-200 p-2 dark:border-slate-800"
              >
                <span className="min-w-0 flex-1 break-words text-sm text-slate-800 dark:text-slate-100">
                  {item.title}
                </span>
                <TaskStatusMenu
                  taskID={item.id}
                  taskTitle={item.title}
                  status={item.status}
                  groups={groups}
                  disabled={isBusy || removingID === item.id}
                  onChange={(status) => changeStatus(item, status)}
                />
                {onAssign && (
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
                )}
                <Button
                  variant="bare"
                  disabled={isBusy}
                  aria-label={t("tasks.subtasks.edit", { title: item.title })}
                  title={t("tasks.subtasks.edit", { title: item.title })}
                  onClick={() => openEdit(item)}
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
              </li>
            ))}
          </ul>
        </>
      )}

      {!loading && (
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

      <MarkdownComposerModal
        id={`subtask-edit-${parent.id}`}
        open={editing !== null}
        title={t("tasks.subtasks.edit", { title: editing?.title ?? "" })}
        initialPreview
        closeLabel={t("tasks.details_close", { title: editing?.title ?? "" })}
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
        onSave={saveEdit}
        onClose={() => setEditing(null)}
      />
    </section>
  );
}
