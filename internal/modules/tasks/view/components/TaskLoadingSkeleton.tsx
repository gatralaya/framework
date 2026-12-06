import { t } from "../../../../modules/index/view/i18n";
import { TASK_STATUSES } from "../types";

type Props = {
  view: "board" | "list" | "archive";
};

const BLOCK = "bg-slate-200 dark:bg-slate-800";

function SkeletonBlock({ className }: { className: string }) {
  return <div className={`${BLOCK} ${className}`} />;
}

function BoardSkeleton() {
  return (
    <div className="flex snap-x snap-mandatory gap-3 overflow-hidden xl:grid xl:grid-cols-3">
      {TASK_STATUSES.map((status) => (
        <section
          key={status}
          className="w-[calc(100%-2rem)] max-w-[22rem] shrink-0 snap-start border border-slate-200 p-2.5 dark:border-slate-800 xl:w-auto xl:max-w-none"
        >
          <div className="mb-2 flex h-5 items-center justify-between">
            <SkeletonBlock className="h-3 w-24" />
            <SkeletonBlock className="h-3 w-6" />
          </div>
          <div className="space-y-1.5">
            {[0, 1].map((item) => (
              <div
                key={item}
                className="space-y-2 border border-slate-100 bg-white p-2 dark:border-slate-800/70 dark:bg-slate-950"
              >
                <SkeletonBlock className="h-3 w-3/4" />
                <SkeletonBlock className="h-2.5 w-1/2" />
                <div className="flex justify-between pt-1">
                  <SkeletonBlock className="h-6 w-16" />
                  <SkeletonBlock className="h-6 w-20" />
                </div>
              </div>
            ))}
          </div>
          <SkeletonBlock className="mt-2 h-8 w-full border border-dashed border-slate-300 dark:border-slate-700" />
        </section>
      ))}
    </div>
  );
}

function ListSkeleton() {
  return (
    <div className="space-y-2.5">
      {TASK_STATUSES.map((status) => (
        <section
          key={status}
          className="border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-950"
        >
          <header className="flex h-9 items-center justify-between border-b border-slate-100 px-2.5 dark:border-slate-800/70 sm:px-3">
            <div className="flex items-center gap-2">
              <SkeletonBlock className="h-3.5 w-20" />
              <SkeletonBlock className="h-3 w-5" />
            </div>
            <div className="flex gap-1">
              <SkeletonBlock className="h-7 w-16" />
              <SkeletonBlock className="h-7 w-8" />
            </div>
          </header>
          {[0, 1].map((item) => (
            <div
              key={item}
              className="space-y-1.5 border-b border-slate-100 px-2.5 py-2 last:border-b-0 dark:border-slate-800/70 sm:px-3"
            >
              <SkeletonBlock className="h-3.5 w-2/3" />
              <SkeletonBlock className="h-2.5 w-1/2" />
            </div>
          ))}
        </section>
      ))}
    </div>
  );
}

function ArchiveSkeleton() {
  return (
    <div className="space-y-2.5">
      <div className="flex h-9 items-center justify-between border border-slate-200 bg-white px-2.5 dark:border-slate-800 dark:bg-slate-950 sm:px-3">
        <SkeletonBlock className="h-3 w-32" />
        <div className="flex items-center gap-1.5">
          <SkeletonBlock className="h-7 w-16" />
          <SkeletonBlock className="h-7 w-8" />
          <SkeletonBlock className="h-7 w-14" />
        </div>
      </div>
      <div className="border border-slate-200 dark:border-slate-800">
        {[0, 1, 2].map((item) => (
          <div
            key={item}
            className="flex min-h-11 items-center justify-between gap-2 border-b border-slate-100 bg-white px-2.5 py-1.5 last:border-b-0 dark:border-slate-800/70 dark:bg-slate-950 sm:px-3"
          >
            <div className="min-w-0 flex-1 space-y-1.5">
              <SkeletonBlock className="h-3.5 w-2/3" />
              <SkeletonBlock className="h-2.5 w-1/3" />
            </div>
            <div className="flex shrink-0 items-center gap-1">
              <SkeletonBlock className="h-7 w-14" />
              <SkeletonBlock className="h-7 w-7" />
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

export function TaskLoadingSkeleton({ view }: Props) {
  return (
    <div
      role="status"
      aria-label={t("auth.form.loading")}
      aria-busy="true"
    >
      <div aria-hidden="true">
        {view === "board" ? (
          <BoardSkeleton />
        ) : view === "list" ? (
          <ListSkeleton />
        ) : (
          <ArchiveSkeleton />
        )}
      </div>
    </div>
  );
}
