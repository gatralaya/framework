import { t } from "../../../app/view/i18n";

export function PlanLoadingSkeleton({ announce = true }: { announce?: boolean }) {
  const block = "animate-pulse bg-slate-200 dark:bg-slate-800";
  const bars = [
    "col-span-3",
    "col-start-2 col-span-2",
    "col-start-3 col-span-3",
    "col-start-4 col-span-2",
    "col-span-2",
    "col-start-2 col-span-3",
  ];

  return (
    <div
      data-route-skeleton="plan"
      role={announce ? "status" : undefined}
      aria-label={announce ? t("plan.loading") : undefined}
      aria-busy={announce ? "true" : undefined}
    >
      <div aria-hidden="true" className="mx-auto flex h-full w-full max-w-5xl flex-col gap-2">
        <div className="flex h-9 items-center gap-2">
          <div className={`${block} h-3 w-24`} />
          <div className={`${block} h-8 w-28`} />
        </div>
        <div
          className="min-h-0 max-h-[calc(100dvh-12rem)] flex-1 overflow-auto rounded border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-950"
          style={{ borderRadius: "4px" }}
        >
          <div className="grid h-10 grid-cols-[minmax(10rem,14rem)_repeat(6,minmax(3rem,1fr))] border-b border-slate-200 dark:border-slate-800">
            <div className="border-r border-slate-200 dark:border-slate-800" />
            {Array.from({ length: 6 }, (_, index) => (
              <div
                key={index}
                className="border-r border-slate-200 p-3 last:border-r-0 dark:border-slate-800"
              >
                <div className={`${block} h-3 w-full`} />
              </div>
            ))}
          </div>
          {bars.map((bar, row) => (
            <div
              key={row}
              className="grid h-10 grid-cols-[minmax(10rem,14rem)_repeat(6,minmax(3rem,1fr))] border-b border-slate-100 dark:border-slate-800/70"
            >
              <div className="flex items-center border-r border-slate-200 px-3 dark:border-slate-800">
                <div className={`${block} h-3 w-28`} />
              </div>
              <div className="col-span-6 grid grid-cols-6 items-center gap-1 px-1">
                <div className={`${block} ${bar} h-5`} />
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
