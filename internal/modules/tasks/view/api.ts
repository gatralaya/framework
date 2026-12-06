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

export async function listTasks() {
  return request(BASE, { method: "GET" });
}

export async function createTask(title: string) {
  return request(BASE, { method: "POST", body: JSON.stringify({ title }) });
}

export async function updateTask(
  id: string,
  body: { title?: string; details?: string; done?: boolean },
) {
  return request(`${BASE}/${encodeURIComponent(id)}`, {
    method: "PATCH",
    body: JSON.stringify(body),
  });
}

export async function deleteTask(id: string) {
  return request(`${BASE}/${encodeURIComponent(id)}`, { method: "DELETE" });
}
