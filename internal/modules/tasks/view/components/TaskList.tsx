import { useState } from "react";
import { t } from "../../../../modules/index/view/i18n";
import { Button } from "../../../../components/button";
import { TaskCard } from "./TaskCard";
import { TaskCreateModal } from "./TaskCreateModal";
import { useTaskReorderAnimation } from "../useTaskReorderAnimation";
import {
  TASK_STATUSES,
  TASK_STATUS_DOT,
  type TaskGroup,
  type TaskItem,
  type TaskStatus,
  type WorkspaceMember,
} from "../types";

type Props = {
  items: TaskItem[];
  groups?: TaskGroup[];
  members?: WorkspaceMember[];
  busy: boolean;
  onAddTask: (
    title: string,
    status: TaskStatus,
    details: string,
    startedAt: string | null,
    dueDate: string | null,
  ) => Promise<boolean>;
  onStatusChange: (item: TaskItem, status: TaskStatus) => void;
  onMove: (item: TaskItem, position: number) => void;
  onArchive: (id: string) => void;
  onMoveGroup?: (id: string, position: number) => void;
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
  /** Semua task aktif di workspace untuk turunan subtask pada baris. */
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

export function TaskList({
  items,
  groups = TASK_STATUSES.map((id, position) => ({
    id,
    name: id,
    position,
    is_done: id === "done",
    is_default: true,
    created_at: "",
    updated_at: "",
  })),
  busy,
  onAddTask,
  onStatusChange,
  onMove,
  onArchive,
  onMoveGroup = () => {},
  onRemove,
  onUpdateTask,
  members = [],
  onAssign,
  allTasks = [],
  onAddSubtask,
  loadingSubtasks = false,
  username,
  workspaceID,
  currentUserID,
  isWorkspaceOwner,
}: Props) {
  const [collapsed, setCollapsed] = useState<Record<string, boolean>>({});
  const [creatingStatus, setCreatingStatus] = useState<TaskStatus | null>(null);
  const containerRef = useTaskReorderAnimation(items, groups);

  return (
    <div ref={containerRef} className="space-y-2.5">
      {groups.map((group) => {
        const status = group.id;
        const groupItems = items
          .filter((item) => item.status === status)
          .sort((a, b) => a.position - b.position);
        const isCollapsed = collapsed[status];
        const groupID = `task-group-${status}`;
        return (
          <section
            key={status}
            data-task-group-id={group.id}
            aria-labelledby={`${groupID}-heading`}
            className="border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-950"
          >
            <header className="flex items-center justify-between gap-3 border-b border-slate-100 px-2.5 py-1.5 dark:border-slate-800/70 sm:px-3">
              <div className="flex min-w-0 items-center gap-2">
                <h3
                  id={`${groupID}-heading`}
                  className="truncate text-sm font-semibold text-slate-800 dark:text-slate-100"
                >
                  <span
                    aria-hidden="true"
                    className={`mr-2 inline-block h-2 w-2 rounded-full ${TASK_STATUS_DOT[status] ?? "bg-slate-400"}`}
                  />
                  {group.is_default
                    ? t(`tasks.status.${status}`)
                    : group.name}
                </h3>
                <span className="text-xs text-slate-500 dark:text-slate-400">
                  {groupItems.length}
                </span>
              </div>
              <div className="flex shrink-0 items-center gap-1">
                <Button
                  variant="bare"
                  disabled={busy}
                  onClick={() =>
                    setCreatingStatus((current) =>
                      current === status ? null : status,
                    )
                  }
                  aria-label={t("tasks.add_to_status", {
                    status: t(`tasks.status.${status}`),
                  })}
                  className="border border-slate-200 px-2.5 py-1.5 text-xs font-medium text-slate-600 hover:bg-slate-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-900"
                >
                  + {t("tasks.add")}
                </Button>
                <Button
                  variant="bare"
                  disabled={busy || group.position === 0}
                  onClick={() => onMoveGroup(group.id, group.position - 1)}
                  className="px-1.5 py-1 text-xs"
                  aria-label={t("tasks.groups.move_up")}
                >
                  ↑
                </Button>
                <Button
                  variant="bare"
                  disabled={busy || group.position === groups.length - 1}
                  onClick={() => onMoveGroup(group.id, group.position + 1)}
                  className="px-1.5 py-1 text-xs"
                  aria-label={t("tasks.groups.move_down")}
                >
                  ↓
                </Button>
                <button
                  type="button"
                  aria-expanded={!isCollapsed}
                  aria-controls={groupID}
                  aria-label={t(
                    isCollapsed
                      ? "tasks.expand_status"
                      : "tasks.collapse_status",
                    { status: t(`tasks.status.${status}`) },
                  )}
                  onClick={() =>
                    setCollapsed((current) => ({
                      ...current,
                      [status]: !current[status],
                    }))
                  }
                  className="inline-flex items-center justify-center border border-slate-200 px-2.5 py-1.5 text-xs text-slate-600 hover:bg-slate-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-900"
                >
                  <span aria-hidden="true">{isCollapsed ? "+" : "−"}</span>
                </button>
              </div>
            </header>
            <div
              id={groupID}
              hidden={isCollapsed}
              className={groupItems.length > 0 ? "space-y-2 p-2.5" : "py-0.5"}
            >
              {groupItems.length === 0 ? (
                <p className="px-2.5 py-1.5 text-xs text-slate-500 dark:text-slate-400 sm:px-3">
                  {t("tasks.empty_status")}
                </p>
              ) : (
                groupItems.map((item, index) => (
                  <TaskCard
                    key={item.id}
                    item={item}
                    groups={groups}
                    members={members}
                    busy={busy}
                    canMoveUp={index > 0}
                    canMoveDown={index < groupItems.length - 1}
                    moveUpPosition={index - 1}
                    moveDownPosition={index + 1}
                    dropPosition={index}
                    onStatusChange={onStatusChange}
                    onMove={onMove}
                    onArchive={onArchive}
                    onRemove={onRemove}
                    onUpdateTask={onUpdateTask}
                    onAssign={onAssign}
                    allTasks={allTasks}
                    onAddSubtask={onAddSubtask}
                    loadingSubtasks={loadingSubtasks}
                    username={username}
                    workspaceID={workspaceID}
                    currentUserID={currentUserID}
                    isWorkspaceOwner={isWorkspaceOwner}
                  />
                ))
              )}
            </div>
            {creatingStatus === status && (
              <TaskCreateModal
                status={status}
                loading={busy}
                onAdd={onAddTask}
                onCancel={() => setCreatingStatus(null)}
              />
            )}
          </section>
        );
      })}
    </div>
  );
}
