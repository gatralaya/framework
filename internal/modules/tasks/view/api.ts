import type {
  ArchiveSettings,
  TaskGroup,
  TaskItem,
  TaskStatus,
  Workspace,
  WorkspaceMember,
} from "./types";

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

const BASE = "/api/tasks";
const WORKSPACES = "/api/workspaces";

type TaskResponse = { task: TaskItem };
type TaskListResponse = {
  tasks: TaskItem[];
  groups?: TaskGroup[];
  workspace?: Workspace;
};
type TaskGroupListResponse = { groups: TaskGroup[] };
type TaskGroupResponse = { group: TaskGroup };
type ArchiveSettingsResponse = { settings: ArchiveSettings };
type WorkspaceListResponse = { workspaces: Workspace[] };
type WorkspaceResponse = { workspace: Workspace };
type WorkspaceMemberListResponse = { members: WorkspaceMember[] };

function scoped(base: string, workspaceID?: string) {
  if (!workspaceID) return base;
  return `${base}?workspace_id=${encodeURIComponent(workspaceID)}`;
}

export async function listTasks(workspaceID?: string): Promise<TaskListResponse> {
  return request(scoped(BASE, workspaceID), { method: "GET" }) as Promise<TaskListResponse>;
}

export async function listTaskGroups(workspaceID?: string): Promise<TaskGroupListResponse> {
  return request(scoped(`${BASE}/groups`, workspaceID), {
    method: "GET",
  }) as Promise<TaskGroupListResponse>;
}

export async function createTaskGroup(
  name: string,
  workspaceID?: string,
): Promise<TaskGroupResponse> {
  return request(`${BASE}/groups`, {
    method: "POST",
    body: JSON.stringify({ name, workspace_id: workspaceID }),
  }) as Promise<TaskGroupResponse>;
}

export async function updateTaskGroup(
  id: string,
  body: { name?: string; position?: number },
  workspaceID?: string,
): Promise<TaskGroupResponse> {
  return request(scoped(`${BASE}/groups/${encodeURIComponent(id)}`, workspaceID), {
    method: "PATCH",
    body: JSON.stringify(body),
  }) as Promise<TaskGroupResponse>;
}

export async function deleteTaskGroup(id: string, workspaceID?: string) {
  return request(scoped(`${BASE}/groups/${encodeURIComponent(id)}`, workspaceID), {
    method: "DELETE",
  });
}

export async function listArchivedTasks(workspaceID?: string): Promise<TaskListResponse> {
  return request(scoped(`${BASE}/archived`, workspaceID), {
    method: "GET",
  }) as Promise<TaskListResponse>;
}

export async function getArchiveSettings(workspaceID?: string): Promise<ArchiveSettingsResponse> {
  return request(scoped(`${BASE}/settings`, workspaceID), {
    method: "GET",
  }) as Promise<ArchiveSettingsResponse>;
}

export async function updateArchiveSettings(
  archiveAfterDays: number,
  workspaceID?: string,
): Promise<ArchiveSettingsResponse> {
  return request(`${BASE}/settings`, {
    method: "PATCH",
    body: JSON.stringify({
      archive_after_days: archiveAfterDays,
      workspace_id: workspaceID,
    }),
  }) as Promise<ArchiveSettingsResponse>;
}

export async function archiveTask(id: string): Promise<TaskResponse> {
  return request(`${BASE}/${encodeURIComponent(id)}/archive`, {
    method: "POST",
  }) as Promise<TaskResponse>;
}

export async function restoreTask(id: string): Promise<TaskResponse> {
  return request(`${BASE}/${encodeURIComponent(id)}/restore`, {
    method: "POST",
  }) as Promise<TaskResponse>;
}

export async function createTask(
  title: string,
  status: TaskStatus = "todo",
  details = "",
  workspaceID?: string,
  assigneeID?: string | null,
): Promise<TaskResponse> {
  return request(BASE, {
    method: "POST",
    body: JSON.stringify({
      title,
      status,
      details,
      workspace_id: workspaceID,
      ...(assigneeID === undefined ? {} : { assignee_id: assigneeID }),
    }),
  }) as Promise<TaskResponse>;
}

export async function updateTask(
  id: string,
  body: {
    title?: string;
    details?: string;
    status?: TaskStatus;
    position?: number;
    workspace_id?: string;
    assignee_id?: string | null;
  },
): Promise<TaskResponse> {
  return request(`${BASE}/${encodeURIComponent(id)}`, {
    method: "PATCH",
    body: JSON.stringify(body),
  }) as Promise<TaskResponse>;
}

export async function deleteTask(id: string) {
  return request(`${BASE}/${encodeURIComponent(id)}`, { method: "DELETE" });
}

export async function listWorkspaces(): Promise<WorkspaceListResponse> {
  return request(WORKSPACES, { method: "GET" }) as Promise<WorkspaceListResponse>;
}

export async function createWorkspace(name: string): Promise<WorkspaceResponse> {
  return request(WORKSPACES, {
    method: "POST",
    body: JSON.stringify({ name }),
  }) as Promise<WorkspaceResponse>;
}

export async function listWorkspaceMembers(
  workspaceID: string,
): Promise<WorkspaceMemberListResponse> {
  return request(`${WORKSPACES}/${encodeURIComponent(workspaceID)}/members`, {
    method: "GET",
  }) as Promise<WorkspaceMemberListResponse>;
}
