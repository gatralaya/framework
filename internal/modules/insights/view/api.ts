import { t } from "../../app/view/i18n";

async function request<T>(
  path: string,
  fallbackError = "insights.error_load",
): Promise<T> {
  const res = await fetch(path, { credentials: "include" });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || t(fallbackError));
  return data as T;
}

export type Workspace = {
  id: string;
  name: string;
  type: "personal" | "shared";
  role: "owner" | "member";
};

export type Sprint = {
  id: string;
  workspace_id: string;
  name: string;
  start_date: string | null;
  end_date: string | null;
  created_at: string;
  updated_at: string;
};

export type SprintChartPoint = {
  bucket_date: string;
  remaining: number | null;
  completed: number | null;
  total_scope: number | null;
};

export type SprintChartReport = {
  sprint: {
    id: string;
    name: string;
    start_date: string | null;
    end_date: string | null;
  };
  period: {
    start: string;
    end: string;
  };
  unit: "tasks";
  points: SprintChartPoint[];
  history_available: boolean;
  includes_synthetic_starter_activity: boolean;
  history_available_from: string | null;
  projection_updated_at: string | null;
};

export type InsightsReport = {
  snapshot: {
    active_total: number;
    unassigned_total: number;
    overdue_total: number;
    status_counts: Record<string, number>;
  };
  groups: Array<{ id: string; name: string }>;
  period: {
    start: string;
    end: string;
    preset?: string;
  };
  throughput: number;
  throughput_by_day: Array<{
    bucket_date: string;
    throughput_count: number;
  }>;
  cycle_median_seconds: number;
  cycle_task_count: number;
  history_available: boolean;
  includes_synthetic_starter_activity: boolean;
  projection_updated_at?: string;
};

export type VelocityReport = {
  workspace_id: string;
  unit: "tasks";
  includes_synthetic_starter_activity: boolean;
  points: Array<{
    sprint: {
      id: string;
      name: string;
      start_date: string | null;
      end_date: string | null;
    };
    reference_date: string;
    velocity: number | null;
    history_available: boolean;
    history_available_from: string | null;
    projection_updated_at: string | null;
    projection_delayed: boolean;
  }>;
  generated_at: string;
};

export type SprintCompletionReport = {
  workspace_id: string;
  unit: "tasks";
  generated_at: string;
  points: Array<{
    id: string;
    name: string;
    start_date: string | null;
    end_date: string | null;
    reference_date: string;
    completed: number | null;
    total_scope: number | null;
    completion_rate: number | null;
    history_available: boolean;
    history_available_from: string | null;
    projection_updated_at: string | null;
    projection_delayed: boolean;
  }>;
};

export async function listWorkspaces(username: string): Promise<{ workspaces: Workspace[] }> {
  return request<{ workspaces: Workspace[] }>(`/${username}/api/workspaces`);
}

export async function listSprints(
  username: string,
  workspaceID: string,
): Promise<{ sprints: Sprint[] }> {
  return request<{ sprints: Sprint[] }>(
    `/${username}/api/sprints?workspace_id=${encodeURIComponent(workspaceID)}`,
  );
}

export async function getSprintChart(
  username: string,
  workspaceID: string,
  sprintID: string,
): Promise<SprintChartReport> {
  const params = new URLSearchParams({ workspace_id: workspaceID });
  return request<SprintChartReport>(
    `/${username}/api/insights/sprints/${encodeURIComponent(sprintID)}/chart?${params.toString()}`,
    "insights.sprint_chart.error_load",
  );
}

export async function getInsights(
  username: string,
  workspaceID: string,
  preset: string,
  start = "",
  end = "",
): Promise<InsightsReport> {
  const params = new URLSearchParams({ workspace_id: workspaceID, preset });
  if (preset === "custom") {
    params.set("start", start);
    params.set("end", end);
  }
  return request<InsightsReport>(`/${username}/api/insights?${params.toString()}`);
}

export async function getVelocity(
  username: string,
  workspaceID: string,
): Promise<VelocityReport> {
  const params = new URLSearchParams({ workspace_id: workspaceID });
  return request<VelocityReport>(
    `/${username}/api/insights/velocity?${params.toString()}`,
    "insights.velocity.error_load",
  );
}

export async function getSprintCompletion(
  username: string,
  workspaceID: string,
): Promise<SprintCompletionReport> {
  const params = new URLSearchParams({ workspace_id: workspaceID });
  return request<SprintCompletionReport>(
    `/${username}/api/insights/sprint-completion?${params.toString()}`,
    "insights.completion.error_load",
  );
}
