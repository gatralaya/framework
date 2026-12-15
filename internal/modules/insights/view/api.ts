async function request<T>(path: string): Promise<T> {
  const res = await fetch(path, { credentials: "include" });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || "Request failed");
  return data as T;
}

export type Workspace = {
  id: string;
  name: string;
  type: "personal" | "shared";
  role: "owner" | "member";
};

export type InsightsReport = {
  snapshot: {
    active_total: number;
    unassigned_total: number;
    overdue_total: number;
    status_counts: Record<string, number>;
  };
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

export async function listWorkspaces(username: string): Promise<{ workspaces: Workspace[] }> {
  return request<{ workspaces: Workspace[] }>(`/${username}/api/workspaces`);
}

export async function listTaskGroups(username: string, workspaceID: string) {
  return request<{ groups: Array<{ id: string; name: string }> }>(
    `/${username}/api/tasks/groups?workspace_id=${encodeURIComponent(workspaceID)}`,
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
