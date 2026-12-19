import { useEffect, useState } from "react";
import { getLang, t } from "../../app/view/i18n";
import { Button } from "../../../components/button";
import { Card } from "../../../components/card";
import { InsightsLoadingSkeleton } from "./components/InsightsLoadingSkeleton";
import type { SessionUser } from "../../../components/user-menu";
import { getAgingWIP, getDeliveryWorkload, getFlow, getInsights, getVelocity, listWorkspaces, type AgingWIPReport, type DeliveryWorkloadReport, type FlowReport, type InsightsReport, type VelocityReport, type Workspace } from "./api";
import { VelocityLoadingSkeleton } from "./components/VelocityLoadingSkeleton";
import { VelocityReportView } from "./components/VelocityReport";
import { SprintCompletionLoadingSkeleton } from "./components/SprintCompletionLoadingSkeleton";
import { SprintCompletionReportView } from "./components/SprintCompletionReport";
import { getSprintCompletion, type SprintCompletionReport } from "./api";

export { SprintChartApp } from "./components/SprintChartApp";

export function SprintCompletionApp({
  search,
  user,
  userLoading,
}: {
  search?: string;
  user: SessionUser | null;
  userLoading: boolean;
}) {
  const [workspaces, setWorkspaces] = useState<Workspace[]>([]);
  const [workspacesLoading, setWorkspacesLoading] = useState(true);
  const [workspaceID, setWorkspaceID] = useState(() => readParam("workspace", search));
  const [report, setReport] = useState<SprintCompletionReport | null>(null);
  const [reportLoading, setReportLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (search === undefined) return;
    setWorkspaceID(readParam("workspace", search));
  }, [search]);

  useEffect(() => {
    if (userLoading) return;
    if (!user?.email) {
      setWorkspaces([]);
      setWorkspaceID("");
      setWorkspacesLoading(false);
      setError("");
      return;
    }

    let cancelled = false;
    setWorkspacesLoading(true);
    setError("");
    void listWorkspaces(user.email)
      .then((data) => {
        if (cancelled) return;
        const items = data.workspaces ?? [];
        setWorkspaces(items);
        setWorkspaceID((current) =>
          current && items.some((workspace) => workspace.id === current)
            ? current
            : (items.find((workspace) => workspace.type === "personal") ?? items[0])?.id ?? "",
        );
      })
      .catch((cause) => {
        if (cancelled) return;
        setWorkspaces([]);
        setWorkspaceID("");
        setReport(null);
        setError(cause instanceof Error ? cause.message : t("insights.completion.error_load"));
      })
      .finally(() => {
        if (!cancelled) setWorkspacesLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [user?.email, userLoading]);

  useEffect(() => {
    if (userLoading || workspacesLoading || error || !user?.email || !workspaceID) {
      if (!userLoading && !workspacesLoading && (!workspaceID || error)) {
        setReport(null);
        setReportLoading(false);
      }
      return;
    }

    let cancelled = false;
    setReport(null);
    setReportLoading(true);
    setError("");
    void getSprintCompletion(user.email, workspaceID)
      .then((data) => {
        if (!cancelled) setReport(data);
      })
      .catch((cause) => {
        if (!cancelled) {
          setReport(null);
          setError(cause instanceof Error ? cause.message : t("insights.completion.error_load"));
        }
      })
      .finally(() => {
        if (!cancelled) setReportLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [user?.email, userLoading, workspacesLoading, workspaceID, error]);

  const loading = userLoading || workspacesLoading || reportLoading;

  return (
    <div className="w-full">
      <div className="space-y-4">
        <h1 className="text-xl font-semibold">{t("insights.completion.title")}</h1>
        {loading ? (
          <SprintCompletionLoadingSkeleton />
        ) : error ? (
          <Card role="alert" className="p-4 text-sm text-red-700 dark:text-red-300">
            {error}
          </Card>
        ) : workspaces.length === 0 ? (
          <Card role="status" className="p-4 text-sm text-slate-500 dark:text-slate-400">
            {t("insights.completion.no_workspaces")}
          </Card>
        ) : report && report.points.length === 0 ? (
          <Card role="status" className="p-4 text-sm text-slate-500 dark:text-slate-400">
            {t("insights.completion.no_sprints")}
          </Card>
        ) : report ? (
          <SprintCompletionReportView report={report} />
        ) : null}
      </div>
    </div>
  );
}

export function VelocityApp({
  search,
  user,
  userLoading,
}: {
  search?: string;
  user: SessionUser | null;
  userLoading: boolean;
}) {
  const [workspaces, setWorkspaces] = useState<Workspace[]>([]);
  const [workspacesLoading, setWorkspacesLoading] = useState(true);
  const [workspaceID, setWorkspaceID] = useState(() => readParam("workspace", search));
  const [report, setReport] = useState<VelocityReport | null>(null);
  const [reportLoading, setReportLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (search === undefined) return;
    setWorkspaceID(readParam("workspace", search));
  }, [search]);

  useEffect(() => {
    if (userLoading) return;
    if (!user?.email) {
      setWorkspaces([]);
      setWorkspaceID("");
      setWorkspacesLoading(false);
      setError("");
      return;
    }

    let cancelled = false;
    setWorkspacesLoading(true);
    setError("");
    void listWorkspaces(user.email)
      .then((data) => {
        if (cancelled) return;
        const items = data.workspaces ?? [];
        setWorkspaces(items);
        setWorkspaceID((current) =>
          current && items.some((workspace) => workspace.id === current)
            ? current
            : (items.find((workspace) => workspace.type === "personal") ?? items[0])?.id ?? "",
        );
      })
      .catch((cause) => {
        if (cancelled) return;
        setWorkspaces([]);
        setWorkspaceID("");
        setReport(null);
        setError(cause instanceof Error ? cause.message : t("insights.velocity.error_load"));
      })
      .finally(() => {
        if (!cancelled) setWorkspacesLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [user?.email, userLoading]);

  useEffect(() => {
    if (userLoading || workspacesLoading || error || !user?.email || !workspaceID) {
      if (!userLoading && !workspacesLoading && (!workspaceID || error)) {
        setReport(null);
        setReportLoading(false);
      }
      return;
    }

    let cancelled = false;
    setReport(null);
    setReportLoading(true);
    setError("");
    void getVelocity(user.email, workspaceID)
      .then((data) => {
        if (!cancelled) setReport(data);
      })
      .catch((cause) => {
        if (!cancelled) {
          setReport(null);
          setError(cause instanceof Error ? cause.message : t("insights.velocity.error_load"));
        }
      })
      .finally(() => {
        if (!cancelled) setReportLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [user?.email, userLoading, workspacesLoading, workspaceID, error]);

  const loading = userLoading || workspacesLoading || reportLoading;

  return (
    <div className="mx-auto w-full max-w-6xl">
      <div className="space-y-4">
        <h1 className="text-xl font-semibold">{t("insights.velocity.title")}</h1>
        {loading ? (
          <VelocityLoadingSkeleton />
        ) : error ? (
          <Card role="alert" className="p-4 text-sm text-red-700 dark:text-red-300">
            {error}
          </Card>
        ) : workspaces.length === 0 ? (
          <Card role="status" className="p-4 text-sm text-slate-500 dark:text-slate-400">
            {t("insights.velocity.no_workspaces")}
          </Card>
        ) : (
          <>
            {report && report.points.length === 0 ? (
              <Card role="status" className="p-4 text-sm text-slate-500 dark:text-slate-400">
                {t("insights.velocity.no_sprints")}
              </Card>
            ) : report ? (
              <VelocityReportView report={report} />
            ) : null}
          </>
        )}
      </div>
    </div>
  );
}

function readParam(name: string, search?: string) {
  return new URLSearchParams(search ?? window.location.search).get(name) ?? "";
}

function getCustomRangeIssue(start: string, end: string) {
  if (!start || !end) return "invalid";
  const startDate = new Date(`${start}T00:00:00Z`);
  const endDate = new Date(`${end}T00:00:00Z`);
  if (Number.isNaN(startDate.getTime()) || Number.isNaN(endDate.getTime()) || endDate < startDate) {
    return "invalid";
  }
  const maxEndDate = new Date(startDate);
  maxEndDate.setUTCFullYear(maxEndDate.getUTCFullYear() + 2);
  return endDate > maxEndDate ? "too_long" : "";
}

function formatDate(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleDateString();
}

function formatChartDate(value: string, withYear = false) {
  const date = new Date(`${value}T00:00:00Z`);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat(getLang() === "en" ? "en-US" : "id-ID", {
    day: "numeric",
    month: "short",
    ...(withYear ? { year: "numeric" } : {}),
    timeZone: "UTC",
  }).format(date);
}

function formatCycle(seconds: number) {
  if (!seconds) return "0";
  const days = Math.floor(seconds / 86400);
  const hours = Math.floor((seconds % 86400) / 3600);
  if (days > 0) return `${days}d ${hours}h`;
  if (hours > 0) return `${hours}h`;
  return `${Math.floor(seconds / 60)}m`;
}

function ThroughputChart({
  points,
  historyAvailable,
}: {
  points: NonNullable<InsightsReport["throughput_by_day"]>;
  historyAvailable: boolean;
}) {
  const width = 720;
  const height = 250;
  const left = 56;
  const right = 20;
  const top = 24;
  const bottom = 190;
  const chartWidth = width - left - right;
  const chartHeight = bottom - top;
  const maximum = points.reduce(
    (value, point) => Math.max(value, point.throughput_count),
    1,
  );
  const x = (index: number) =>
    left + (points.length <= 1 ? chartWidth / 2 : (index * chartWidth) / (points.length - 1));
  const y = (value: number) => bottom - (value / maximum) * chartHeight;
  const line = points
    .map((point, index) => `${index === 0 ? "M" : "L"} ${x(index)} ${y(point.throughput_count)}`)
    .join(" ");
  const yTicks = [...new Set([maximum, Math.ceil(maximum / 2), 0])];
  const xTickIndexes = [...new Set([0, Math.floor((points.length - 1) / 2), points.length - 1])];

  return (
    <Card className="p-4">
      <h2 className="font-semibold">{t("insights.chart.title")}</h2>
      {!historyAvailable ? (
        <p role="status" className="mt-3 text-sm text-slate-500 dark:text-slate-400">
          {t("insights.history.not_available")}
        </p>
      ) : (
        <>
          {points.length > 0 && (
            <svg
              viewBox={`0 0 ${width} ${height}`}
              role="img"
              aria-label={t("insights.chart.label")}
              className="mt-3 h-auto w-full overflow-visible text-slate-500 dark:text-slate-400"
            >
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
              <path d={line} fill="none" stroke="#0284c7" strokeWidth="3" />
              {points.map((point, index) => (
                <circle
                  key={point.bucket_date}
                  cx={x(index)}
                  cy={y(point.throughput_count)}
                  r="4"
                  fill="#0284c7"
                >
                  <title>
                    {`${formatChartDate(point.bucket_date, true)}: ${point.throughput_count}`}
                  </title>
                </circle>
              ))}
              {xTickIndexes.map((index) => {
                const point = points[index];
                if (!point) return null;
                return (
                  <text
                    key={point.bucket_date}
                    x={x(index)}
                    y={bottom + 22}
                    textAnchor={index === 0 ? "start" : index === points.length - 1 ? "end" : "middle"}
                    className="fill-current text-[12px]"
                  >
                    {formatChartDate(point.bucket_date)}
                  </text>
                );
              })}
              <text
                x={(left + width - right) / 2}
                y={height - 3}
                textAnchor="middle"
                className="fill-current text-[12px]"
              >
                {t("insights.chart.axis.date")}
              </text>
              <text
                transform={`translate(14 ${(top + bottom) / 2}) rotate(-90)`}
                textAnchor="middle"
                className="fill-current text-[12px]"
              >
                {t("insights.chart.axis.count")}
              </text>
            </svg>
          )}
          {points.length > 0 && (
            <table className="sr-only">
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
                    <th scope="row">{formatChartDate(point.bucket_date, true)}</th>
                    <td>{point.throughput_count}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
          {points.length > 0 && points.every((point) => point.throughput_count === 0) && (
            <p role="status" className="mt-2 text-sm text-slate-500 dark:text-slate-400">
              {t("insights.chart.no_throughput")}
            </p>
          )}
        </>
      )}
    </Card>
  );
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
