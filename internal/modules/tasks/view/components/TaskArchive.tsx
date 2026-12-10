import { t, getLang } from "../../../../modules/index/view/i18n";
import { Button } from "../../../../components/button";
import { CloseButton } from "../../../../components/close-button";
import type { TaskItem } from "../types";
import { TaskLoadingSkeleton } from "./TaskLoadingSkeleton";

type Props = {
  items: TaskItem[];
  loading: boolean;
  busy: boolean;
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
  onRestore,
  onDelete,
}: Props) {
  if (loading) {
    return <TaskLoadingSkeleton view="archive" />;
  }

  return items.length === 0 ? (
    <p className="border border-slate-200 bg-white px-3 py-2.5 text-sm text-slate-500 dark:border-slate-800 dark:bg-slate-950 dark:text-slate-400">
      {t("tasks.archive.empty")}
    </p>
  ) : (
    <div className="border border-slate-200 dark:border-slate-800">
      {items.map((item, index) => (
        <article
          key={item.id}
          className={`flex flex-wrap items-center justify-between gap-2 bg-white px-2.5 py-1.5 dark:bg-slate-950 sm:px-3 ${
            index < items.length - 1
              ? "border-b border-slate-100 dark:border-slate-800/70"
              : ""
          }`}
        >
          <div className="min-w-0 flex-1">
            <div className="flex min-w-0 flex-wrap items-baseline gap-x-2">
              <h3 className="break-words text-sm font-medium leading-5 text-slate-800 dark:text-slate-100">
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
              <p className="mt-0.5 line-clamp-1 whitespace-pre-wrap text-xs leading-4 text-slate-500 dark:text-slate-400">
                {item.details}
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
          <div className="flex shrink-0 items-center gap-1">
            <Button
              variant="bare"
              disabled={busy}
              onClick={() => onRestore(item)}
              aria-label={t("tasks.archive.restore_task", {
                title: item.title,
              })}
              className="h-7 px-2 text-xs font-medium text-slate-600 hover:bg-slate-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 disabled:cursor-not-allowed disabled:opacity-50 dark:text-slate-300 dark:hover:bg-slate-900"
            >
              {t("tasks.archive.restore")}
            </Button>
            <CloseButton
              disabled={busy}
              onClick={() => onDelete(item.id)}
              aria-label={t("tasks.delete_aria", { title: item.title })}
              className="text-slate-400 hover:text-red-600 dark:hover:text-red-400"
            />
          </div>
        </article>
      ))}
    </div>
  );
}
