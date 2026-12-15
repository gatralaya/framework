import { t } from "../../../../modules/app/view/i18n";
import { TaskLoadingSkeleton } from "./TaskLoadingSkeleton";

type TaskView = "board" | "list" | "backlog" | "archive";

const TOOLBAR_CLASS =
  "mb-4 flex flex-col items-stretch gap-2.5 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between sm:gap-3";

function LoadingBlock({ className }: { className: string }) {
  return (
    <div
      aria-hidden="true"
      className={`bg-slate-200 dark:bg-slate-800 ${className}`}
    />
  );
}

function LoadingToolbar({ view }: { view: TaskView }) {
  return (
    <div
      data-task-loading-toolbar="true"
      aria-hidden="true"
      className={TOOLBAR_CLASS}
    >
      <div className="grid grid-cols-3 gap-1 border border-slate-200 bg-slate-100 p-1 sm:inline-flex sm:w-auto dark:border-slate-800 dark:bg-slate-900">
        {[0, 1, 2].map((tab) => (
          <LoadingBlock
            key={tab}
            className="h-8 w-full min-w-0 sm:w-20"
          />
        ))}
      </div>
      <div className="flex w-full items-center gap-2 sm:ml-auto sm:min-w-48 sm:max-w-xs sm:flex-1">
        <LoadingBlock className="h-9 w-full" />
        {view === "archive" && (
          <LoadingBlock className="h-9 w-9 shrink-0 sm:hidden" />
        )}
      </div>
      {view === "archive" ? (
        <LoadingBlock className="hidden h-9 w-56 sm:block" />
      ) : (
        <LoadingBlock className="h-9 w-full sm:ml-auto sm:w-28" />
      )}
    </div>
  );
}

export function TaskLoadingPage({ view }: { view: TaskView }) {
  return (
    <div
      role="status"
      aria-label={t("auth.form.loading")}
      aria-busy="true"
      className="w-full"
    >
      <LoadingToolbar view={view} />
      <TaskLoadingSkeleton view={view} announce={false} />
    </div>
  );
}
