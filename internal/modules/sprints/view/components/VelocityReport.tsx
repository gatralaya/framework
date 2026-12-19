import { getLang, t } from "../../../app/view/i18n";
import { Card } from "../../../../components/card";
import type { VelocityReport as VelocityReportData } from "../api";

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

export function calculateVelocityAverage(report: VelocityReportData) {
  const available = report.points
    .map((point) => point.velocity)
    .filter((velocity): velocity is number => velocity !== null);
  if (available.length === 0) return { average: null, count: 0 };
  return {
    average: available.reduce((sum, velocity) => sum + velocity, 0) / available.length,
    count: available.length,
  };
}

function formatVelocityAverage(value: number) {
  return new Intl.NumberFormat(getLang() === "en" ? "en-US" : "id-ID", {
    maximumFractionDigits: 1,
  }).format(value);
}

function VelocityChart({ report }: { report: VelocityReportData }) {
  const width = Math.max(720, report.points.length * 120);
  const height = 330;
  const left = 58;
  const right = 24;
  const top = 24;
  const bottom = 232;
  const chartWidth = width - left - right;
  const chartHeight = bottom - top;
  const { average } = calculateVelocityAverage(report);
  const maximum = Math.max(1, ...report.points.flatMap((point) =>
    point.velocity === null ? [] : [point.velocity],
  ));
  const x = (index: number) =>
    left + ((index + 0.5) * chartWidth) / report.points.length;
  const y = (value: number) => bottom - (value / maximum) * chartHeight;
  const yTicks = [...new Set([maximum, Math.ceil(maximum / 2), 0])].sort((a, b) => b - a);
  const barWidth = Math.min(48, Math.max(20, chartWidth / report.points.length * 0.5));

  return (
    <Card className="p-4">
      <h2 className="font-semibold">{t("insights.velocity.chart.title")}</h2>
      <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">
        {t("insights.velocity.definition")}
      </p>
      <div className="mt-3 overflow-x-auto">
        <svg
          viewBox={`0 0 ${width} ${height}`}
          role="img"
          aria-label={t("insights.velocity.chart.label")}
          style={{ width: `max(100%, ${width}px)` }}
          className="h-auto max-w-none overflow-visible font-sans text-slate-500 dark:text-slate-400"
        >
          <title>{t("insights.velocity.chart.title")}</title>
          {yTicks.map((tick) => (
            <g key={tick}>
              <line
                x1={left}
                x2={width - right}
                y1={y(tick)}
                y2={y(tick)}
                stroke="currentColor"
                strokeOpacity="0.2"
              />
              <text
                x={left - 10}
                y={y(tick) + 4}
                textAnchor="end"
                className="fill-current text-[12px]"
              >
                {tick}
              </text>
            </g>
          ))}
          <line
            x1={left}
            x2={width - right}
            y1={bottom}
            y2={bottom}
            stroke="currentColor"
            strokeOpacity="0.5"
          />
          {average !== null && (
            <g data-testid="velocity-average-line">
              <line
                x1={left}
                x2={width - right}
                y1={y(average)}
                y2={y(average)}
                stroke="#7c3aed"
                strokeWidth="2"
                strokeDasharray="6 4"
                aria-label={t("insights.velocity.average.chart_label", {
                  value: formatVelocityAverage(average),
                })}
              />
              <text
                x={width - right - 4}
                y={Math.max(top + 12, y(average) - 6)}
                textAnchor="end"
                className="fill-violet-700 dark:fill-violet-300 text-[12px] font-medium"
              >
                {t("insights.velocity.average.chart_label", {
                  value: formatVelocityAverage(average),
                })}
              </text>
            </g>
          )}
          {report.points.map((point, index) => {
            const center = x(index);
            if (point.velocity === null) {
              return (
                <g key={point.sprint.id}>
                  <path
                    d={`M ${center - 5} ${bottom - 5} l 10 10 M ${center + 5} ${bottom - 5} l -10 10`}
                    stroke="#d97706"
                    strokeWidth="2"
                  />
                  <text
                    x={center}
                    y={bottom + 42}
                    textAnchor="middle"
                    className="fill-current text-[12px]"
                  >
                    {point.sprint.name}
                  </text>
                </g>
              );
            }
            const barTop = y(point.velocity);
            return (
              <g key={point.sprint.id}>
                {point.velocity === 0 ? (
                  <circle cx={center} cy={bottom} r="4" fill="#0284c7" />
                ) : (
                  <rect
                    x={center - barWidth / 2}
                    y={barTop}
                    width={barWidth}
                    height={bottom - barTop}
                    fill="#0284c7"
                  />
                )}
                <text
                  x={center}
                  y={Math.max(top + 14, barTop - 7)}
                  textAnchor="middle"
                  className="fill-current text-[12px] font-medium"
                >
                  {point.velocity}
                </text>
                <text
                  x={center}
                  y={bottom + 42}
                  textAnchor="middle"
                  className="fill-current text-[12px]"
                >
                  {point.sprint.name}
                </text>
              </g>
            );
          })}
          <text
            x={(left + width - right) / 2}
            y={height - 3}
            textAnchor="middle"
            className="fill-current text-[12px]"
          >
            {t("insights.velocity.chart.axis.sprint")}
          </text>
          <text
            transform={`translate(14 ${(top + bottom) / 2}) rotate(-90)`}
            textAnchor="middle"
            className="fill-current text-[12px]"
          >
            {t("insights.velocity.chart.axis.count")}
          </text>
        </svg>
      </div>
      <div className="mt-3 flex flex-wrap gap-x-5 gap-y-2 text-sm" aria-label={t("insights.velocity.chart.legend")}>
        <span>
          <span aria-hidden="true" className="mr-2 inline-block h-3 w-3 bg-sky-600 align-middle" />
          {t("insights.velocity.chart.legend.completed")}
        </span>
        <span>
          <svg aria-hidden="true" viewBox="0 0 12 12" className="mr-2 inline-block h-3 w-3 align-middle">
            <path d="M2 2l8 8M10 2l-8 8" stroke="#d97706" strokeWidth="2" />
          </svg>
          {t("insights.velocity.status.unavailable")}
        </span>
        {average !== null && (
          <span>
            <svg aria-hidden="true" viewBox="0 0 12 12" className="mr-2 inline-block h-3 w-3 align-middle">
              <line x1="1" x2="11" y1="6" y2="6" stroke="#7c3aed" strokeWidth="2" strokeDasharray="3 2" />
            </svg>
            {t("insights.velocity.average.chart_label", {
              value: formatVelocityAverage(average),
            })}
          </span>
        )}
      </div>
    </Card>
  );
}

function pointStatus(point: VelocityReportData["points"][number]) {
  if (point.velocity !== null) return t("insights.velocity.status.available");
  return t(
    isReferenceDateFuture(point.reference_date)
      ? "insights.velocity.status.future"
      : "insights.velocity.status.history",
  );
}

export function VelocityReportView({ report }: { report: VelocityReportData }) {
  const { average, count } = calculateVelocityAverage(report);
  const formattedAverage = average === null ? "—" : formatVelocityAverage(average);

  return (
    <>
      {report.includes_synthetic_starter_activity && (
        <Card role="status" className="p-4 text-sm text-amber-800 dark:text-amber-200">
          {t("insights.sample_data.disclosure")}
        </Card>
      )}
      <Card className="p-4">
        <h2 className="font-semibold">{t("insights.velocity.average.label")}</h2>
        <p className="mt-2 text-2xl font-semibold">
          {formattedAverage}
          {average !== null && (
            <span className="ml-2 text-sm font-normal text-slate-500 dark:text-slate-400">
              {t("insights.velocity.average.unit")}
            </span>
          )}
        </p>
        <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">
          {t("insights.velocity.average.basis", { count: String(count) })}
        </p>
      </Card>
      <VelocityChart report={report} />
      <Card className="p-4">
        <h2 className="font-semibold">{t("insights.velocity.table.title")}</h2>
        <div className="mt-3 overflow-x-auto">
          <table className="w-full min-w-[44rem] border-collapse text-left text-sm">
            <caption className="sr-only">{t("insights.velocity.table.caption")}</caption>
            <thead>
              <tr className="border-b border-slate-200 dark:border-slate-800">
                <th scope="col" className="px-3 py-2">{t("insights.velocity.table.sprint")}</th>
                <th scope="col" className="px-3 py-2">{t("insights.velocity.table.period")}</th>
                <th scope="col" className="px-3 py-2">{t("insights.velocity.table.reference_date")}</th>
                <th scope="col" className="px-3 py-2">{t("insights.velocity.table.velocity")}</th>
                <th scope="col" className="px-3 py-2">{t("insights.velocity.table.status")}</th>
              </tr>
            </thead>
            <tbody>
              {report.points.map((point) => (
                <tr key={point.sprint.id} className="border-b border-slate-100 last:border-0 dark:border-slate-800">
                  <th scope="row" className="px-3 py-2 font-medium">{point.sprint.name}</th>
                  <td className="px-3 py-2">
                    {point.sprint.start_date ? formatDate(point.sprint.start_date) : "—"}
                    {" – "}
                    {point.sprint.end_date ? formatDate(point.sprint.end_date) : "—"}
                  </td>
                  <td className="px-3 py-2">{formatDate(point.reference_date)}</td>
                  <td className="px-3 py-2 font-semibold">{point.velocity ?? "—"}</td>
                  <td className="px-3 py-2">
                    <span>{pointStatus(point)}</span>
                    {point.projection_delayed && (
                      <p role="status" className="mt-1 text-amber-700 dark:text-amber-300">
                        {t("insights.velocity.projection_delayed")}
                      </p>
                    )}
                    {point.projection_updated_at && (
                      <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                        {t("insights.velocity.projection_updated", {
                          date: formatDate(point.projection_updated_at),
                        })}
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
