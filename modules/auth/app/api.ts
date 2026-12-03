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

export async function register(email: string, password: string) {
  return request("/auth/register", { email, password });
}

export async function login(email: string, password: string) {
  return request("/auth/login", { email, password });
}

export async function logout() {
  await request("/auth/logout", null);
}

export async function me() {
  const res = await fetch("/auth/me", { credentials: "include" });
  if (!res.ok) return null;
  return res.json();
}
