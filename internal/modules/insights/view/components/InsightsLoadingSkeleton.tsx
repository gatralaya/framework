import { t } from "../../../app/view/i18n";
import { Card } from "../../../../components/card";

function Block({ className }: { className: string }) {
  return <div aria-hidden="true" className={`animate-pulse bg-slate-200 dark:bg-slate-800 ${className}`} />;
}

export function InsightsLoadingSkeleton({ announce = true }: { announce?: boolean } = {}) {
  return (
    <div
      data-route-skeleton="insights"
      role={announce ? "status" : undefined}
      aria-label={announce ? t("insights.loading") : undefined}
      aria-busy={announce ? "true" : undefined}
      className="mx-auto w-full max-w-6xl space-y-4"
    >
      <div aria-hidden="true">
        <div className="mb-4 flex flex-wrap gap-2">
          {[0, 1, 2].map((item) => (
            <Block key={item} className="h-8 w-28" />
          ))}
        </div>
        <div className="mb-4 flex flex-wrap items-center gap-2">
          {[0, 1, 2, 3].map((item) => (
            <Block key={item} className="h-9 w-20" />
          ))}
        </div>
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
          {[0, 1, 2, 3].map((item) => (
            <Card key={item} className="space-y-3 p-4">
              <Block className="h-3 w-2/3" />
              <Block className="h-7 w-1/2" />
            </Card>
          ))}
        </div>
        <div className="grid gap-3 lg:grid-cols-2">
          {[0, 1].map((item) => (
            <Card key={item} className="space-y-4 p-4">
              <Block className="h-4 w-1/3" />
              <Block className="h-40 w-full" />
            </Card>
          ))}
        </div>
      </div>
    </div>
  );
}
