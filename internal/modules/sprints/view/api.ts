import type { Overview, SprintTask, Workspace, WorkspaceMember } from "./types";
import type { TaskGroup } from "../../tasks/view/types";

export type { Sprint, Workspace } from "./types";

async function request(path: string, opts: RequestInit = {}) {
  const res = await fetch(path, {
    ...opts,
    headers: { "Content-Type": "application/json", ...opts.headers },
    credentials: "include",
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || "permintaan gagal");
  return data;
}

export async function listWorkspaces(username: string) {
	return request(`/${username}/api/workspaces`) as Promise<{ workspaces: Workspace[] }>;
}

export async function listOverview(
  username: string,
  workspaceID: string,
): Promise<Overview> {
  return request(
    `/${username}/api/sprints?workspace_id=${encodeURIComponent(workspaceID)}`,
  ) as Promise<Overview>;
}

export async function listWorkspaceMembers(
  username: string,
  workspaceID: string,
): Promise<{ members: WorkspaceMember[] }> {
  return request(
    `/${username}/api/workspaces/${encodeURIComponent(workspaceID)}/members`,
  ) as Promise<{ members: WorkspaceMember[] }>;
}

export async function listTaskGroups(
  username: string,
  workspaceID: string,
): Promise<{ groups: TaskGroup[] }> {
  return request(
    `/${username}/api/tasks/groups?workspace_id=${encodeURIComponent(workspaceID)}`,
  ) as Promise<{ groups: TaskGroup[] }>;
}

export async function createSprint(username: string, workspaceID: string, name: string, startDate: string, endDate: string) {
  return request(`/${username}/api/sprints`, {
    method: "POST",
    body: JSON.stringify({
      workspace_id: workspaceID,
      name,
      start_date: startDate || null,
      end_date: endDate || null,
    }),
  });
}

export async function updateSprint(username: string, workspaceID: string, sprintID: string, name: string, startDate: string, endDate: string) {
  return request(`/${username}/api/sprints/${encodeURIComponent(sprintID)}?workspace_id=${encodeURIComponent(workspaceID)}`, {
    method: "PATCH",
    body: JSON.stringify({
      name,
      start_date: startDate || null,
      end_date: endDate || null,
    }),
  });
}

export async function deleteSprint(username: string, workspaceID: string, sprintID: string) {
  return request(`/${username}/api/sprints/${encodeURIComponent(sprintID)}?workspace_id=${encodeURIComponent(workspaceID)}`, {
    method: "DELETE",
  });
}

export async function assignTask(username: string, workspaceID: string, taskID: string, sprintID: string | null) {
  return request(`/${username}/api/sprints/tasks/${encodeURIComponent(taskID)}`, {
    method: "PATCH",
    body: JSON.stringify({ workspace_id: workspaceID, sprint_id: sprintID }),
  });
}

async function updateTask(
  username: string,
  workspaceID: string,
  taskID: string,
  updates: { assignee_id: string | null },
): Promise<{ task: SprintTask }> {
  return request(`/${username}/api/tasks/${encodeURIComponent(taskID)}`, {
    method: "PATCH",
    body: JSON.stringify({
      workspace_id: workspaceID,
      ...updates,
    }),
  }) as Promise<{ task: SprintTask }>;
}

export async function assignTaskMember(
  username: string,
  workspaceID: string,
  taskID: string,
  assigneeID: string | null,
): Promise<{ task: SprintTask }> {
  return updateTask(username, workspaceID, taskID, {
    assignee_id: assigneeID,
  });
}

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

export async function listSprints(
  username: string,
  workspaceID: string,
): Promise<Overview> {
  return listOverview(username, workspaceID);
}

export async function getSprintChart(
  username: string,
  workspaceID: string,
  sprintID: string,
  start = "",
  end = "",
): Promise<SprintChartReport> {
  const params = new URLSearchParams({ workspace_id: workspaceID });
  if (start) params.set("start", start);
  if (end) params.set("end", end);
  return request(
    `/${username}/api/insights/sprints/${encodeURIComponent(sprintID)}/chart?${params.toString()}`,
  ) as Promise<SprintChartReport>;
}

export type VelocityPoint = {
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
};

export type VelocityReport = {
  workspace_id: string;
  unit: "tasks";
  generated_at: string;
	includes_synthetic_starter_activity: boolean;
  points: VelocityPoint[];
};

export async function getVelocity(
  username: string,
  workspaceID: string,
): Promise<VelocityReport> {
  const params = new URLSearchParams({ workspace_id: workspaceID });
  return request(
    `/${username}/api/insights/velocity?${params.toString()}`,
  ) as Promise<VelocityReport>;
}

export type SprintCompletionPoint = {
  id: string;
  name: string;
  start_date: string | null;
  end_date: string | null;
  reference_date: string;
  completed: number | null;
  total_scope: number | null;
  completion_rate: number | null;
  initial_scope: number | null;
  commitment_reliability: number | null;
  scope_additions: number | null;
  scope_removals: number | null;
  carryover: number | null;
  history_available: boolean;
  history_available_from: string | null;
  projection_updated_at: string | null;
  projection_delayed: boolean;
  metrics_status: string;
  initial_scope_status: string;
  commitment_reliability_status: string;
  scope_additions_status: string;
  scope_removals_status: string;
  carryover_status: string;
};

export type SprintCompletionReport = {
  workspace_id: string;
  unit: "tasks";
  generated_at: string;
  points: SprintCompletionPoint[];
};

export async function getSprintCompletion(
  username: string,
  workspaceID: string,
): Promise<SprintCompletionReport> {
  const params = new URLSearchParams({ workspace_id: workspaceID });
  return request(
    `/${username}/api/insights/sprint-completion?${params.toString()}`,
  ) as Promise<SprintCompletionReport>;
}
