import { t } from "../../../../modules/app/view/i18n";
import { TASK_STATUSES } from "../types";

export type TaskView = "board" | "list" | "backlog" | "archive";

type Props = {
  view: TaskView;
  announce?: boolean;
};

const BLOCK = "bg-slate-200 dark:bg-slate-800";

function SkeletonBlock({ className }: { className: string }) {
  return <div className={`${BLOCK} ${className}`} />;
}

function TaskCardSkeleton({ completed = false }: { completed?: boolean }) {
  return (
    <article className="rounded border border-slate-200 bg-white p-3 shadow-sm transition-shadow dark:border-slate-800 dark:bg-slate-950">
      <div className="min-w-0">
        <div className="flex min-w-0 items-start gap-2">
          <div className="min-w-0 flex-1">
            <SkeletonBlock className="h-5 w-3/4" />
          </div>
          <SkeletonBlock className="h-6 w-6" />
        </div>
      </div>
      <div className="mt-2 flex items-center justify-between gap-2">
        <div className="flex min-w-0 items-center gap-2">
          <SkeletonBlock className="h-7 w-16" />
          <SkeletonBlock className="h-7 w-7 rounded-full" />
        </div>
        <div className="flex shrink-0 items-center">
          <SkeletonBlock className="h-6 w-6" />
          <SkeletonBlock className="h-6 w-6" />
          {completed && <SkeletonBlock className="h-7 w-7" />}
        </div>
      </div>
    </article>
  );
}

function BoardSkeleton() {
  return (
    <div className="w-full max-w-full overflow-x-auto overscroll-x-contain pb-1">
      <div className="grid w-max grid-flow-col grid-cols-[repeat(3,minmax(18rem,20rem))] gap-3 pb-2">
        {TASK_STATUSES.map((status) => (
          <section key={status} className="min-w-0 max-w-xs pb-2">
            <header className="mb-3 flex items-center justify-between gap-2 rounded border border-slate-200 bg-slate-100 px-3 py-2 dark:border-slate-800 dark:bg-slate-900">
              <div className="flex min-w-0 items-center gap-2">
                <SkeletonBlock className="h-3 w-3" />
                <SkeletonBlock className="h-2 w-2 rounded-full" />
                <SkeletonBlock className="h-5 w-24" />
                <SkeletonBlock className="h-3 w-6" />
              </div>
              <div className="flex shrink-0 items-center gap-1">
                <SkeletonBlock className="h-8 w-8" />
                <SkeletonBlock className="h-8 w-8" />
              </div>
            </header>
            <div className="space-y-2.5">
              {[0, 1].map((item) => (
                <TaskCardSkeleton
                  key={item}
                  completed={status === "done"}
                />
              ))}
              {status === "todo" && (
                <div className="flex h-8 items-center border border-dashed border-slate-300 px-2.5 dark:border-slate-700">
                  <SkeletonBlock className="h-4 w-24" />
                </div>
              )}
            </div>
          </section>
        ))}
      </div>
    </div>
  );
}

function ListGroupHeaderSkeleton({ isTodo }: { isTodo: boolean }) {
  return (
    <header className="flex items-center justify-between gap-1.5 rounded border border-slate-200 bg-slate-100 px-2 py-2 sm:gap-3 sm:px-3 dark:border-slate-800 dark:bg-slate-900">
      <div className="flex min-w-0 flex-1 items-center gap-1.5 sm:gap-2">
        <SkeletonBlock className="hidden h-3 w-3 shrink-0 sm:block" />
        <div className="flex min-w-0 items-center gap-1.5 sm:gap-2">
          <SkeletonBlock className="h-2 w-2 shrink-0 rounded-full" />
          <SkeletonBlock className="h-5 w-24" />
        </div>
        <SkeletonBlock className="h-3 w-5 shrink-0" />
      </div>
      <div className="flex shrink-0 items-center gap-1.5">
        {isTodo && (
          <div className="flex h-7 items-center gap-1 px-2 sm:h-8 sm:px-2.5">
            <SkeletonBlock className="h-3 w-3" />
            <SkeletonBlock className="hidden h-3 w-14 sm:block" />
          </div>
        )}
        {[0, 1, 2].map((control) => (
          <div
            key={control}
            className="flex h-7 w-7 items-center justify-center sm:h-8 sm:w-8"
          >
            <SkeletonBlock className="h-4 w-4" />
          </div>
        ))}
      </div>
    </header>
  );
}

function ListSkeleton() {
  return (
    <div className="space-y-5">
      {TASK_STATUSES.map((status) => (
        <section key={status} className="space-y-2.5">
          <ListGroupHeaderSkeleton isTodo={status === "todo"} />
          {status === "todo" && (
            <div className="space-y-2.5">
              {[0, 1].map((item) => (
                <TaskCardSkeleton key={item} />
              ))}
            </div>
          )}
        </section>
      ))}
    </div>
  );
}

function BacklogSkeleton() {
  return (
    <div className="space-y-5">
      <section className="space-y-2.5">
        <ListGroupHeaderSkeleton isTodo />
        <div className="space-y-2.5">
          {[0, 1].map((item) => (
            <TaskCardSkeleton key={item} />
          ))}
        </div>
      </section>
    </div>
  );
}

function ArchiveSkeleton() {
  return (
    <div
      className="overflow-hidden rounded border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-950"
      style={{ borderRadius: "4px" }}
    >
      {[0, 1, 2].map((item) => (
        <article
          key={item}
          className="grid min-h-20 gap-3 border-b border-slate-100 px-3 py-3 last:border-b-0 dark:border-slate-800/70 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-center sm:px-4 sm:py-4"
        >
          <div className="min-w-0 flex-1">
            <div className="flex min-w-0 items-baseline gap-2">
              <SkeletonBlock className="h-3.5 w-2/3" />
              <SkeletonBlock className="h-2.5 w-20" />
            </div>
            <SkeletonBlock className="mt-1 h-2.5 w-1/3" />
            <div className="mt-2 flex gap-4">
              <SkeletonBlock className="h-2.5 w-20" />
              <SkeletonBlock className="h-2.5 w-16" />
            </div>
          </div>
          <div className="flex items-center gap-1.5 sm:justify-end">
            <SkeletonBlock className="h-8 w-14" />
            <SkeletonBlock className="h-8 w-16" />
            <SkeletonBlock className="h-8 w-8" />
          </div>
        </article>
      ))}
    </div>
  );
}

export function TaskLoadingSkeleton({ view, announce = true }: Props) {
  return (
    <div
      role={announce ? "status" : undefined}
      aria-label={announce ? t("auth.form.loading") : undefined}
      aria-busy={announce ? "true" : undefined}
    >
      <div aria-hidden="true">
        {view === "board" ? (
          <BoardSkeleton />
        ) : view === "list" ? (
          <ListSkeleton />
        ) : view === "backlog" ? (
          <BacklogSkeleton />
        ) : (
          <ArchiveSkeleton />
        )}
      </div>
    </div>
  );
}
