import { useState } from "react";
import { t, getLang } from "../../../../modules/app/view/i18n";
import { Button } from "../../../../components/button";
import { CloseButton } from "../../../../components/close-button";
import { Modal } from "../../../../components/modal";
import type { TaskItem } from "../types";
import { TaskLoadingSkeleton } from "./TaskLoadingSkeleton";
import { TaskComments } from "./TaskComments";

type Props = {
  items: TaskItem[];
  loading: boolean;
  busy: boolean;
  username?: string;
  workspaceID?: string;
  currentUserID?: string;
  isWorkspaceOwner?: boolean;
  searchEmpty?: boolean;
  onRestore: (item: TaskItem) => void;
  onDelete: (id: string) => void;
};

function formatTaskDateTime(value: string) {
  return new Intl.DateTimeFormat(getLang(), {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(new Date(value));
}

export function TaskArchive({
  items,
  loading,
  busy,
  username = "",
  workspaceID = "",
  currentUserID,
  isWorkspaceOwner = false,
  searchEmpty = false,
  onRestore,
  onDelete,
}: Props) {
  const [selectedTask, setSelectedTask] = useState<TaskItem | null>(null);

  if (loading) {
    return <TaskLoadingSkeleton view="archive" />;
  }

  return items.length === 0 ? (
    <p
      role={searchEmpty ? "status" : undefined}
      className="border border-slate-200 bg-white px-3 py-2.5 text-sm text-slate-500 dark:border-slate-800 dark:bg-slate-950 dark:text-slate-400"
    >
      {searchEmpty ? t("tasks.search.no_results") : t("tasks.archive.empty")}
    </p>
  ) : (
    <div className="overflow-hidden border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-950">
      {items.map((item, index) => (
        <article
          key={item.id}
          className={`grid min-h-20 gap-3 px-3 py-3 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-center sm:px-4 sm:py-4 ${
            index < items.length - 1
              ? "border-b border-slate-100 dark:border-slate-800/70"
              : ""
          }`}
        >
          <div className="min-w-0 flex-1">
            <div className="flex min-w-0 flex-wrap items-baseline gap-x-2">
              <h3 className="break-words text-sm font-semibold leading-5 text-slate-800 sm:text-base dark:text-slate-100">
                {item.title}
              </h3>
              {item.archived_at && (
                <time
                  dateTime={item.archived_at}
                  className="shrink-0 text-[11px] leading-4 text-slate-400 dark:text-slate-500"
                >
                  {t("tasks.archive.archived_at", {
                    date: formatTaskDateTime(item.archived_at),
                  })}
                </time>
              )}
            </div>
            {item.details && (
              <p className="mt-1 line-clamp-2 whitespace-pre-wrap text-xs leading-5 text-slate-500 sm:text-sm dark:text-slate-400">
                {item.details}
              </p>
            )}
            {(item.started_at || item.due_date) && (
              <div className="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-[11px] leading-4 text-slate-500 dark:text-slate-400">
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
          <div className="flex flex-wrap items-center gap-1.5 sm:justify-end">
            <Button
              variant="bare"
              onClick={() => setSelectedTask(item)}
              aria-label={t("tasks.archive.view_task", { title: item.title })}
              className="h-8 px-2.5 text-xs font-medium text-slate-600 hover:bg-slate-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:text-slate-300 dark:hover:bg-slate-900"
            >
              {t("tasks.archive.details")}
            </Button>
            <Button
              variant="bare"
              disabled={busy}
              onClick={() => {
                if (selectedTask?.id === item.id) setSelectedTask(null);
                onRestore(item);
              }}
              aria-label={t("tasks.archive.restore_task", {
                title: item.title,
              })}
              className="h-8 px-2.5 text-xs font-medium text-slate-600 hover:bg-slate-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 disabled:cursor-not-allowed disabled:opacity-50 dark:text-slate-300 dark:hover:bg-slate-900"
            >
              {t("tasks.archive.restore")}
            </Button>
            <CloseButton
              disabled={busy}
              onClick={() => {
                if (selectedTask?.id === item.id) setSelectedTask(null);
                onDelete(item.id);
              }}
              aria-label={t("tasks.delete_aria", { title: item.title })}
              className="text-slate-400 hover:text-red-600 dark:hover:text-red-400"
            />
          </div>
        </article>
      ))}
      <Modal
        open={selectedTask !== null}
        title={selectedTask?.title ?? ""}
        description={
          selectedTask?.archived_at
            ? t("tasks.archive.archived_at", {
                date: formatTaskDateTime(selectedTask.archived_at),
              })
            : undefined
        }
        closeLabel={t("tasks.details_close", {
          title: selectedTask?.title ?? "",
        })}
        onClose={() => setSelectedTask(null)}
        size="wide"
      >
        {selectedTask && (
          <div className="px-3 py-3 sm:px-4">
            {selectedTask.details && (
              <section
                aria-labelledby={`archived-task-details-${selectedTask.id}`}
                className="mb-4"
              >
                <h3
                  id={`archived-task-details-${selectedTask.id}`}
                  className="mb-1 text-xs font-semibold text-slate-700 dark:text-slate-200"
                >
                  {t("tasks.details_label")}
                </h3>
                <p className="whitespace-pre-wrap break-words text-sm text-slate-700 dark:text-slate-300">
                  {selectedTask.details}
                </p>
              </section>
            )}
            <TaskComments
              taskID={selectedTask.id}
              taskTitle={selectedTask.title}
              username={username}
              workspaceID={workspaceID || selectedTask.workspace_id || ""}
              currentUserID={currentUserID}
              isWorkspaceOwner={isWorkspaceOwner}
              open={selectedTask !== null}
              readOnly
            />
          </div>
        )}
      </Modal>
    </div>
  );
}
