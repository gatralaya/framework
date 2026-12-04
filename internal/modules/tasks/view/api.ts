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

export async function listTasks() {
  return request("/tasks", { method: "GET" });
}

export async function createTask(title: string) {
  return request("/tasks", { method: "POST", body: JSON.stringify({ title }) });
}

export async function updateTask(id: string, body: { title?: string; done?: boolean }) {
  return request(`/tasks/${encodeURIComponent(id)}`, {
    method: "PATCH",
    body: JSON.stringify(body),
  });
}

export async function deleteTask(id: string) {
  return request(`/tasks/${encodeURIComponent(id)}`, { method: "DELETE" });
}
