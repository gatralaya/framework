import { useEffect, useState } from "react";
import { Card } from "../../../../components/card";
import type { PrivatePageProps } from "../../../../components/private-app/contract";
import { t } from "../../../app/view/i18n";
import {
  getSprintCompletion,
  getVelocity,
  listWorkspaces,
  type SprintCompletionReport,
  type VelocityReport,
} from "../api";
import { VelocityLoadingSkeleton } from "./VelocityLoadingSkeleton";
import { VelocityReportView } from "./VelocityReport";
import { SprintCompletionLoadingSkeleton } from "./SprintCompletionLoadingSkeleton";
import { SprintCompletionReportView } from "./SprintCompletionReport";

function readWorkspaceParam(search?: string): string {
  if (search !== undefined) {
    return new URLSearchParams(search).get("workspace") ?? "";
  }
  if (typeof window === "undefined") return "";
  return new URLSearchParams(window.location.search).get("workspace") ?? "";
}

function useActiveWorkspace({ user, userLoading, search }: PrivatePageProps) {
  const [workspaceID, setWorkspaceID] = useState(() => readWorkspaceParam(search));
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [noWorkspaces, setNoWorkspaces] = useState(false);

  useEffect(() => {
    const param = readWorkspaceParam(search);
    if (param) setWorkspaceID(param);
  }, [search]);

  useEffect(() => {
    if (userLoading) return;
    if (!user?.email) {
      setLoading(false);
      return;
    }
    let cancelled = false;
    setLoading(true);
    void listWorkspaces(user.email)
      .then((data) => {
        if (cancelled) return;
        const workspaces = data.workspaces ?? [];
        setNoWorkspaces(workspaces.length === 0);
        const requested = readWorkspaceParam(search);
        setWorkspaceID(
          workspaces.some((workspace) => workspace.id === requested)
            ? requested
            : workspaces[0]?.id ?? "",
        );
      })
      .catch((err) => {
        if (!cancelled) setError(err instanceof Error ? err.message : "Failed to load workspaces");
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [user?.email, userLoading, search]);

  return { username: user?.email ?? "", workspaceID, loading: userLoading || loading, error, noWorkspaces };
}

export function SprintVelocityPage(props: PrivatePageProps) {
  const { username, workspaceID, loading: wsLoading, error: wsError, noWorkspaces } = useActiveWorkspace(props);
  const [report, setReport] = useState<VelocityReport | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    if (wsLoading) return;
    if (!username || !workspaceID) {
      setReport(null);
      setLoading(false);
      return;
    }
    let cancelled = false;
    setLoading(true);
    setError("");
    void getVelocity(username, workspaceID)
      .then((data) => {
        if (!cancelled) setReport(data);
      })
      .catch((err) => {
        if (!cancelled) {
          setReport(null);
          setError(err instanceof Error ? err.message : "Failed to load velocity");
        }
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [username, workspaceID, wsLoading]);

  if (wsLoading || loading) return <VelocityLoadingSkeleton />;
  if (wsError || error) {
    return (
      <Card role="alert" className="p-4 text-sm text-red-700 dark:text-red-300">
        {wsError || error}
      </Card>
    );
  }
  if (noWorkspaces) {
    return <Card role="status" className="p-4 text-sm text-slate-500 dark:text-slate-400">{t("insights.velocity.no_workspaces")}</Card>;
  }
  if (!report || report.points.length === 0) {
    return (
      <Card role="status" className="p-4 text-sm text-slate-500 dark:text-slate-400">
        {t("insights.velocity.no_sprints")}
      </Card>
    );
  }
  return <VelocityReportView report={report} />;
}

export function SprintCompletionPage(props: PrivatePageProps) {
  const { username, workspaceID, loading: wsLoading, error: wsError, noWorkspaces } = useActiveWorkspace(props);
  const [report, setReport] = useState<SprintCompletionReport | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    if (wsLoading) return;
    if (!username || !workspaceID) {
      setReport(null);
      setLoading(false);
      return;
    }
    let cancelled = false;
    setLoading(true);
    setError("");
    void getSprintCompletion(username, workspaceID)
      .then((data) => {
        if (!cancelled) setReport(data);
      })
      .catch((err) => {
        if (!cancelled) {
          setReport(null);
          setError(err instanceof Error ? err.message : "Failed to load sprint completion");
        }
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [username, workspaceID, wsLoading]);

  if (wsLoading || loading) return <SprintCompletionLoadingSkeleton />;
  if (wsError || error) {
    return (
      <Card role="alert" className="p-4 text-sm text-red-700 dark:text-red-300">
        {wsError || error}
      </Card>
    );
  }
  if (noWorkspaces) {
    return <Card role="status" className="p-4 text-sm text-slate-500 dark:text-slate-400">{t("insights.completion.no_workspaces")}</Card>;
  }
  if (!report || report.points.length === 0) {
    return (
      <Card role="status" className="p-4 text-sm text-slate-500 dark:text-slate-400">
        {t("insights.completion.no_sprints")}
      </Card>
    );
  }
  return <SprintCompletionReportView report={report} />;
}
