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

export function VelocityLoadingSkeleton() {
  return (
    <div
      role="status"
      aria-label={t("insights.velocity.loading")}
      aria-busy="true"
      className="space-y-4"
    >
      <div aria-hidden="true" className="text-sm">
        <Block className="mb-1 h-5 w-28" />
        <Block className="h-10 w-48" />
      </div>
      <Card className="p-4">
        <Block className="h-6 w-1/3" />
        <Block className="mt-3 h-[330px] w-full" />
        <Block className="mt-3 h-5 w-2/3" />
      </Card>
      <Card className="p-4">
        <Block className="h-6 w-1/3" />
        <div className="mt-3 h-64 w-full overflow-hidden">
          <div className="h-full w-full border border-slate-200 dark:border-slate-800" />
        </div>
      </Card>
    </div>
  );
}
