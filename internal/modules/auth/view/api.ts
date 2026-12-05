async function request(path: string, body: any) {
  const res = await fetch(path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: body ? JSON.stringify(body) : undefined,
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || "permintaan gagal");
  return data;
}

const BASE = "/api/auth";

export async function register(email: string, password: string) {
  return request(`${BASE}/register`, { email, password });
}

export async function login(email: string, password: string) {
  return request(`${BASE}/login`, { email, password });
}

export async function logout() {
  await request(`${BASE}/logout`, null);
}

export async function me() {
  const res = await fetch(`${BASE}/me`, { credentials: "include" });
  if (!res.ok) return null;
  return res.json();
}
