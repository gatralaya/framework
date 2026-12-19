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
    initial_scope?: number | null;
    commitment_reliability?: number | null;
    scope_additions?: number | null;
    scope_removals?: number | null;
    carryover?: number | null;
    history_available: boolean;
    history_available_from: string | null;
    projection_updated_at: string | null;
    projection_delayed: boolean;
    metrics_status?: string;
    initial_scope_status?: string;
    commitment_reliability_status?: string;
    scope_additions_status?: string;
    scope_removals_status?: string;
    carryover_status?: string;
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

export type FlowBucket = {
  period_start: string;
  period_end: string;
  created_count: number;
  resolved_count: number;
};

export type FlowSummary = {
  total_created: number;
  total_resolved: number;
  net_backlog_change: number;
  average_weekly_throughput: number;
};

export type FlowReport = {
  workspace_id: string;
  weeks: number;
  buckets: FlowBucket[];
  summary: FlowSummary;
  includes_synthetic_starter_activity: boolean;
  generated_at: string;
};

export async function getFlow(
  username: string,
  workspaceID: string,
  weeks = 8,
): Promise<FlowReport> {
  const params = new URLSearchParams({
    workspace_id: workspaceID,
    weeks: String(weeks),
  });
  return request<FlowReport>(
    `/${username}/api/insights/flow?${params.toString()}`,
    "insights.error_load",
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

export type LeadTimeSummary = {
  sample_count: number;
  median_seconds: number | null;
  p85_seconds: number | null;
};

export type OnTimeDeliverySummary = {
  eligible_count: number;
  on_time_count: number;
  late_count: number;
  on_time_rate_pct: number | null;
};

export type WorkloadRow = {
  assignee_id: string;
  assignee_label: string;
  active_count: number;
  overdue_count: number;
  completed_in_period_count: number;
};

export type DeliveryWorkloadReport = {
  workspace_id: string;
  start: string;
  end: string;
  lead_time: LeadTimeSummary;
  on_time_delivery: OnTimeDeliverySummary;
  workload: WorkloadRow[];
  includes_synthetic_starter_activity: boolean;
  generated_at: string;
};

export async function getDeliveryWorkload(
  username: string,
  workspaceID: string,
  start = "",
  end = "",
): Promise<DeliveryWorkloadReport> {
  const params = new URLSearchParams({ workspace_id: workspaceID });
  if (start) params.set("start", start);
  if (end) params.set("end", end);
  return request<DeliveryWorkloadReport>(
    `/${username}/api/insights/delivery-workload?${params.toString()}`,
    "insights.error_load",
  );
}

export type StaleTaskItem = {
  task_id: string;
  title: string;
  status: string;
  assignee_label: string;
  age_seconds: number;
  updated_at: string;
};

export type AgingWIPReport = {
  workspace_id: string;
  stale_days: number;
  active_wip_count: number;
  median_age_seconds: number | null;
  max_age_seconds: number | null;
  stale_count: number;
  stale_rate_pct: number | null;
  includes_synthetic_starter_activity: boolean;
  stale_tasks: StaleTaskItem[];
};

export async function getAgingWIP(
  username: string,
  workspaceID: string,
  staleDays = 7,
): Promise<AgingWIPReport> {
  const params = new URLSearchParams({
    workspace_id: workspaceID,
    stale_days: String(staleDays),
  });
  return request<AgingWIPReport>(
    `/${username}/api/insights/aging-wip?${params.toString()}`,
    "insights.error_load",
  );
}
