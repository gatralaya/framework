import { useState, type CSSProperties, type DragEvent } from "react";
import { IconChevronLeft, IconChevronRight } from "@tabler/icons-react";
import { t } from "../../../../modules/app/view/i18n";
import { Button } from "../../../../components/button";
import { TaskCard } from "./TaskCard";
import { TaskCreateModal } from "./TaskCreateModal";
import { useTaskReorderAnimation } from "../useTaskReorderAnimation";
import {
  TASK_GROUP_DRAG_TYPE,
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
  onDropTask: (sourceID: string, status: TaskStatus, position: number) => void;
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
  onRenameGroup?: (id: string, name: string) => Promise<boolean>;
  onMoveGroup?: (id: string, position: number) => void;
  onDeleteGroup?: (id: string) => void;
  /** Semua task aktif di workspace untuk turunan subtask pada kartu. */
  allTasks?: TaskItem[];
  searchEmpty?: boolean;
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

export function TaskBoard({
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
  onDropTask,
  onRemove,
  onUpdateTask,
  members = [],
  onAssign,
  onRenameGroup = async () => false,
  onMoveGroup = () => {},
  onDeleteGroup = () => {},
  allTasks = [],
  searchEmpty = false,
  onAddSubtask,
  loadingSubtasks = false,
  username,
  workspaceID,
  currentUserID,
  isWorkspaceOwner,
}: Props) {
  const [creatingStatus, setCreatingStatus] = useState<TaskStatus | null>(null);
  const [editingGroup, setEditingGroup] = useState<string | null>(null);
  const [editingName, setEditingName] = useState("");
  const [dropTargetGroup, setDropTargetGroup] = useState<string | null>(null);
  const containerRef = useTaskReorderAnimation(items, groups);
  const ownerNamespace =
    members.find((member) => member.role === "owner")?.email ?? "";

  const handleTaskDrop = (
    sourceID: string,
    status: TaskStatus,
    position: number,
  ) => {
    const source = items.find((item) => item.id === sourceID);
    if (!source || (!source.sprint_id && source.status !== status)) return;
    onDropTask(sourceID, status, position);
  };

  const dropToEnd = (event: DragEvent<HTMLElement>, status: TaskStatus) => {
    event.preventDefault();
    const sourceID = event.dataTransfer.getData("text/plain");
    if (!sourceID) return;
    const position = items.filter((item) => item.status === status).length;
    handleTaskDrop(sourceID, status, position);
  };

  return (
    <div>
      {searchEmpty && (
        <p
          role="status"
          className="mb-3 border border-slate-200 bg-white px-3 py-2.5 text-sm text-slate-500 dark:border-slate-800 dark:bg-slate-950 dark:text-slate-400"
        >
          {t("tasks.search.no_results")}
        </p>
      )}
      <div className="w-full max-w-full overflow-x-auto overscroll-x-contain pb-1">
        <div
          role="region"
          aria-label={t("tasks.board")}
          tabIndex={0}
          ref={containerRef}
          className="task-board-grid grid w-max grid-flow-col grid-cols-[repeat(var(--group-count),minmax(18rem,20rem))] gap-3 pb-2"
          style={{ "--group-count": groups.length } as CSSProperties}
        >
      {groups.map((group) => {
        const status = group.id;
        const columnItems = items
          .filter((item) => item.status === status)
          .sort((a, b) => a.position - b.position);
        return (
          <section
            key={status}
            data-task-group-id={group.id}
            aria-label={
              group.is_default
                ? t(`tasks.status.${status}`)
                : group.name
            }
            onDragOver={(event) => {
              event.preventDefault();
              event.dataTransfer.dropEffect = "move";
              if (event.dataTransfer.types.includes(TASK_GROUP_DRAG_TYPE)) {
                setDropTargetGroup(group.id);
              }
            }}
            onDrop={(event) => {
              const draggedGroupID =
                event.dataTransfer.getData(TASK_GROUP_DRAG_TYPE);
              if (draggedGroupID) {
                event.preventDefault();
                event.stopPropagation();
                setDropTargetGroup(null);
                if (draggedGroupID !== group.id) {
                  onMoveGroup(draggedGroupID, group.position);
                }
                return;
              }
              dropToEnd(event, status);
            }}
            className={`min-w-0 max-w-xs pb-2 ${dropTargetGroup === group.id ? "ring-2 ring-indigo-400" : ""}`}
          >
            <header className="mb-3 flex items-center justify-between gap-2 rounded border border-slate-200 bg-slate-100 px-3 py-2 dark:border-slate-800 dark:bg-slate-900">
              <div
                draggable={!busy}
                onDragStart={(event) => {
                  event.dataTransfer.setData(TASK_GROUP_DRAG_TYPE, group.id);
                  event.dataTransfer.effectAllowed = "move";
                }}
                onDragEnd={() => setDropTargetGroup(null)}
                title={t("tasks.groups.drag")}
                className="flex min-w-0 cursor-grab items-center gap-2 active:cursor-grabbing"
              >
                <svg
                  aria-hidden="true"
                  viewBox="0 0 12 12"
                  className="h-3 w-3 shrink-0 fill-slate-400"
                >
                  <circle cx="3" cy="2" r="1" />
                  <circle cx="9" cy="2" r="1" />
                  <circle cx="3" cy="6" r="1" />
                  <circle cx="9" cy="6" r="1" />
                  <circle cx="3" cy="10" r="1" />
                  <circle cx="9" cy="10" r="1" />
                </svg>
                <span
                  aria-hidden="true"
                  className={`h-2 w-2 shrink-0 rounded-full ${TASK_STATUS_DOT[status] ?? "bg-slate-400"}`}
                />
                <h3 className="truncate text-sm font-semibold text-slate-800 dark:text-slate-100">
                  {group.is_default
                    ? t(`tasks.status.${status}`)
                    : group.name}
                </h3>
                <span className="shrink-0 text-xs text-slate-500 dark:text-slate-400">
                  {columnItems.length}
                </span>
              </div>
              <div className="flex shrink-0 items-center gap-1">
                <Button
                  variant="bare"
                  disabled={busy || group.position === 0}
                  onClick={() => onMoveGroup(group.id, group.position - 1)}
                  className="inline-flex h-8 w-8 shrink-0 items-center justify-center p-0"
                  aria-label={t("tasks.groups.move_left")}
                >
                  <IconChevronLeft
                    aria-hidden="true"
                    focusable="false"
                    className="h-4 w-4"
                  />
                </Button>
                <Button
                  variant="bare"
                  disabled={busy || group.position === groups.length - 1}
                  onClick={() => onMoveGroup(group.id, group.position + 1)}
                  className="inline-flex h-8 w-8 shrink-0 items-center justify-center p-0"
                  aria-label={t("tasks.groups.move_right")}
                >
                  <IconChevronRight
                    aria-hidden="true"
                    focusable="false"
                    className="h-4 w-4"
                  />
                </Button>
                {!group.is_default && editingGroup !== group.id && (
                  <>
                    <Button
                      variant="bare"
                      disabled={busy}
                      onClick={() => {
                        setEditingGroup(group.id);
                        setEditingName(group.name);
                      }}
                      className="px-1.5 py-1 text-xs"
                      aria-label={t("tasks.groups.rename")}
                    >
                      ✎
                    </Button>
                    <Button
                      variant="bare"
                      disabled={busy}
                      onClick={() => {
                        if (window.confirm(t("tasks.groups.delete_confirm"))) {
                          onDeleteGroup(group.id);
                        }
                      }}
                      className="px-1.5 py-1 text-xs text-red-600"
                      aria-label={t("tasks.groups.delete")}
                    >
                      ×
                    </Button>
                  </>
                )}
              </div>
            </header>
            {editingGroup === group.id && (
              <form
                className="mb-2 flex gap-1"
                onSubmit={(event) => {
                  event.preventDefault();
                  void onRenameGroup(group.id, editingName).then((ok) => {
                    if (ok) setEditingGroup(null);
                  });
                }}
              >
                <input
                  autoFocus
                  value={editingName}
                  onChange={(event) => setEditingName(event.target.value)}
                  maxLength={40}
                  aria-label={t("tasks.groups.name")}
                  className="min-w-0 flex-1 border border-slate-300 px-2 py-1 text-sm dark:border-slate-700 dark:bg-slate-950"
                />
                <Button type="submit" variant="bare" disabled={busy || !editingName.trim()}>
                  ✓
                </Button>
              </form>
            )}
            <div className="space-y-2.5">
              {columnItems.map((item, index) => (
                <TaskCard
                  key={item.id}
                  item={item}
                  groups={groups}
                  members={members}
                  busy={busy}
                  canMoveUp={index > 0}
                  canMoveDown={index < columnItems.length - 1}
                  moveUpPosition={index - 1}
                  moveDownPosition={index + 1}
                  dropPosition={index}
                  draggable
                  onStatusChange={onStatusChange}
                  onMove={onMove}
                  onArchive={onArchive}
                  onDropTask={handleTaskDrop}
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
              ))}
              {status === "todo" && (
                <Button
                  variant="bare"
                  disabled={busy}
                  onClick={() => setCreatingStatus(status)}
                  aria-label={t("tasks.add_to_status", {
                    status: t(`tasks.status.${status}`),
                  })}
                  className="w-full border border-dashed border-slate-300 px-2.5 py-1.5 text-left text-sm text-slate-500 hover:bg-white focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:border-slate-700 dark:text-slate-400 dark:hover:bg-slate-900"
                >
                  + {t("tasks.create_task")}
                </Button>
              )}
            </div>
            {creatingStatus === status && (
              <TaskCreateModal
                status={status}
                loading={busy}
                workspaceID={workspaceID}
                ownerNamespace={ownerNamespace}
                onAdd={onAddTask}
                onCancel={() => setCreatingStatus(null)}
              />
            )}
          </section>
        );
        })}
        </div>
      </div>
    </div>
  );
}
