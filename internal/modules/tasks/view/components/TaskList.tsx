import { useEffect, useState, type DragEvent } from "react";
import { IconChevronDown, IconChevronUp } from "@tabler/icons-react";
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
  searching?: boolean;
  searchEmpty?: boolean;
  collapsedState?: Record<string, boolean>;
  onCollapsedChange?: (groupID: string, collapsed: boolean) => void;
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
  searching = false,
  searchEmpty = false,
  collapsedState,
  onCollapsedChange,
  onAddSubtask,
  loadingSubtasks = false,
  username,
  workspaceID,
  currentUserID,
  isWorkspaceOwner,
}: Props) {
  const [internalCollapsed, setInternalCollapsed] = useState<
    Record<string, boolean>
  >(() =>
    Object.fromEntries(
      groups.map((group) => [group.id, group.id !== "todo"]),
    ),
  );
  const [creatingStatus, setCreatingStatus] = useState<TaskStatus | null>(null);
  const [draftTitle, setDraftTitle] = useState("");
  const [draftDetails, setDraftDetails] = useState("");

  useEffect(() => {
    try {
      const raw = sessionStorage.getItem("tasks:draft");
      if (raw) {
        const parsed = JSON.parse(raw) as { title?: string; details?: string };
        setDraftTitle(parsed.title ?? "");
        setDraftDetails(parsed.details ?? "");
        setCreatingStatus("todo");
        sessionStorage.removeItem("tasks:draft");
      }
    } catch {
      // Abaikan jika storage tidak tersedia.
    }
  }, []);
  const [dropTargetGroup, setDropTargetGroup] = useState<string | null>(null);
  const containerRef = useTaskReorderAnimation(items, groups);
  const ownerNamespace =
    members.find((member) => member.role === "owner")?.email ?? "";

  const handleGroupDragOver = (
    event: DragEvent<HTMLElement>,
    groupID: string,
  ) => {
    if (!event.dataTransfer.types.includes(TASK_GROUP_DRAG_TYPE)) return;
    event.preventDefault();
    event.dataTransfer.dropEffect = "move";
    setDropTargetGroup(groupID);
  };

  const handleGroupDrop = (
    event: DragEvent<HTMLElement>,
    groupID: string,
    position: number,
  ) => {
    const draggedGroupID = event.dataTransfer.getData(TASK_GROUP_DRAG_TYPE);
    if (!draggedGroupID) return;
    event.preventDefault();
    event.stopPropagation();
    setDropTargetGroup(null);
    if (draggedGroupID !== groupID) onMoveGroup(draggedGroupID, position);
  };

  return (
    <div ref={containerRef} className="space-y-5">
      {searchEmpty && (
        <p
          role="status"
          className="border border-slate-200 bg-white px-3 py-2.5 text-sm text-slate-500 dark:border-slate-800 dark:bg-slate-950 dark:text-slate-400"
        >
          {t("tasks.search.no_results")}
        </p>
      )}
      {groups.map((group) => {
        const status = group.id;
        const groupItems = items
          .filter((item) => item.status === status)
          .sort((a, b) => a.position - b.position);
        const isCollapsed = (collapsedState ?? internalCollapsed)[status] ?? true;
        const groupID = `task-group-${status}`;
        return (
          <section
            key={status}
            data-task-group-id={group.id}
            aria-labelledby={`${groupID}-heading`}
            onDragOver={(event) => handleGroupDragOver(event, group.id)}
            onDrop={(event) =>
              handleGroupDrop(event, group.id, group.position)
            }
            className={
              dropTargetGroup === group.id
                ? "space-y-2.5 ring-2 ring-indigo-400"
                : "space-y-2.5"
            }
          >
            <header className="flex items-center justify-between gap-1.5 rounded border border-slate-200 bg-slate-100 px-2 py-2 sm:gap-3 sm:px-3 dark:border-slate-800 dark:bg-slate-900">
              <div
                draggable={!busy}
                onDragStart={(event) => {
                  event.dataTransfer.setData(TASK_GROUP_DRAG_TYPE, group.id);
                  event.dataTransfer.effectAllowed = "move";
                }}
                onDragEnd={() => setDropTargetGroup(null)}
                title={t("tasks.groups.drag")}
                className="flex min-w-0 flex-1 cursor-grab items-center gap-1.5 sm:gap-2 active:cursor-grabbing"
              >
                <svg
                  aria-hidden="true"
                  viewBox="0 0 12 12"
                  className="hidden h-3 w-3 shrink-0 fill-slate-400 sm:block"
                >
                  <circle cx="3" cy="2" r="1" />
                  <circle cx="9" cy="2" r="1" />
                  <circle cx="3" cy="6" r="1" />
                  <circle cx="9" cy="6" r="1" />
                  <circle cx="3" cy="10" r="1" />
                  <circle cx="9" cy="10" r="1" />
                </svg>
                <h3
                  id={`${groupID}-heading`}
                  className="min-w-0 truncate text-xs font-semibold leading-5 text-slate-800 sm:text-sm dark:text-slate-100"
                >
                  <span
                    aria-hidden="true"
                    className={`mr-1.5 inline-block h-2 w-2 rounded-full sm:mr-2 ${TASK_STATUS_DOT[status] ?? "bg-slate-400"}`}
                  />
                  {group.is_default
                    ? t(`tasks.status.${status}`)
                    : group.name}
                </h3>
                <span className="shrink-0 text-[11px] text-slate-500 sm:text-xs dark:text-slate-400">
                  {groupItems.length}
                </span>
              </div>
              <div className="flex shrink-0 items-center gap-1.5">
                {status === "todo" && (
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
                    className="inline-flex h-7 items-center justify-center gap-1 px-2 text-xs font-medium text-slate-600 sm:h-8 sm:px-2.5 hover:bg-slate-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:text-slate-300 dark:hover:bg-slate-900"
                  >
                    <span aria-hidden="true">+</span>
                    {" "}
                    <span className="hidden sm:inline">{t("tasks.create_task")}</span>
                  </Button>
                )}
                <Button
                  variant="bare"
                  disabled={busy || group.position === 0}
                  onClick={() => onMoveGroup(group.id, group.position - 1)}
                  className="inline-flex h-7 w-7 shrink-0 items-center justify-center p-0 text-xs sm:h-8 sm:w-8"
                  aria-label={t("tasks.groups.move_up")}
                >
                  ↑
                </Button>
                <Button
                  variant="bare"
                  disabled={busy || group.position === groups.length - 1}
                  onClick={() => onMoveGroup(group.id, group.position + 1)}
                  className="inline-flex h-7 w-7 shrink-0 items-center justify-center p-0 text-xs sm:h-8 sm:w-8"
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
                  onClick={() => {
                    const nextCollapsed = !isCollapsed;
                    if (onCollapsedChange) {
                      onCollapsedChange(status, nextCollapsed);
                    } else {
                      setInternalCollapsed((current) => ({
                        ...current,
                        [status]: nextCollapsed,
                      }));
                    }
                  }}
                  className="inline-flex h-7 w-7 shrink-0 items-center justify-center p-0 text-slate-600 sm:h-8 sm:w-8 hover:bg-slate-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:text-slate-300 dark:hover:bg-slate-900"
                >
                  {isCollapsed ? (
                    <IconChevronDown
                      aria-hidden="true"
                      focusable="false"
                      className="h-4 w-4"
                    />
                  ) : (
                    <IconChevronUp
                      aria-hidden="true"
                      focusable="false"
                      className="h-4 w-4"
                    />
                  )}
                </button>
              </div>
            </header>
            <div
              id={groupID}
              hidden={isCollapsed}
              className="space-y-2.5"
            >
              {groupItems.length === 0 ? (
                searching ? null : (
                  <p className="px-1.5 py-1.5 text-xs text-slate-500 dark:text-slate-400 sm:px-2">
                    {t("tasks.empty_status")}
                  </p>
                )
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
                workspaceID={workspaceID}
                ownerNamespace={ownerNamespace}
                initialTitle={draftTitle}
                initialDetails={draftDetails}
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
