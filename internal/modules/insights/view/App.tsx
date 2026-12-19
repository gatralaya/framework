import { useEffect, useState } from "react";
import { getLang, t } from "../../app/view/i18n";
import { Button } from "../../../components/button";
import { Card } from "../../../components/card";
import { InsightsLoadingSkeleton } from "./components/InsightsLoadingSkeleton";
import type { SessionUser } from "../../../components/user-menu";


import { getAgingWIP, getDeliveryWorkload, getFlow, getInsights, listWorkspaces, type AgingWIPReport, type DeliveryWorkloadReport, type FlowReport, type InsightsReport, type Workspace } from "./api";

function getCustomRangeIssue(start: string, end: string): string {
  if (!start || !end) return "";
  const s = new Date(`${start}T00:00:00Z`).getTime();
  const e = new Date(`${end}T00:00:00Z`).getTime();
  if (Number.isNaN(s) || Number.isNaN(e) || e < s) return t("insights.period.invalid");
  if ((e - s) / 86400000 > 731) return t("insights.period.too_long");
  return "";
}

function ThroughputChart({
  points,
  historyAvailable,
}: {
  points: { bucket_date: string; throughput_count: number }[];
  historyAvailable: boolean;
}) {
  if (!historyAvailable) {
    return (
      <Card className="p-4 text-sm text-slate-500">
        {t("insights.history.unavailable")}
      </Card>
    );
  }
  const width = 720;
  const height = 250;
  const padding = { top: 16, right: 20, bottom: 42, left: 48 };
  const chartWidth = width - padding.left - padding.right;
  const chartHeight = height - padding.top - padding.bottom;
  const maxCount = Math.max(1, ...points.map((point) => point.throughput_count));
  const coordinates = points.map((point, index) => ({
    ...point,
    x: padding.left + (points.length <= 1 ? chartWidth / 2 : (index / (points.length - 1)) * chartWidth),
    y: padding.top + chartHeight - (point.throughput_count / maxCount) * chartHeight,
  }));
  const line = coordinates
    .map((point, index) => `${index === 0 ? "M" : "L"}${point.x},${point.y}`)
    .join(" ");
  const labelStep = Math.max(1, Math.ceil(points.length / 6));
  const hasThroughput = points.some((point) => point.throughput_count > 0);

  return (
    <Card className="p-4">
      <h2 className="font-semibold">{t("insights.chart.title")}</h2>
      {!hasThroughput && (
        <p className="mt-2 text-sm text-slate-500 dark:text-slate-400">
          {t("insights.chart.no_throughput")}
        </p>
      )}
      <div className="mt-3 w-full overflow-x-auto">
        <svg
          role="img"
          aria-label={t("insights.chart.label")}
          viewBox={`0 0 ${width} ${height}`}
          className="mx-auto block min-w-[540px] max-w-full text-slate-500"
        >
          {[0, Math.ceil(maxCount / 2), maxCount].filter((value, index, values) => values.indexOf(value) === index).map((value) => {
            const y = padding.top + chartHeight - (value / maxCount) * chartHeight;
            return (
              <g key={value}>
                <line x1={padding.left} x2={width - padding.right} y1={y} y2={y} stroke="currentColor" strokeOpacity="0.16" />
                <text x={padding.left - 10} y={y + 4} textAnchor="end" className="fill-current text-[11px]">{value}</text>
              </g>
            );
          })}
          <line x1={padding.left} x2={width - padding.right} y1={padding.top + chartHeight} y2={padding.top + chartHeight} stroke="currentColor" strokeOpacity="0.4" />
          {coordinates.length > 1 && <path d={line} fill="none" stroke="#6366f1" strokeWidth="3" strokeLinejoin="round" strokeLinecap="round" />}
          {coordinates.map((point) => (
            <circle key={point.bucket_date} cx={point.x} cy={point.y} r="4" fill="#6366f1">
              <title>{`${point.bucket_date}: ${point.throughput_count}`}</title>
            </circle>
          ))}
          {coordinates.filter((_, index) => index % labelStep === 0 || index === coordinates.length - 1).map((point) => (
            <text key={point.bucket_date} x={point.x} y={height - 14} textAnchor="middle" className="fill-current text-[11px]">
              {point.bucket_date.slice(5)}
            </text>
          ))}
        </svg>
      </div>
      <div className="sr-only">
        <table>
          <caption>{t("insights.chart.table_caption")}</caption>
          <thead>
            <tr>
              <th scope="col">{t("insights.chart.axis.date")}</th>
              <th scope="col">{t("insights.chart.axis.count")}</th>
            </tr>
          </thead>
          <tbody>
            {points.map((point) => (
              <tr key={point.bucket_date}>
                <td>{point.bucket_date}</td>
                <td>{point.throughput_count}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </Card>
  );
}

function formatDate(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toISOString().slice(0, 10);
}

function formatCycle(seconds: number | null): string {
  if (seconds === null) return "—";
  if (seconds < 3600) return `${Math.round(seconds / 60)}m`;
  if (seconds < 86400) return `${(seconds / 3600).toFixed(1)}h`;
  const days = Math.floor(seconds / 86400);
  const hours = Math.round((seconds % 86400) / 3600);
  return `${days}d ${hours}h`;
}

function readParam(name: string, search?: string): string {
  if (search !== undefined) {
    return new URLSearchParams(search).get(name) ?? "";
  }
  if (typeof window === "undefined") return "";
  return new URLSearchParams(window.location.search).get(name) ?? "";
}

export function InsightsApp({
  search,
  user,
  userLoading,
}: {
  search?: string;
  user: SessionUser | null;
  userLoading: boolean;
}) {
  const [workspacesLoading, setWorkspacesLoading] = useState(true);
  const [workspaceID, setWorkspaceID] = useState(() => readParam("workspace", search));
  const [report, setReport] = useState<InsightsReport | null>(null);
  const [flowReport, setFlowReport] = useState<FlowReport | null>(null);
  const [deliveryWorkload, setDeliveryWorkload] = useState<DeliveryWorkloadReport | null>(null);
  const [agingWIP, setAgingWIP] = useState<AgingWIPReport | null>(null);
  const [preset, setPreset] = useState(() => readParam("preset", search) || "7d");
  const [start, setStart] = useState(() => readParam("start", search));
  const [end, setEnd] = useState(() => readParam("end", search));
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    if (search === undefined) return;
    setWorkspaceID(readParam("workspace", search));
    setPreset(readParam("preset", search) || "7d");
    setStart(readParam("start", search));
    setEnd(readParam("end", search));
  }, [search]);

  useEffect(() => {
    if (user && window.location.pathname === "/insights") {
      window.history.replaceState(null, "", `/${user.email}/insights${window.location.search}`);
    }
  }, [user]);

  useEffect(() => {
    if (userLoading) return;
    if (!user?.email) {
      setWorkspacesLoading(false);
      setLoading(false);
      return;
    }
    let cancelled = false;
    setWorkspacesLoading(true);
    void listWorkspaces(user.email).then((data) => {
      if (cancelled) return;
      const items = data.workspaces ?? [];
      setWorkspaceID((current) =>
        current && items.some((item) => item.id === current)
          ? current
          : (items.find((item) => item.type === "personal") ?? items[0])?.id ?? "",
      );
      setWorkspacesLoading(false);
    }).catch((err) => {
      if (cancelled) return;
      setWorkspaceID("");
      setWorkspacesLoading(false);
      setError(err instanceof Error ? err.message : t("insights.error_load"));
      setLoading(false);
    });
    void getFlow(user.email, workspaceID).then((data) => {
      if (!cancelled) setFlowReport(data);
    }).catch(() => {
      if (!cancelled) setFlowReport(null);
    });
    void getDeliveryWorkload(user.email, workspaceID, preset === "custom" ? start : "", preset === "custom" ? end : "").then((data) => {
      if (!cancelled) setDeliveryWorkload(data);
    }).catch(() => {
      if (!cancelled) setDeliveryWorkload(null);
    });
    void getAgingWIP(user.email, workspaceID).then((data) => {
      if (!cancelled) setAgingWIP(data);
    }).catch(() => {
      if (!cancelled) setAgingWIP(null);
    });
    return () => { cancelled = true; };
  }, [user?.email, userLoading]);

  useEffect(() => {
    if (userLoading || workspacesLoading) return;
    if (!user?.email || !workspaceID) {
      setLoading(false);
      return;
    }
    if (preset === "custom" && getCustomRangeIssue(start, end)) {
      setLoading(false);
      setError("");
      setReport(null);
      return;
    }
    let cancelled = false;
    setLoading(true);
    setError("");
    void getInsights(user.email, workspaceID, preset, start, end).then((data) => {
      if (cancelled) return;
      setReport(data);
    }).catch((err) => {
      if (cancelled) return;
      setReport(null);
      setError(err instanceof Error ? err.message : t("insights.error_load"));
    }).finally(() => {
      if (!cancelled) setLoading(false);
    });
    void getFlow(user.email, workspaceID).then((data) => {
      if (!cancelled) setFlowReport(data);
    }).catch(() => {
      if (!cancelled) setFlowReport(null);
    });
    void getDeliveryWorkload(user.email, workspaceID, preset === "custom" ? start : "", preset === "custom" ? end : "").then((data) => {
      if (!cancelled) setDeliveryWorkload(data);
    }).catch(() => {
      if (!cancelled) setDeliveryWorkload(null);
    });
    void getAgingWIP(user.email, workspaceID).then((data) => {
      if (!cancelled) setAgingWIP(data);
    }).catch(() => {
      if (!cancelled) setAgingWIP(null);
    });
    return () => { cancelled = true; };
  }, [user?.email, userLoading, workspacesLoading, workspaceID, preset, start, end]);

  const changePreset = (next: string) => {
    setPreset(next);
    const url = new URL(window.location.href);
    url.searchParams.set("preset", next);
    if (next !== "custom") {
      url.searchParams.delete("start");
      url.searchParams.delete("end");
    }
    window.history.replaceState(null, "", url.toString());
  };

  const customRangeIssue =
    preset === "custom" ? getCustomRangeIssue(start, end) : "";

  return (
    <div className="mx-auto w-full max-w-6xl">
      <div className="space-y-4">
        <div className="flex flex-wrap items-end gap-2" role="group" aria-label={t("insights.period.label")}>
          {(["7d", "14d", "30d", "custom"] as const).map((option) => (
            <Button
              key={option}
              variant={preset === option ? "primary" : "secondary"}
              aria-pressed={preset === option}
              onClick={() => changePreset(option)}
            >
              {t(`insights.period.${option}`)}
            </Button>
          ))}
          {preset === "custom" && (
            <>
              <label className="text-sm">
                <span className="mb-1 block">{t("insights.period.start")}</span>
                <input
                  type="date"
                  value={start}
                  onChange={(event) => {
                    setStart(event.target.value);
                    const url = new URL(window.location.href);
                    url.searchParams.set("start", event.target.value);
                    window.history.replaceState(null, "", url.toString());
                  }}
                  aria-label={t("insights.period.start")}
                  className="border border-slate-300 bg-white px-3 py-2 dark:border-slate-700 dark:bg-slate-950"
                />
              </label>
              <label className="text-sm">
                <span className="mb-1 block">{t("insights.period.end")}</span>
                <input
                  type="date"
                  value={end}
                  onChange={(event) => {
                    setEnd(event.target.value);
                    const url = new URL(window.location.href);
                    url.searchParams.set("end", event.target.value);
                    window.history.replaceState(null, "", url.toString());
                  }}
                  aria-label={t("insights.period.end")}
                  className="border border-slate-300 bg-white px-3 py-2 dark:border-slate-700 dark:bg-slate-950"
                />
              </label>
            </>
          )}
        </div>

        {customRangeIssue && (
          <Card role="alert" className="p-4 text-sm text-red-700 dark:text-red-300">
            {t(
              customRangeIssue === "too_long"
                ? "insights.period.too_long"
                : "insights.period.invalid",
            )}
          </Card>
        )}

        {loading && <InsightsLoadingSkeleton includeToolbar={false} />}

        {!loading && error && (
          <Card role="alert" className="p-4 text-sm">
            {error}
          </Card>
        )}

        {!loading && !error && report && (
          <>
            {report.includes_synthetic_starter_activity && (
              <Card role="status" className="p-4 text-sm text-amber-800 dark:text-amber-200">
                {t("insights.sample_data.disclosure")}
              </Card>
            )}
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
              <Card className="p-4">
                <p className="text-sm text-slate-500 dark:text-slate-400">{t("insights.snapshot.active")}</p>
                <p className="mt-2 text-3xl font-semibold">{report.snapshot.active_total}</p>
              </Card>
              <Card className="p-4">
                <p className="text-sm text-slate-500 dark:text-slate-400">{t("insights.snapshot.unassigned")}</p>
                <p className="mt-2 text-3xl font-semibold">{report.snapshot.unassigned_total}</p>
              </Card>
              <Card className="p-4">
                <p className="text-sm text-slate-500 dark:text-slate-400">{t("insights.snapshot.overdue")}</p>
                <p className="mt-2 text-3xl font-semibold">{report.snapshot.overdue_total}</p>
              </Card>
              <Card className="p-4">
                <p className="text-sm text-slate-500 dark:text-slate-400">{t("insights.metrics.throughput")}</p>
                <p className="mt-2 text-3xl font-semibold">
                  {report.history_available ? report.throughput : "—"}
                </p>
                {!report.history_available && (
                  <p role="status" className="mt-2 text-sm text-slate-500 dark:text-slate-400">
                    {t("insights.period.throughput_unavailable")}
                  </p>
                )}
              </Card>
            </div>

            <div className="grid gap-3 lg:grid-cols-2">
              <Card className="p-4">
                <h2 className="font-semibold">{t("insights.status.title")}</h2>
                {Object.keys(report.snapshot.status_counts).length === 0 ? (
                  <p className="mt-3 text-sm text-slate-500">{t("insights.empty")}</p>
                ) : (
                  <dl className="mt-3 space-y-2">
                    {Object.entries(report.snapshot.status_counts).map(([statusID, count]) => {
                      const name = report.groups.find((group) => group.id === statusID)?.name ?? statusID;
                      return (
                        <div key={statusID} className="flex justify-between gap-3 border-b border-slate-200 pb-2 last:border-0 dark:border-slate-800">
                          <dt className="text-sm">{name}</dt>
                          <dd className="font-semibold">{count}</dd>
                        </div>
                      );
                    })}
                  </dl>
                )}
              </Card>
              <Card className="p-4">
                <h2 className="font-semibold">{t("insights.metrics.cycle")}</h2>
                {report.cycle_task_count === 0 ? (
                  <p className="mt-3 text-sm text-slate-500">{t("insights.history.empty")}</p>
                ) : (
                  <>
                    <p className="mt-2 text-3xl font-semibold">{formatCycle(report.cycle_median_seconds)}</p>
                    <p className="mt-2 text-sm text-slate-500">
                      {t("insights.metrics.cycle_count", { count: String(report.cycle_task_count) })}
                    </p>
                  </>
                )}
              </Card>
            </div>

            <ThroughputChart
              points={report.throughput_by_day ?? []}
              historyAvailable={report.history_available}
            />

            {flowReport ? (
              <Card className="p-4" data-testid="flow-metrics-card">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <h2 className="font-semibold">Created vs. Resolved &amp; Weekly Throughput</h2>
                  <span className="text-xs text-slate-500">
                    Last {flowReport.weeks} weeks
                  </span>
                </div>
                <div className="mt-3 grid gap-3 sm:grid-cols-4">
                  <div>
                    <p className="text-xs text-slate-500">Created</p>
                    <p className="text-xl font-semibold">{flowReport.summary.total_created}</p>
                  </div>
                  <div>
                    <p className="text-xs text-slate-500">Resolved</p>
                    <p className="text-xl font-semibold">{flowReport.summary.total_resolved}</p>
                  </div>
                  <div>
                    <p className="text-xs text-slate-500">Net Backlog</p>
                    <p className="text-xl font-semibold">
                      {flowReport.summary.net_backlog_change > 0
                        ? `+${flowReport.summary.net_backlog_change}`
                        : flowReport.summary.net_backlog_change}
                    </p>
                  </div>
                  <div>
                    <p className="text-xs text-slate-500">Avg Weekly Throughput</p>
                    <p className="text-xl font-semibold">
                      {flowReport.summary.average_weekly_throughput.toFixed(1)}
                    </p>
                  </div>
                </div>
                <div className="mt-4 space-y-2">
                  {flowReport.buckets.map((bucket) => (
                    <div
                      key={bucket.period_start}
                      className="flex items-center justify-between text-xs text-slate-600 dark:text-slate-300"
                    >
                      <span>{bucket.period_start}</span>
                      <span>
                        +{bucket.created_count} created / {bucket.resolved_count} resolved
                      </span>
                    </div>
                  ))}
                </div>
              </Card>
            ) : null}

            {deliveryWorkload ? (
              <Card className="p-4" data-testid="delivery-workload-card">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <h2 className="font-semibold">Lead Time, On-Time Delivery &amp; Workload</h2>
                  <span className="text-xs text-slate-500">
                    {deliveryWorkload.start} – {deliveryWorkload.end} (UTC)
                  </span>
                </div>
                <div className="mt-3 grid gap-3 sm:grid-cols-4">
                  <div>
                    <p className="text-xs text-slate-500">Lead Time (Median)</p>
                    <p className="text-xl font-semibold">
                      {deliveryWorkload.lead_time.median_seconds !== null
                        ? `${(deliveryWorkload.lead_time.median_seconds / 86400).toFixed(1)}d`
                        : "—"}
                    </p>
                  </div>
                  <div>
                    <p className="text-xs text-slate-500">Lead Time (P85)</p>
                    <p className="text-xl font-semibold">
                      {deliveryWorkload.lead_time.p85_seconds !== null
                        ? `${(deliveryWorkload.lead_time.p85_seconds / 86400).toFixed(1)}d`
                        : "—"}
                    </p>
                  </div>
                  <div>
                    <p className="text-xs text-slate-500">On-Time Delivery</p>
                    <p className="text-xl font-semibold">
                      {deliveryWorkload.on_time_delivery.on_time_rate_pct !== null
                        ? `${deliveryWorkload.on_time_delivery.on_time_rate_pct.toFixed(0)}%`
                        : "—"}
                    </p>
                  </div>
                  <div>
                    <p className="text-xs text-slate-500">On-Time / Late</p>
                    <p className="text-xl font-semibold">
                      {deliveryWorkload.on_time_delivery.eligible_count > 0
                        ? `${deliveryWorkload.on_time_delivery.on_time_count} / ${deliveryWorkload.on_time_delivery.late_count}`
                        : "—"}
                    </p>
                  </div>
                </div>
                {deliveryWorkload.workload.length > 0 ? (
                  <div className="mt-4 overflow-x-auto">
                    <table className="w-full text-left text-xs text-slate-600 dark:text-slate-300">
                      <thead>
                        <tr className="border-b border-slate-200 dark:border-slate-700">
                          <th className="py-1.5 pr-3 font-medium">Assignee</th>
                          <th className="py-1.5 pr-3 font-medium">Active</th>
                          <th className="py-1.5 pr-3 font-medium">Overdue</th>
                          <th className="py-1.5 font-medium">Completed</th>
                        </tr>
                      </thead>
                      <tbody>
                        {deliveryWorkload.workload.map((row) => (
                          <tr
                            key={row.assignee_id || "__unassigned__"}
                            className="border-b border-slate-100 last:border-b-0 dark:border-slate-800"
                          >
                            <td className="py-1.5 pr-3">{row.assignee_label}</td>
                            <td className="py-1.5 pr-3">{row.active_count}</td>
                            <td className="py-1.5 pr-3">{row.overdue_count}</td>
                            <td className="py-1.5">{row.completed_in_period_count}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                ) : (
                  <p className="mt-4 text-xs text-slate-500">No active or completed tasks in this period.</p>
                )}
              </Card>
            ) : null}

            {agingWIP ? (
              <Card className="p-4" data-testid="aging-wip-card">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <h2 className="font-semibold">Aging WIP &amp; Stale Tasks</h2>
                  <span className="text-xs text-slate-500">
                    Threshold: {agingWIP.stale_days}d without update
                  </span>
                </div>
                <div className="mt-3 grid gap-3 sm:grid-cols-4">
                  <div>
                    <p className="text-xs text-slate-500">Active WIP</p>
                    <p className="text-xl font-semibold">{agingWIP.active_wip_count}</p>
                  </div>
                  <div>
                    <p className="text-xs text-slate-500">Median Age</p>
                    <p className="text-xl font-semibold">
                      {agingWIP.median_age_seconds !== null
                        ? `${(agingWIP.median_age_seconds / 86400).toFixed(1)}d`
                        : "—"}
                    </p>
                  </div>
                  <div>
                    <p className="text-xs text-slate-500">Max Age</p>
                    <p className="text-xl font-semibold">
                      {agingWIP.max_age_seconds !== null
                        ? `${(agingWIP.max_age_seconds / 86400).toFixed(1)}d`
                        : "—"}
                    </p>
                  </div>
                  <div>
                    <p className="text-xs text-slate-500">Stale Tasks</p>
                    <p className="text-xl font-semibold">
                      {agingWIP.stale_rate_pct !== null
                        ? `${agingWIP.stale_count} (${agingWIP.stale_rate_pct.toFixed(0)}%)`
                        : "—"}
                    </p>
                  </div>
                </div>
                {agingWIP.stale_tasks.length > 0 ? (
                  <div className="mt-4 overflow-x-auto">
                    <table className="w-full text-left text-xs">
                      <thead>
                        <tr className="border-b border-slate-200 dark:border-slate-800 text-slate-500">
                          <th className="py-1.5 pr-3">Task</th>
                          <th className="py-1.5 pr-3">Status</th>
                          <th className="py-1.5 pr-3">Assignee</th>
                          <th className="py-1.5 text-right">Age</th>
                        </tr>
                      </thead>
                      <tbody>
                        {agingWIP.stale_tasks.map((item) => (
                          <tr key={item.task_id} className="border-b border-slate-100 dark:border-slate-800/60">
                            <td className="py-1.5 pr-3 font-medium">{item.title}</td>
                            <td className="py-1.5 pr-3">{item.status}</td>
                            <td className="py-1.5 pr-3">{item.assignee_label}</td>
                            <td className="py-1.5 text-right">{(item.age_seconds / 86400).toFixed(1)}d</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                ) : (
                  <p className="mt-4 text-xs text-slate-500">No stale tasks above threshold.</p>
                )}
              </Card>
            ) : null}

            <p className="text-sm text-slate-500 dark:text-slate-400">
              {t("insights.period.summary", {
                start: formatDate(report.period.start),
                end: formatDate(report.period.end),
              })}
            </p>

            <Card className="p-4 text-sm text-slate-600 dark:text-slate-300">
              <p className="mt-2">{t("insights.throughput.definition")}</p>
              <p className="mt-1">{t("insights.cycle.definition")}</p>
              {report.history_available && report.projection_updated_at ? (
                <p className="mt-2">
                  {t("insights.projection.updated", { date: formatDate(report.projection_updated_at) })}
                </p>
              ) : null}
            </Card>
          </>
        )}
      </div>
    </div>
  );
}
