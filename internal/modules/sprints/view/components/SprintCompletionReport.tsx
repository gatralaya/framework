import { getLang, t } from "../../../app/view/i18n";
import { Card } from "../../../../components/card";
import type { SprintCompletionReport as SprintCompletionReportData } from "../api";

function formatDate(value: string) {
  const date = new Date(`${value.slice(0, 10)}T00:00:00Z`);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat(getLang() === "en" ? "en-US" : "id-ID", {
    year: "numeric",
    month: "short",
    day: "numeric",
    timeZone: "UTC",
  }).format(date);
}

function isReferenceDateFuture(value: string) {
  return value > new Date().toISOString().slice(0, 10);
}

function formatRate(value: number) {
  return new Intl.NumberFormat(getLang() === "en" ? "en-US" : "id-ID", {
    maximumFractionDigits: 1,
    minimumFractionDigits: value % 1 === 0 ? 0 : 1,
  }).format(value);
}

function pointStatus(point: SprintCompletionReportData["points"][number]) {
  if (point.completion_rate !== null) return t("insights.completion.status.available");
  if (isReferenceDateFuture(point.reference_date)) return t("insights.completion.status.future");
  if (point.history_available && point.total_scope === 0) return t("insights.completion.status.empty_scope");
  return t("insights.completion.status.history");
}

function metricsStatusLabel(point: SprintCompletionReportData["points"][number]) {
  if (point.metrics_status && point.metrics_status !== "available") {
    return t(`insights.completion.metrics.status.${point.metrics_status}`);
  }
  if (point.commitment_reliability_status === "empty_initial_scope") {
    return t("insights.completion.metrics.status.empty_initial_scope");
  }
  return null;
}

export function SprintCompletionReportView({ report }: { report: SprintCompletionReportData }) {
  const width = Math.max(720, report.points.length * 120);
  const height = 330;
  const left = 58;
  const right = 24;
  const top = 24;
  const bottom = 232;
  const chartWidth = width - left - right;
  const chartHeight = bottom - top;
  const x = (index: number) => left + ((index + 0.5) * chartWidth) / report.points.length;
  const y = (value: number) => bottom - (value / 100) * chartHeight;
  const barWidth = Math.min(48, Math.max(20, chartWidth / report.points.length * 0.5));
  const yTicks = [100, 75, 50, 25, 0];

  return (
    <>
      <Card className="p-4">
        <h2 className="font-semibold">{t("insights.completion.chart.title")}</h2>
        <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">
          {t("insights.completion.definition")}
        </p>
        <div className="mt-3 overflow-x-auto">
          <svg
            viewBox={`0 0 ${width} ${height}`}
            role="img"
            aria-label={t("insights.completion.chart.label")}
            style={{ width: `max(100%, ${width}px)` }}
            className="h-auto max-w-none overflow-visible font-sans text-slate-500 dark:text-slate-400"
          >
            <title>{t("insights.completion.chart.title")}</title>
            {yTicks.map((tick) => (
              <g key={tick}>
                <line x1={left} x2={width - right} y1={y(tick)} y2={y(tick)} stroke="currentColor" strokeOpacity="0.2" />
                <text x={left - 10} y={y(tick) + 4} textAnchor="end" className="fill-current text-[12px]">{tick}%</text>
              </g>
            ))}
            <line x1={left} x2={width - right} y1={bottom} y2={bottom} stroke="currentColor" strokeOpacity="0.5" />
            {report.points.map((point, index) => {
              const center = x(index);
              if (point.completion_rate === null) {
                return (
                  <g key={point.id}>
                    <path d={`M ${center - 5} ${bottom - 5} l 10 10 M ${center + 5} ${bottom - 5} l -10 10`} stroke="#d97706" strokeWidth="2" />
                    <text x={center} y={bottom + 42} textAnchor="middle" className="fill-current text-[12px]">{point.name}</text>
                  </g>
                );
              }
              const barTop = y(point.completion_rate);
              return (
                <g key={point.id}>
                  {point.completion_rate === 0 ? (
                    <circle cx={center} cy={bottom} r="4" fill="#0284c7" />
                  ) : (
                    <rect x={center - barWidth / 2} y={barTop} width={barWidth} height={bottom - barTop} fill="#0284c7" />
                  )}
                  <text x={center} y={Math.max(top + 14, barTop - 7)} textAnchor="middle" className="fill-current text-[12px] font-medium">
                    {formatRate(point.completion_rate)}%
                  </text>
                  <text x={center} y={bottom + 42} textAnchor="middle" className="fill-current text-[12px]">{point.name}</text>
                </g>
              );
            })}
            <text x={(left + width - right) / 2} y={height - 3} textAnchor="middle" className="fill-current text-[12px]">
              {t("insights.completion.chart.axis.sprint")}
            </text>
            <text transform={`translate(14 ${(top + bottom) / 2}) rotate(-90)`} textAnchor="middle" className="fill-current text-[12px]">
              {t("insights.completion.chart.axis.percent")}
            </text>
          </svg>
        </div>
        <div className="mt-3 flex flex-wrap gap-x-5 gap-y-2 text-sm" aria-label={t("insights.completion.chart.legend")}>
          <span>
            <span aria-hidden="true" className="mr-2 inline-block h-3 w-3 bg-sky-600 align-middle" />
            {t("insights.completion.legend.available")}
          </span>
          <span>
            <svg aria-hidden="true" viewBox="0 0 12 12" className="mr-2 inline-block h-3 w-3 align-middle">
              <path d="M2 2l8 8M10 2l-8 8" stroke="#d97706" strokeWidth="2" />
            </svg>
            {t("insights.completion.legend.unavailable")}
          </span>
        </div>
      </Card>

      <Card className="p-4">
        <h2 className="font-semibold">{t("insights.completion.table.title")}</h2>
        <div className="mt-3 overflow-x-auto">
          <table className="w-full min-w-[52rem] border-collapse text-left text-sm">
            <caption className="sr-only">{t("insights.completion.table.caption")}</caption>
            <thead>
              <tr className="border-b border-slate-200 whitespace-nowrap dark:border-slate-800">
                <th scope="col" className="min-w-[12rem] px-3 py-2">{t("insights.completion.table.sprint")}</th>
                <th scope="col" className="px-3 py-2">{t("insights.completion.table.period")}</th>
                <th scope="col" className="px-3 py-2">{t("insights.completion.table.reference_date")}</th>
                <th scope="col" className="px-3 py-2">{t("insights.completion.table.completed")}</th>
                <th scope="col" className="px-3 py-2">{t("insights.completion.table.scope")}</th>
                <th scope="col" className="px-3 py-2">{t("insights.completion.table.rate")}</th>
                <th scope="col" className="px-3 py-2">{t("insights.completion.table.initial_scope")}</th>
                <th scope="col" className="px-3 py-2">{t("insights.completion.table.commitment_reliability")}</th>
                <th scope="col" className="px-3 py-2">{t("insights.completion.table.scope_additions")}</th>
                <th scope="col" className="px-3 py-2">{t("insights.completion.table.scope_removals")}</th>
                <th scope="col" className="px-3 py-2">{t("insights.completion.table.carryover")}</th>
                <th scope="col" className="min-w-[20rem] px-3 py-2">{t("insights.completion.table.status")}</th>
              </tr>
            </thead>
            <tbody>
              {report.points.map((point) => (
                <tr key={point.id} className="border-b border-slate-100 last:border-0 dark:border-slate-800">
                  <th scope="row" className="px-3 py-2 font-medium">{point.name}</th>
                  <td className="px-3 py-2">
                    {point.start_date ? formatDate(point.start_date) : "—"}
                    {" – "}
                    {point.end_date ? formatDate(point.end_date) : "—"}
                  </td>
                  <td className="px-3 py-2">{formatDate(point.reference_date)}</td>
                  <td className="px-3 py-2">{point.completed ?? "—"}</td>
                  <td className="px-3 py-2">{point.total_scope ?? "—"}</td>
                  <td className="px-3 py-2 font-semibold">
                    {point.completion_rate === null ? "—" : `${formatRate(point.completion_rate)}%`}
                  </td>
                  <td className="px-3 py-2">{point.initial_scope ?? "—"}</td>
                  <td className="px-3 py-2">
                    {point.commitment_reliability == null ? "—" : `${formatRate(point.commitment_reliability)}%`}
                  </td>
                  <td className="px-3 py-2">{point.scope_additions ?? "—"}</td>
                  <td className="px-3 py-2">{point.scope_removals ?? "—"}</td>
                  <td className="px-3 py-2">{point.carryover ?? "—"}</td>
                  <td className="px-3 py-2">
                    <span>{pointStatus(point)}</span>
                    {metricsStatusLabel(point) && (
                      <p className="mt-1 text-xs text-slate-600 dark:text-slate-300">
                        {metricsStatusLabel(point)}
                      </p>
                    )}
                    {point.projection_delayed && (
                      <p role="status" className="mt-1 text-amber-700 dark:text-amber-300">
                        {t("insights.completion.projection_delayed")}
                      </p>
                    )}
                    {point.projection_updated_at && (
                      <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                        {t("insights.completion.projection_updated", { date: formatDate(point.projection_updated_at) })}
                      </p>
                    )}
                    {point.history_available_from && (
                      <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                        {t("insights.completion.history_available_from", { date: formatDate(point.history_available_from) })}
                      </p>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </Card>
    </>
  );
}
