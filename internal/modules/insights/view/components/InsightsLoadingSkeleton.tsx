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

function PeriodToolbarSkeleton({ customPeriod }: { customPeriod: boolean }) {
  return (
    <div className="flex flex-wrap items-end gap-2" aria-hidden="true">
      {(["7d", "14d", "30d", "custom"] as const).map((preset) => (
        <div
          key={preset}
          className="btn rounded-none bg-slate-200 shadow-none dark:bg-slate-800"
        >
          <span className="invisible">{t(`insights.period.${preset}`)}</span>
        </div>
      ))}
      {customPeriod &&
        (["start", "end"] as const).map((field) => (
          <div key={field} className="text-sm">
            <Block className="mb-1 h-5 w-24" />
            <Block className="h-10 w-40 border border-slate-300 dark:border-slate-700" />
          </div>
        ))}
    </div>
  );
}

function ReportSkeleton() {
  return (
    <div className="space-y-4" aria-hidden="true">
      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        {[0, 1, 2, 3].map((item) => (
          <Card key={item} className="p-4">
            <Block className="h-5 w-2/3" />
            <Block className="mt-2 h-9 w-1/2" />
          </Card>
        ))}
      </div>

      <div className="grid gap-3 lg:grid-cols-2">
        <Card className="p-4">
          <Block className="h-6 w-1/3" />
          <div className="mt-3 space-y-2">
            {[0, 1, 2].map((item) => (
              <div
                key={item}
                className="flex justify-between gap-3 border-b border-slate-200 pb-2 last:border-0 dark:border-slate-800"
              >
                <Block className="h-5 w-2/3" />
                <Block className="h-6 w-8" />
              </div>
            ))}
          </div>
        </Card>
        <Card className="p-4">
          <Block className="h-6 w-1/3" />
          <Block className="mt-2 h-9 w-1/2" />
          <Block className="mt-2 h-5 w-2/3" />
        </Card>
      </div>

      <Card className="p-4">
        <Block className="h-6 w-1/3" />
        <Block className="mt-3 aspect-[720/250] w-full" />
      </Card>

      <Block className="h-5 w-2/3" />

      <Card className="p-4">
        <Block className="mt-2 h-5 w-full" />
        <Block className="mt-1 h-5 w-4/5" />
        <Block className="mt-2 h-5 w-1/2" />
      </Card>
    </div>
  );
}

export function InsightsLoadingSkeleton({
  announce = true,
  includeToolbar = true,
  customPeriod = false,
}: {
  announce?: boolean;
  includeToolbar?: boolean;
  customPeriod?: boolean;
} = {}) {
  const content = (
    <>
      {includeToolbar && <PeriodToolbarSkeleton customPeriod={customPeriod} />}
      <ReportSkeleton />
    </>
  );

  return (
    <div
      data-route-skeleton="insights"
      role={announce ? "status" : undefined}
      aria-label={announce ? t("insights.loading") : undefined}
      aria-busy={announce ? "true" : undefined}
      className={
        includeToolbar
          ? "mx-auto w-full max-w-6xl"
          : "w-full"
      }
    >
      {includeToolbar ? <div className="space-y-4">{content}</div> : content}
    </div>
  );
}
