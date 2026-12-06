async function request(path: string, body?: unknown) {
  const res = await fetch(path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || "permintaan gagal");
  return data;
}

const BASE = "/api/auth";

export async function requestOTP(email: string): Promise<{ ok: boolean; dev_code?: string }> {
  return request(`${BASE}/otp/request`, { email });
}

export async function verifyOTP(email: string, code: string) {
  return request(`${BASE}/otp/verify`, { email, code });
}

export async function logout() {
  await request(`${BASE}/logout`);
}

export async function me() {
  const res = await fetch(`${BASE}/me`, { credentials: "include" });
  if (!res.ok) return null;
  return res.json();
}
