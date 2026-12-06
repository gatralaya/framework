import type { ArchiveSettings, TaskItem, TaskStatus } from "./types";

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

type TaskResponse = { task: TaskItem };
type TaskListResponse = { tasks: TaskItem[] };
type ArchiveSettingsResponse = { settings: ArchiveSettings };

export async function listTasks(): Promise<TaskListResponse> {
  return request(BASE, { method: "GET" }) as Promise<TaskListResponse>;
}

export async function listArchivedTasks(): Promise<TaskListResponse> {
  return request(`${BASE}/archived`, { method: "GET" }) as Promise<TaskListResponse>;
}

export async function getArchiveSettings(): Promise<ArchiveSettingsResponse> {
  return request(`${BASE}/settings`, { method: "GET" }) as Promise<ArchiveSettingsResponse>;
}

export async function updateArchiveSettings(archiveAfterDays: number): Promise<ArchiveSettingsResponse> {
  return request(`${BASE}/settings`, {
    method: "PATCH",
    body: JSON.stringify({ archive_after_days: archiveAfterDays }),
  }) as Promise<ArchiveSettingsResponse>;
}

export async function archiveTask(id: string): Promise<TaskResponse> {
  return request(`${BASE}/${encodeURIComponent(id)}/archive`, { method: "POST" }) as Promise<TaskResponse>;
}

export async function restoreTask(id: string): Promise<TaskResponse> {
  return request(`${BASE}/${encodeURIComponent(id)}/restore`, { method: "POST" }) as Promise<TaskResponse>;
}

export async function createTask(
  title: string,
  status: TaskStatus = "todo",
  details = "",
): Promise<TaskResponse> {
  return request(BASE, {
    method: "POST",
    body: JSON.stringify({ title, status, details }),
  }) as Promise<TaskResponse>;
}

export async function updateTask(
  id: string,
  body: {
    title?: string;
    details?: string;
    status?: TaskStatus;
    position?: number;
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
