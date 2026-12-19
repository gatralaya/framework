import { t } from "../../../app/view/i18n";
import { Card } from "../../../../components/card";

function Block({ className }: { className: string }) {
  return (
    <div
      aria-hidden="true"
      className={`animate-pulse bg-slate-200 dark:bg-slate-800 ${className}`}
    />
  );
}

export function SprintChartLoadingSkeleton() {
  return (
    <div
      role="status"
      aria-label={t("insights.sprint_chart.loading")}
      aria-busy="true"
      className="w-full"
    >
      <div aria-hidden="true" className="space-y-4">
        <div className="flex flex-wrap items-end gap-2">
          <div className="text-sm">
            <Block className="mb-1 h-5 w-28" />
            <Block className="h-10 w-48" />
          </div>
          <div className="text-sm">
            <Block className="mb-1 h-5 w-24" />
            <Block className="h-10 w-56" />
          </div>
        </div>
        <Card className="p-4">
          <Block className="h-6 w-1/3" />
          <Block className="mt-3 aspect-[720/250] w-full" />
          <Block className="mt-3 h-5 w-2/3" />
        </Card>
        <Card className="p-4">
          <Block className="h-6 w-1/3" />
          <div className="mt-3 h-64 w-full overflow-hidden">
            <div className="h-full w-full border border-slate-200 dark:border-slate-800" />
          </div>
        </Card>
      </div>
    </div>
  );
}
