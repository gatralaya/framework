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

export type AuthUser = {
  id: string;
  email: string;
};

function isAuthUser(value: unknown): value is AuthUser {
  return (
    typeof value === "object" &&
    value !== null &&
    "id" in value &&
    typeof value.id === "string" &&
    "email" in value &&
    typeof value.email === "string"
  );
}

function isMeResponse(value: unknown): value is { user: AuthUser } {
  return (
    typeof value === "object" &&
    value !== null &&
    "user" in value &&
    isAuthUser(value.user)
  );
}

export async function requestOTP(email: string): Promise<{ ok: boolean; dev_code?: string }> {
  return request(`${BASE}/otp/request`, { email });
}

export async function verifyOTP(email: string, code: string) {
  return request(`${BASE}/otp/verify`, { email, code });
}

export async function logout() {
  await request(`${BASE}/logout`);
}

export async function me(): Promise<{ user: AuthUser } | null> {
  const res = await fetch(`${BASE}/me`, { credentials: "include" });
  if (res.status === 401) return null;
  if (!res.ok) throw new Error(`gagal memverifikasi sesi (${res.status})`);
  const data: unknown = await res.json();
  if (!isMeResponse(data)) {
    throw new Error("respons pengguna tidak valid");
  }
  return data;
}
