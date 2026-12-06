import { useState, type DragEvent } from "react";
import { t } from "../../../../modules/index/view/i18n";
import { Button } from "../../../../components/button";
import { TaskCard } from "./TaskCard";
import { TaskCreateModal } from "./TaskCreateModal";
import { useTaskReorderAnimation } from "../useTaskReorderAnimation";
import {
  TASK_STATUSES,
  TASK_STATUS_ACCENT,
  TASK_STATUS_DOT,
  type TaskItem,
  type TaskStatus,
} from "../types";

type Props = {
  items: TaskItem[];
  busy: boolean;
  onAddTask: (title: string, status: TaskStatus, details: string) => Promise<boolean>;
  onStatusChange: (item: TaskItem, status: TaskStatus) => void;
  onMove: (item: TaskItem, position: number) => void;
  onArchive: (id: string) => void;
  onDropTask: (sourceID: string, status: TaskStatus, position: number) => void;
  onRemove: (id: string) => void;
  onUpdateTask: (
    item: TaskItem,
    updates: { title: string; details: string },
  ) => Promise<void>;
};

export function TaskBoard({
  items,
  busy,
  onAddTask,
  onStatusChange,
  onMove,
  onArchive,
  onDropTask,
  onRemove,
  onUpdateTask,
}: Props) {
  const [creatingStatus, setCreatingStatus] = useState<TaskStatus | null>(null);
  const containerRef = useTaskReorderAnimation(items);

  const dropToEnd = (event: DragEvent<HTMLElement>, status: TaskStatus) => {
    event.preventDefault();
    const sourceID = event.dataTransfer.getData("text/plain");
    if (!sourceID) return;
    const position = items.filter((item) => item.status === status).length;
    onDropTask(sourceID, status, position);
  };

  return (
    <div
      role="region"
      aria-label={t("tasks.board")}
      tabIndex={0}
      ref={containerRef}
      className="flex snap-x snap-mandatory gap-3 overflow-x-auto overscroll-x-contain pb-2 xl:grid xl:grid-cols-3 xl:overflow-visible"
    >
      {TASK_STATUSES.map((status) => {
        const columnItems = items
          .filter((item) => item.status === status)
          .sort((a, b) => a.position - b.position);
        return (
          <section
            key={status}
            aria-label={t(`tasks.status.${status}`)}
            onDragOver={(event) => {
              event.preventDefault();
              event.dataTransfer.dropEffect = "move";
            }}
            onDrop={(event) => dropToEnd(event, status)}
            className={`w-[calc(100%-2rem)] max-w-[22rem] shrink-0 snap-start border border-t border-slate-200 p-2.5 dark:border-slate-800 xl:w-auto xl:max-w-none ${TASK_STATUS_ACCENT[status]}`}
          >
            <header className="mb-2 flex items-center justify-between gap-2">
              <div className="flex min-w-0 items-center gap-2">
                <span
                  aria-hidden="true"
                  className={`h-2 w-2 shrink-0 rounded-full ${TASK_STATUS_DOT[status]}`}
                />
                <h3 className="truncate text-sm font-semibold text-slate-800 dark:text-slate-100">
                  {t(`tasks.status.${status}`)}
                </h3>
              </div>
              <span className="text-xs text-slate-500 dark:text-slate-400">
                {columnItems.length}
              </span>
            </header>
            <div className="space-y-1.5">
              {columnItems.map((item, index) => (
                <TaskCard
                  key={item.id}
                  item={item}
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
                  onDropTask={onDropTask}
                  onRemove={onRemove}
                  onUpdateTask={onUpdateTask}
                />
              ))}
            </div>
            {creatingStatus === status && (
              <TaskCreateModal
                status={status}
                loading={busy}
                onAdd={onAddTask}
                onCancel={() => setCreatingStatus(null)}
              />
            )}
            <Button
              variant="bare"
              disabled={busy}
              onClick={() => setCreatingStatus(status)}
              aria-label={t("tasks.add_to_status", {
                status: t(`tasks.status.${status}`),
              })}
              className="mt-2 w-full border border-dashed border-slate-300 px-2.5 py-1.5 text-left text-sm text-slate-500 hover:bg-white dark:border-slate-700 dark:text-slate-400 dark:hover:bg-slate-900"
            >
              + {t("tasks.add")}
            </Button>
          </section>
        );
      })}
    </div>
  );
}
