import {
  useCallback,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { getLang, t } from "../../../app/view/i18n";
import { Card } from "../../../../components/card";
import { Dropdown } from "../../../../components/dropdown";
import type { SessionUser } from "../../../../components/user-menu";
import {
  getSprintChart,
  listSprints,
  listWorkspaces,
  type Sprint,
  type SprintChartPoint,
  type SprintChartReport,
  type Workspace,
} from "../api";
import { SprintChartLoadingSkeleton } from "./SprintChartLoadingSkeleton";

function readParam(name: string, search?: string) {
  return new URLSearchParams(search ?? window.location.search).get(name) ?? "";
}

function formatDate(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleDateString(getLang() === "en" ? "en-US" : "id-ID", {
    year: "numeric",
    month: "short",
    day: "numeric",
  });
}

function formatChartDate(value: string) {
  const date = new Date(`${value}T00:00:00Z`);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat(getLang() === "en" ? "en-US" : "id-ID", {
    day: "numeric",
    month: "short",
    ...(value.length >= 7 ? { year: "numeric" } : {}),
    timeZone: "UTC",
  }).format(date);
}

function errorMessage(error: unknown) {
  return error instanceof Error ? error.message : t("insights.sprint_chart.error_load");
}

function SprintChartSprintFilter({
  sprints,
  value,
  disabled,
  onChange,
}: {
  sprints: Sprint[];
  value: string;
  disabled: boolean;
  onChange: (value: string) => void;
}) {
  const options = sprints.length === 0
    ? [{ value: "", label: t("insights.sprint_chart.no_sprints") }]
    : sprints.map((sprint) => ({ value: sprint.id, label: sprint.name }));

  return (
    <label className="flex items-center gap-2 whitespace-nowrap text-xs font-medium text-slate-600 dark:text-slate-300">
      <span className="hidden sm:inline">{t("insights.sprint_chart.sprint")}</span>
      <Dropdown
        id="insights-sprint-chart-filter"
        ariaLabel={t("insights.sprint_chart.sprint")}
        value={sprints.length === 0 ? "" : value}
        options={options}
        onChange={onChange}
        disabled={disabled || sprints.length === 0}
        align="right"
        triggerClassName="h-9 max-w-32 justify-between px-2 text-sm sm:max-w-40"
        menuClassName="max-h-64 overflow-y-auto"
        renderTrigger={(option) => (
          <span className="truncate">{option?.label}</span>
        )}
      />
    </label>
  );
}

function lineSegments(
  points: SprintChartPoint[],
  valueKey: "remaining" | "completed" | "total_scope",
  x: (index: number) => number,
  y: (value: number) => number,
) {
  const segments: string[] = [];
  let current: string[] = [];
  points.forEach((point, index) => {
    const value = point[valueKey];
    if (value === null) {
      if (current.length > 0) {
        segments.push(current.join(" "));
        current = [];
      }
      return;
    }
    current.push(`${current.length === 0 ? "M" : "L"} ${x(index)} ${y(value)}`);
  });
  if (current.length > 0) segments.push(current.join(" "));
  return segments;
}

function SprintChart({
  report,
  chartView,
}: {
  report: SprintChartReport;
  chartView: "burndown" | "burnup";
}) {
  const width = 720;
  const height = 250;
  const left = 56;
  const right = 20;
  const top = 24;
  const bottom = 190;
  const chartWidth = width - left - right;
  const chartHeight = bottom - top;
  const numericValues = report.points.flatMap((point) => {
    const values: number[] = [];
    if (chartView === "burndown") {
      if (point.remaining !== null) values.push(point.remaining);
    } else {
      if (point.completed !== null) values.push(point.completed);
      if (point.total_scope !== null) values.push(point.total_scope);
    }
    return values;
  });
  const maximum = Math.max(1, ...numericValues);
  const x = (index: number) =>
    left +
    (report.points.length <= 1
      ? chartWidth / 2
      : (index * chartWidth) / (report.points.length - 1));
  const y = (value: number) => bottom - (value / maximum) * chartHeight;
  const yTicks = [...new Set([maximum, Math.ceil(maximum / 2), 0])].sort((a, b) => b - a);
  const xTickIndexes = [
    ...new Set([0, Math.floor((report.points.length - 1) / 2), report.points.length - 1]),
  ];
  const title =
    chartView === "burndown"
      ? t("insights.sprint_chart.burndown.title")
      : t("insights.sprint_chart.burnup.title");
  const ariaLabel =
    chartView === "burndown"
      ? t("insights.sprint_chart.burndown.label")
      : t("insights.sprint_chart.burnup.label");

  return (
    <Card className="p-4">
      <h2 className="font-semibold">{title}</h2>
      <svg
        viewBox={`0 0 ${width} ${height}`}
        role="img"
        aria-label={ariaLabel}
        className="mt-3 h-auto w-full overflow-visible text-slate-500 dark:text-slate-400"
      >
        <title>{title}</title>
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
        {chartView === "burndown" ? (
          <>
            {lineSegments(report.points, "remaining", x, y).map((line, index) => (
              <path
                key={index}
                d={line}
                fill="none"
                stroke="#0284c7"
                strokeWidth="3"
              />
            ))}
            {report.points.map((point, index) =>
              point.remaining === null ? null : (
                <circle
                  key={point.bucket_date}
                  cx={x(index)}
                  cy={y(point.remaining)}
                  r="4"
                  fill="#0284c7"
                >
                  <title>
                    {`${formatChartDate(point.bucket_date)}: ${point.remaining}`}
                  </title>
                </circle>
              ),
            )}
          </>
        ) : (
          <>
            {lineSegments(report.points, "completed", x, y).map((line, index) => (
              <path
                key={`completed-${index}`}
                d={line}
                fill="none"
                stroke="#16a34a"
                strokeWidth="3"
              />
            ))}
            {lineSegments(report.points, "total_scope", x, y).map((line, index) => (
              <path
                key={`scope-${index}`}
                d={line}
                fill="none"
                stroke="#7c3aed"
                strokeWidth="3"
                strokeDasharray="8 5"
              />
            ))}
            {report.points.map((point, index) => (
              <g key={point.bucket_date}>
                {point.completed !== null && (
                  <circle
                    cx={x(index)}
                    cy={y(point.completed)}
                    r="4"
                    fill="#16a34a"
                  >
                    <title>
                      {`${formatChartDate(point.bucket_date)} ${t("insights.sprint_chart.completed")}: ${point.completed}`}
                    </title>
                  </circle>
                )}
                {point.total_scope !== null && (
                  <circle
                    cx={x(index)}
                    cy={y(point.total_scope)}
                    r="3"
                    fill="#7c3aed"
                    stroke="#ffffff"
                    strokeWidth="1"
                  >
                    <title>
                      {`${formatChartDate(point.bucket_date)} ${t("insights.sprint_chart.total_scope")}: ${point.total_scope}`}
                    </title>
                  </circle>
                )}
              </g>
            ))}
          </>
        )}
        {xTickIndexes.map((index) => {
          const point = report.points[index];
          if (!point) return null;
          return (
            <text
              key={point.bucket_date}
              x={x(index)}
              y={bottom + 22}
              textAnchor={index === 0 ? "start" : index === report.points.length - 1 ? "end" : "middle"}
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
          {t("insights.sprint_chart.axis.date")}
        </text>
        <text
          transform={`translate(14 ${(top + bottom) / 2}) rotate(-90)`}
          textAnchor="middle"
          className="fill-current text-[12px]"
        >
          {t("insights.sprint_chart.axis.count")}
        </text>
      </svg>
      <div className="mt-3 flex flex-wrap gap-x-5 gap-y-2 text-sm" aria-label={t("insights.sprint_chart.legend")}>
        {chartView === "burndown" ? (
          <span>
            <span aria-hidden="true" className="mr-2 inline-block h-[3px] w-6 align-middle bg-sky-600" />
            {t("insights.sprint_chart.remaining")}
          </span>
        ) : (
          <>
            <span>
              <span aria-hidden="true" className="mr-2 inline-block h-[3px] w-6 align-middle bg-green-600" />
              {t("insights.sprint_chart.completed")}
            </span>
            <span>
              <span
                aria-hidden="true"
                className="mr-2 inline-block h-[3px] w-6 align-middle border-t-2 border-dashed border-violet-600"
              />
              {t("insights.sprint_chart.total_scope")}
            </span>
          </>
        )}
      </div>
    </Card>
  );
}

export function SprintChartApp({
  search,
  user,
  userLoading,
  setHeaderActions,
}: {
  search?: string;
  user: SessionUser | null;
  userLoading: boolean;
  setHeaderActions?: (actions: ReactNode | null) => void;
}) {
  const [workspaces, setWorkspaces] = useState<Workspace[]>([]);
  const [workspacesLoading, setWorkspacesLoading] = useState(true);
  const [workspaceError, setWorkspaceError] = useState("");
  const [workspaceID, setWorkspaceID] = useState(() => readParam("workspace", search));
  const [sprints, setSprints] = useState<Sprint[]>([]);
  const [sprintsLoading, setSprintsLoading] = useState(false);
  const [sprintsError, setSprintsError] = useState("");
  const [sprintID, setSprintID] = useState(() => readParam("sprint", search));
  const [report, setReport] = useState<SprintChartReport | null>(null);
  const [chartLoading, setChartLoading] = useState(false);
  const [chartError, setChartError] = useState("");
  const [activeChart, setActiveChart] = useState<"burndown" | "burnup">("burndown");

  useEffect(() => {
    if (search === undefined) return;
    setChartError("");
    setWorkspaceID(readParam("workspace", search));
    setSprintID(readParam("sprint", search));
  }, [search]);

  useEffect(() => {
    if (user && window.location.pathname === "/insights") {
      window.history.replaceState(
        null,
        "",
        `/${user.email}/insights${window.location.search}`,
      );
    }
  }, [user]);

  useEffect(() => {
    setChartError("");
    if (userLoading) return;
    if (!user?.email) {
      setWorkspaces([]);
      setWorkspacesLoading(false);
      setWorkspaceError("");
      return;
    }
    let cancelled = false;
    setWorkspacesLoading(true);
    setWorkspaceError("");
    void listWorkspaces(user.email)
      .then((data) => {
        if (cancelled) return;
        const items = data.workspaces ?? [];
        setWorkspaces(items);
        setWorkspaceID((current) => {
          if (current && items.some((item) => item.id === current)) return current;
          return (items.find((item) => item.type === "personal") ?? items[0])?.id ?? "";
        });
      })
      .catch((error) => {
        if (cancelled) return;
        setWorkspaces([]);
        setWorkspaceID("");
        setSprintID("");
        setSprints([]);
        setSprintsLoading(false);
        setSprintsError("");
        setReport(null);
        setChartLoading(false);
        setChartError("");
        setWorkspaceError(errorMessage(error));
      })
      .finally(() => {
        if (!cancelled) setWorkspacesLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [user?.email, userLoading]);

  useEffect(() => {
    setChartError("");
    if (userLoading || workspacesLoading || workspaceError || !user?.email || !workspaceID) {
      if (!workspacesLoading && (workspaceError || !user?.email || !workspaceID)) {
        setSprints([]);
        setSprintsLoading(false);
        setSprintsError("");
        setReport(null);
        setChartLoading(false);
      }
      return;
    }
    let cancelled = false;
    setSprintsLoading(true);
    setSprintsError("");
    setSprints([]);
    setReport(null);
    setChartLoading(false);
    void listSprints(user.email, workspaceID)
      .then((data) => {
        if (cancelled) return;
        const items = data.sprints ?? [];
        setSprints(items);
        setSprintID((current) => {
          if (current && items.some((item) => item.id === current)) return current;
          return items[0]?.id ?? "";
        });
      })
      .catch((error) => {
        if (cancelled) return;
        setSprints([]);
        setSprintID("");
        setReport(null);
        setChartLoading(false);
        setChartError("");
        setSprintsError(errorMessage(error));
      })
      .finally(() => {
        if (!cancelled) setSprintsLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [user?.email, userLoading, workspacesLoading, workspaceError, workspaceID]);

  useEffect(() => {
    setChartError("");
    if (
      userLoading ||
      workspacesLoading ||
      sprintsLoading ||
      workspaceError ||
      sprintsError ||
      !user?.email ||
      !workspaceID ||
      !sprintID
    ) {
      if (
        !userLoading &&
        !workspacesLoading &&
        !sprintsLoading &&
        (workspaceError || sprintsError || !workspaceID || !sprintID)
      ) {
        setReport(null);
        setChartLoading(false);
      }
      return;
    }
    let cancelled = false;
    setChartLoading(true);
    setChartError("");
    setReport(null);
    void getSprintChart(user.email, workspaceID, sprintID)
      .then((data) => {
        if (!cancelled) setReport(data);
      })
      .catch((error) => {
        if (!cancelled) {
          setReport(null);
          setChartError(errorMessage(error));
        }
      })
      .finally(() => {
        if (!cancelled) setChartLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [
    user?.email,
    userLoading,
    workspacesLoading,
    sprintsLoading,
    workspaceError,
    sprintsError,
    workspaceID,
    sprintID,
  ]);

  const selectedSprint = useMemo(
    () => sprints.find((sprint) => sprint.id === sprintID) ?? null,
    [sprints, sprintID],
  );

  const changeWorkspace = (next: string) => {
    setChartError("");
    setWorkspaceID(next);
    setSprintID("");
    const url = new URL(window.location.href);
    url.searchParams.set("workspace", next);
    url.searchParams.delete("sprint");
    window.history.replaceState(null, "", url.toString());
  };

  const changeSprint = useCallback((next: string) => {
    setChartError("");
    setSprintID(next);
    const url = new URL(window.location.href);
    url.searchParams.set("workspace", workspaceID);
    url.searchParams.set("sprint", next);
    window.history.replaceState(null, "", url.toString());
  }, [workspaceID]);

  useEffect(() => {
    if (!setHeaderActions) return;
    setHeaderActions(
      <SprintChartSprintFilter
        sprints={sprints}
        value={sprintID}
        disabled={workspacesLoading || sprintsLoading}
        onChange={changeSprint}
      />,
    );
    return () => setHeaderActions(null);
  }, [
    changeSprint,
    setHeaderActions,
    sprintID,
    sprints,
    sprintsLoading,
    workspacesLoading,
  ]);

  const pageLoading = userLoading || workspacesLoading || sprintsLoading || chartLoading;

  return (
    <div className="mx-auto w-full max-w-6xl">
      <div className="space-y-4">
        <div>
          <h1 className="text-xl font-semibold">{t("insights.sprint_chart.title")}</h1>
          {selectedSprint && (
            <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">
              {selectedSprint.name}
            </p>
          )}
        </div>

        <div
          role="tablist"
          aria-label={t("insights.sprint_chart.tabs")}
          className="flex border-b border-slate-200 dark:border-slate-800"
          onKeyDown={(event) => {
            let next: "burndown" | "burnup" | undefined;
            if (event.key === "ArrowRight" || event.key === "ArrowLeft") {
              event.preventDefault();
              next = activeChart === "burndown" ? "burnup" : "burndown";
            } else if (event.key === "Home") {
              event.preventDefault();
              next = "burndown";
            } else if (event.key === "End") {
              event.preventDefault();
              next = "burnup";
            }
            if (next) {
              setActiveChart(next);
              document.getElementById(`sprint-chart-tab-${next}`)?.focus();
            }
          }}
        >
          {(["burndown", "burnup"] as const).map((chart) => (
            <button
              key={chart}
              id={`sprint-chart-tab-${chart}`}
              type="button"
              role="tab"
              aria-selected={activeChart === chart}
              aria-controls="sprint-chart-panel"
              tabIndex={activeChart === chart ? 0 : -1}
              className={`border-b-2 px-4 py-2 text-sm font-medium focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 ${
                activeChart === chart
                  ? "border-sky-600 text-sky-700 dark:text-sky-300"
                  : "border-transparent text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-white"
              }`}
              onClick={() => setActiveChart(chart)}
            >
              {t(`insights.sprint_chart.${chart}.title`)}
            </button>
          ))}
        </div>

        {!setHeaderActions && !workspacesLoading && workspaces.length > 0 && (
          <div className="flex flex-wrap items-end gap-3" role="group" aria-label={t("insights.sprint_chart.selectors")}>
            <div className="text-sm">
              <span className="mb-1 block">{t("insights.sprint_chart.workspace")}</span>
              <Dropdown
                id="sprint-chart-workspace"
                ariaLabel={t("insights.sprint_chart.workspace")}
                value={workspaceID}
                options={workspaces.map((workspace) => ({
                  value: workspace.id,
                  label: workspace.type === "personal"
                      ? t("tasks.workspace.personal")
                      : workspace.name,
                }))}
                onChange={changeWorkspace}
                triggerClassName="min-w-48 justify-between px-3 py-2 text-sm"
                menuClassName="min-w-full"
              />
            </div>
            <div className="text-sm">
              <span className="mb-1 block">{t("insights.sprint_chart.sprint")}</span>
              <Dropdown
                id="sprint-chart-sprint"
                ariaLabel={t("insights.sprint_chart.sprint")}
                value={sprints.length === 0 ? "" : sprintID}
                options={sprints.length === 0
                  ? [{ value: "", label: t("insights.sprint_chart.no_sprints") }]
                  : sprints.map((sprint) => ({
                      value: sprint.id,
                      label: sprint.name,
                    }))}
                onChange={changeSprint}
                disabled={sprintsLoading || sprints.length === 0}
                triggerClassName="min-w-56 justify-between px-3 py-2 text-sm"
                menuClassName="min-w-full"
              />
            </div>
          </div>
        )}

        {pageLoading && <SprintChartLoadingSkeleton />}

        {!pageLoading && workspaceError && (
          <Card role="alert" className="p-4 text-sm text-red-700 dark:text-red-300">
            {workspaceError}
          </Card>
        )}

        {!pageLoading && !workspaceError && workspaces.length === 0 && (
          <Card role="status" className="p-4 text-sm">
            {t("insights.sprint_chart.no_workspaces")}
          </Card>
        )}

        {!pageLoading && !workspaceError && workspaces.length > 0 && sprintsError && (
          <Card role="alert" className="p-4 text-sm text-red-700 dark:text-red-300">
            {sprintsError}
          </Card>
        )}

        {!pageLoading && !workspaceError && !sprintsError && workspaces.length > 0 && sprints.length === 0 && (
          <Card role="status" className="p-4 text-sm">
            {t("insights.sprint_chart.no_sprints")}
          </Card>
        )}

        {!pageLoading && !workspaceError && !sprintsError && chartError && (
          <Card role="alert" className="p-4 text-sm text-red-700 dark:text-red-300">
            {chartError}
          </Card>
        )}

        {!pageLoading && !workspaceError && !sprintsError && !chartError && report && !report.history_available && (
          <Card role="status" className="p-4">
            <h2 className="font-semibold">{t("insights.sprint_chart.history_unavailable")}</h2>
            <p className="mt-2 text-sm text-slate-600 dark:text-slate-300">
              {t("insights.sprint_chart.history_unavailable_desc")}
            </p>
          </Card>
        )}

        {!pageLoading && !workspaceError && !sprintsError && !chartError && report && report.history_available && report.points.length === 0 && (
          <Card role="status" className="p-4 text-sm">
            {t("insights.sprint_chart.no_data")}
          </Card>
        )}

        {!pageLoading && !workspaceError && !sprintsError && !chartError && report && report.history_available && report.points.length > 0 && (
          <>
            {report.history_available_from && (
              <Card role="status" className="p-4 text-sm text-amber-800 dark:text-amber-200">
                {t("insights.sprint_chart.history_partial", {
                  date: formatDate(report.history_available_from),
                })}
              </Card>
            )}
            <p className="text-sm text-slate-500 dark:text-slate-400">
              {t("insights.sprint_chart.period", {
                start: formatDate(report.period.start),
                end: formatDate(report.period.end),
              })}
            </p>
            <div
              id="sprint-chart-panel"
              role="tabpanel"
              aria-labelledby={`sprint-chart-tab-${activeChart}`}
              tabIndex={0}
            >
              <SprintChart report={report} chartView={activeChart} />
            </div>
            <Card className="p-4">
              <h2 className="font-semibold">{t("insights.sprint_chart.table_title")}</h2>
              <div className="mt-3 overflow-x-auto">
                <table className="w-full border-collapse text-sm">
                  <caption className="sr-only">{t("insights.sprint_chart.table_caption")}</caption>
                  <thead>
                    <tr className="border-b border-slate-200 text-left dark:border-slate-800">
                      <th scope="col" className="px-2 py-2">{t("insights.sprint_chart.axis.date")}</th>
                      <th scope="col" className="px-2 py-2">{t("insights.sprint_chart.remaining")}</th>
                      <th scope="col" className="px-2 py-2">{t("insights.sprint_chart.completed")}</th>
                      <th scope="col" className="px-2 py-2">{t("insights.sprint_chart.total_scope")}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {report.points.map((point) => (
                      <tr key={point.bucket_date} className="border-b border-slate-100 last:border-0 dark:border-slate-900">
                        <th scope="row" className="px-2 py-2 font-normal">
                          {formatChartDate(point.bucket_date)}
                        </th>
                        <td className="px-2 py-2">
                          {point.remaining === null ? t("insights.sprint_chart.unavailable") : point.remaining}
                        </td>
                        <td className="px-2 py-2">
                          {point.completed === null ? t("insights.sprint_chart.unavailable") : point.completed}
                        </td>
                        <td className="px-2 py-2">
                          {point.total_scope === null ? t("insights.sprint_chart.unavailable") : point.total_scope}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </Card>
            <Card className="p-4 text-sm text-slate-600 dark:text-slate-300">
              <p>{t("insights.sprint_chart.remaining_definition")}</p>
              <p className="mt-1">{t("insights.sprint_chart.burnup_definition")}</p>
              {report.projection_updated_at ? (
                <p className="mt-2">
                  {t("insights.sprint_chart.projection_updated", {
                    date: formatDate(report.projection_updated_at),
                  })}
                </p>
              ) : (
                <p role="status" className="mt-2">
                  {t("insights.sprint_chart.projection_delayed")}
                </p>
              )}
            </Card>
          </>
        )}
      </div>
    </div>
  );
}
