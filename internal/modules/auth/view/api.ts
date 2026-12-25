import { t } from "../../app/view/i18n";

async function request(path: string, body?: unknown) {
  const res = await fetch(path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const payload =
      typeof data === "object" && data !== null
        ? (data as Record<string, unknown>)
        : {};
    if (payload.code === "CAPACITY_FULL") {
      throw new Error(t("err.capacity_full"));
    }
    throw new Error(
      typeof payload.error === "string" ? payload.error : "permintaan gagal",
    );
  }
  return data;
}

const BASE = "/api/auth";

export type AuthUser = {
  id: string;
  email: string;
  username?: string;
  contact_email?: string;
  display_name?: string;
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

export type OTPRequest = {
  email?: string;
  phone?: string;
  username?: string;
};

export type OTPVerifyRequest = {
  email?: string;
  phone?: string;
  username?: string;
  code: string;
};

export async function requestOTP(req: OTPRequest): Promise<{ ok: boolean; dev_code?: string }> {
  return request(`${BASE}/otp/request`, req);
}

export async function verifyOTP(req: OTPVerifyRequest) {
  return request(`${BASE}/otp/verify`, req);
}

export async function setup(req: {
  username: string;
  phone: string;
  email?: string;
}): Promise<{ ok: boolean; dev_code?: string }> {
  return request(`${BASE}/setup`, req);
}

export async function logout() {
  await request(`${BASE}/logout`);
}

export async function updateDisplayName(displayName: string) {
  return request(`${BASE}/display-name`, { display_name: displayName });
}

export async function updateSettings(req: {
  username?: string;
  phone?: string;
  email?: string;
  display_name?: string;
}) {
  return request(`${BASE}/settings`, req);
}

// Aliases for compatibility.
export async function updateAccount(req: {
  username?: string;
  phone?: string;
  email?: string;
  display_name?: string;
}) {
  return updateSettings(req);
}
export async function updateProfile(req: {
  username?: string;
  phone?: string;
  email?: string;
  display_name?: string;
}) {
  return updateSettings(req);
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
