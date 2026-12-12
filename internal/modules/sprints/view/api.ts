import type { Overview, SprintTask, WorkspaceMember } from "./types";
import type { TaskGroup } from "../../tasks/view/types";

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
  return request(`/${username}/api/workspaces`) as Promise<{ workspaces: { id: string; name: string; type: string; role: string }[] }>;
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
