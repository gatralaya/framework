import { useEffect, useMemo, useState } from "react";
import { t } from "../../index/view/i18n";
import { PageTitle, SiteShell } from "../../index/view/shell";
import { Button } from "../../../components/button";
import { Card } from "../../../components/card";
import { UserMenu, useCurrentUser } from "../../../components/user-menu";
import { WorkspacePills } from "../../workspaces/view/components/WorkspacePills";
import { InsightsManual } from "./components/InsightsManual";
import { getInsights, listTaskGroups, listWorkspaces, type InsightsReport, type Workspace } from "./api";

type TaskGroup = { id: string; name: string };

function readParam(name: string) {
  return new URL(window.location.href).searchParams.get(name) ?? "";
}

function formatDate(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleDateString();
}

function formatCycle(seconds: number) {
  if (!seconds) return "0";
  const days = Math.floor(seconds / 86400);
  const hours = Math.floor((seconds % 86400) / 3600);
  if (days > 0) return `${days}d ${hours}h`;
  if (hours > 0) return `${hours}h`;
  return `${Math.floor(seconds / 60)}m`;
}

export function InsightsApp() {
  const [user, , userLoading] = useCurrentUser();
  const [workspaces, setWorkspaces] = useState<Workspace[]>([]);
  const [workspacesLoading, setWorkspacesLoading] = useState(true);
  const [workspaceID, setWorkspaceID] = useState(readParam("workspace"));
  const [groups, setGroups] = useState<TaskGroup[]>([]);
  const [report, setReport] = useState<InsightsReport | null>(null);
  const [preset, setPreset] = useState(readParam("preset") || "7d");
  const [start, setStart] = useState(readParam("start"));
  const [end, setEnd] = useState(readParam("end"));
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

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
      setWorkspaces(items);
      setWorkspaceID((current) =>
        current && items.some((item) => item.id === current) ? current : items[0]?.id ?? "",
      );
      setWorkspacesLoading(false);
    }).catch((err) => {
      if (cancelled) return;
      setWorkspaces([]);
      setWorkspaceID("");
      setWorkspacesLoading(false);
      setError(err instanceof Error ? err.message : t("insights.error_load"));
      setLoading(false);
    });
    return () => { cancelled = true; };
  }, [user?.email, userLoading]);

  useEffect(() => {
    if (userLoading || workspacesLoading) return;
    if (!user?.email || !workspaceID) {
      setLoading(false);
      return;
    }
    if (preset === "custom" && (!start || !end || end < start)) {
      setLoading(false);
      setError("");
      setReport(null);
      return;
    }
    let cancelled = false;
    setLoading(true);
    setError("");
    void Promise.all([
      getInsights(user.email, workspaceID, preset, start, end),
      listTaskGroups(user.email, workspaceID),
    ]).then(([data, groupData]) => {
      if (cancelled) return;
      setReport(data);
      setGroups(groupData.groups ?? []);
    }).catch((err) => {
      if (cancelled) return;
      setReport(null);
      setError(err instanceof Error ? err.message : t("insights.error_load"));
    }).finally(() => {
      if (!cancelled) setLoading(false);
    });
    return () => { cancelled = true; };
  }, [user?.email, userLoading, workspacesLoading, workspaceID, preset, start, end]);

  const active = useMemo(
    () => workspaces.find((item) => item.id === workspaceID),
    [workspaces, workspaceID],
  );

  const changeWorkspace = (id: string) => {
    setWorkspaceID(id);
    const url = new URL(window.location.href);
    url.searchParams.set("workspace", id);
    window.history.replaceState(null, "", url.toString());
  };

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

  const customRangeValid =
    preset !== "custom" || (Boolean(start) && Boolean(end) && end >= start);

  return (
    <SiteShell
      title={<PageTitle>{t("insights.title")}</PageTitle>}
      username={user?.email}
      navPath="/insights"
      contentClassName="max-w-6xl"
      mainClassName="px-3 py-4 sm:px-6 sm:py-6"
      headerTrailing={<UserMenu user={user} loading={userLoading} />}
      rightPanel={<InsightsManual />}
      headerActions={
        <WorkspacePills
          workspaces={workspaces}
          active={active}
          onSelect={changeWorkspace}
        />
      }
    >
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

        {preset === "custom" && !customRangeValid && (
          <Card role="alert" className="p-4 text-sm text-red-700 dark:text-red-300">
            {t("insights.period.invalid")}
          </Card>
        )}

        {loading && (
          <div role="status" aria-busy="true" aria-label={t("insights.loading")} className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
            {[0, 1, 2, 3].map((item) => (
              <Card key={item} className="h-28 animate-pulse bg-slate-200 dark:bg-slate-800" />
            ))}
          </div>
        )}

        {!loading && error && (
          <Card role="alert" className="p-4 text-sm">
            {error}
          </Card>
        )}

        {!loading && !error && report && (
          <>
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
                <p className="mt-2 text-3xl font-semibold">{report.throughput}</p>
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
                      const name = groups.find((group) => group.id === statusID)?.name ?? statusID;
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

            <Card className="p-4 text-sm text-slate-600 dark:text-slate-300">
              <p>
                {t("insights.period.summary", {
                  start: formatDate(report.period.start),
                  end: formatDate(report.period.end),
                })}
              </p>
              <p className="mt-2">{t("insights.throughput.definition")}</p>
              <p className="mt-1">{t("insights.cycle.definition")}</p>
              {!report.history_available ? (
                <p className="mt-2 font-medium">{t("insights.history.not_available")}</p>
              ) : report.projection_updated_at ? (
                <p className="mt-2">
                  {t("insights.projection.updated", { date: formatDate(report.projection_updated_at) })}
                </p>
              ) : null}
            </Card>
          </>
        )}
      </div>
    </SiteShell>
  );
}
