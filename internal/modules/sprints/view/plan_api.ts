import type { Overview, Sprint, SprintTask, Workspace } from "./plan_types";
import { t } from "../../app/view/i18n";

async function request(path: string, opts: RequestInit = {}) {
  const res = await fetch(path, {
    ...opts,
    headers: { "Content-Type": "application/json", ...opts.headers },
    credentials: "include",
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || t("plan.error_load"));
  return data;
}

export async function listWorkspaces(
  username: string,
): Promise<{ workspaces: Workspace[] }> {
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

export async function updateTaskSchedule(
  username: string,
  workspaceID: string,
  taskID: string,
  startedAt: string,
  dueDate: string,
): Promise<{ task: SprintTask }> {
  return request(`/${username}/api/tasks/${encodeURIComponent(taskID)}`, {
    method: "PATCH",
    body: JSON.stringify({
      workspace_id: workspaceID,
      started_at: startedAt,
      due_date: dueDate,
    }),
  }) as Promise<{ task: SprintTask }>;
}

export async function updateSprintSchedule(
  username: string,
  workspaceID: string,
  sprintID: string,
  startDate: string,
  endDate: string,
): Promise<{ sprint: Sprint }> {
  return request(
    `/${username}/api/sprints/${encodeURIComponent(sprintID)}?workspace_id=${encodeURIComponent(workspaceID)}`,
    {
      method: "PATCH",
      body: JSON.stringify({
        start_date: startDate,
        end_date: endDate,
      }),
    },
  ) as Promise<{ sprint: Sprint }>;
}

export async function assignTask(
  username: string,
  workspaceID: string,
  taskID: string,
  sprintID: string | null,
): Promise<{ task: SprintTask }> {
  return request(
    `/${username}/api/sprints/tasks/${encodeURIComponent(taskID)}`,
    {
      method: "PATCH",
      body: JSON.stringify({ workspace_id: workspaceID, sprint_id: sprintID }),
    },
  ) as Promise<{ task: SprintTask }>;
}
