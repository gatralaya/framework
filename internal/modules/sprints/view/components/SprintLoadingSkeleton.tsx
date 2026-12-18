export function SprintLoadingSkeleton() {
  const block = "animate-pulse bg-slate-200 dark:bg-slate-800";

  return (
    <div aria-hidden="true" data-route-skeleton="sprints" className="space-y-4">
      {[0, 1].map((sprint) => (
        <section
          key={sprint}
          className="rounded border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-950"
          style={{ borderRadius: "4px" }}
        >
          <header className="flex flex-wrap items-start justify-between gap-3 border-b border-slate-200 px-3 py-3 dark:border-slate-800 sm:px-4">
            <div className="space-y-2">
              <div className={`${block} h-4 w-32`} />
              <div className={`${block} h-3 w-48 max-w-full`} />
            </div>
            <div className="flex gap-2">
              <div className={`${block} h-9 w-28`} />
              <div className={`${block} h-9 w-[4.5rem]`} />
            </div>
          </header>
          <ul className="divide-y divide-slate-200 dark:divide-slate-800">
            {[0, 1].map((task) => (
              <li
                key={task}
                className="flex flex-col gap-2 px-3 py-3 sm:flex-row sm:items-center sm:justify-between sm:gap-3 sm:px-4"
              >
                <div className="space-y-2">
                  <div className={`${block} h-4 w-56 max-w-full`} />
                  <div className="flex gap-2">
                    <div className={`${block} h-3 w-20`} />
                    <div className={`${block} h-3 w-24`} />
                  </div>
                </div>
                <div className={`${block} h-9 w-full sm:w-44`} />
              </li>
            ))}
          </ul>
        </section>
      ))}
      <section className="rounded border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-950" style={{ borderRadius: "4px" }}>
        <header className="flex items-center justify-between gap-2 border-b border-slate-200 px-3 py-3 dark:border-slate-800 sm:px-4">
          <div className={`${block} h-4 w-24`} />
          <div className={`${block} h-9 w-28`} />
        </header>
        {[0, 1].map((task) => (
          <div
            key={task}
            className="flex items-center justify-between gap-3 border-b border-slate-200 px-3 py-3 last:border-b-0 dark:border-slate-800 sm:px-4"
          >
            <div className="space-y-2">
              <div className={`${block} h-4 w-56 max-w-full`} />
              <div className="flex gap-2">
                <div className={`${block} h-3 w-20`} />
                <div className={`${block} h-3 w-24`} />
              </div>
            </div>
            <div className={`${block} h-9 w-44`} />
          </div>
        ))}
      </section>
    </div>
  );
}
