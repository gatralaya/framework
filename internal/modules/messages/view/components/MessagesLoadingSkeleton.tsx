import { t } from "../../../app/view/i18n";

export function MessagesLoadingSkeleton({ announce = true }: { announce?: boolean } = {}) {
  return (
    <div
      data-route-skeleton="messages"
      role={announce ? "status" : undefined}
      aria-label={announce ? t("messages.loading") : undefined}
      aria-busy={announce ? "true" : undefined}
      className="space-y-2"
    >
      <div aria-hidden="true" className="space-y-2">
        {[0, 1, 2].map((item) => (
          <div
            key={item}
            className="rounded border border-slate-200 bg-white p-2 dark:border-slate-800 dark:bg-slate-950 space-y-2"
          >
            <div className="h-3 w-1/3 animate-pulse rounded bg-slate-200 dark:bg-slate-800" />
            <div className="h-4 w-full animate-pulse rounded bg-slate-200 dark:bg-slate-800" />
            <div className="h-3 w-1/4 animate-pulse rounded bg-slate-200 dark:bg-slate-800" />
          </div>
        ))}
      </div>
    </div>
  );
}
