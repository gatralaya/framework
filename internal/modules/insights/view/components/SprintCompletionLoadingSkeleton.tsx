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

export function SprintCompletionLoadingSkeleton() {
  return (
    <div
      role="status"
      aria-label={t("insights.completion.loading")}
      aria-busy="true"
      className="space-y-4"
    >
      <Card className="p-4">
        <Block className="h-6 w-1/3" />
        <Block className="mt-3 h-[330px] w-full" />
      </Card>
      <Card className="p-4">
        <Block className="h-6 w-1/3" />
        <div className="mt-3 h-64 w-full border border-slate-200 dark:border-slate-800" />
      </Card>
    </div>
  );
}
