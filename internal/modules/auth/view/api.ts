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

// Poll status job sampai selesai (done) atau gagal (dead).
async function pollJob(jobId: string): Promise<Record<string, unknown>> {
  const deadline = Date.now() + 30000;
  while (Date.now() < deadline) {
    const res = await fetch(`/api/jobs/${encodeURIComponent(jobId)}`, {
      credentials: "include",
    });
    if (!res.ok) throw new Error("permintaan gagal");
    const data = (await res.json().catch(() => ({}))) as Record<string, unknown>;
    if (data.status === "done") return data;
    if (data.status === "dead") {
      const result =
        typeof data.result === "object" && data.result !== null
          ? (data.result as Record<string, unknown>)
          : {};
      const retryAfter = result.retry_after;
      if (typeof retryAfter === "number" && retryAfter > 0) {
        const err = new Error(t("err.otp_too_frequent"));
        (err as any).retryAfter = retryAfter;
        throw err;
      }
      throw new Error(
        typeof data.last_error === "string" ? data.last_error : "job gagal",
      );
    }
    await new Promise((r) => setTimeout(r, 200));
  }
  throw new Error("timeout menunggu job");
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

export async function requestOTP(req: OTPRequest): Promise<{ ok: boolean; dev_code?: string; retry_after?: number }> {
  const data = await request(`${BASE}/otp/request`, req);
  const payload =
    typeof data === "object" && data !== null
      ? (data as Record<string, unknown>)
      : {};
  if (typeof payload.job_id === "string") {
    const job = await pollJob(payload.job_id);
    const result =
      typeof job.result === "object" && job.result !== null
        ? (job.result as Record<string, unknown>)
        : {};
    const retryAfter =
      typeof result.retry_after === "number" ? result.retry_after : 0;
    if (retryAfter > 0) {
      const err = new Error(t("err.otp_too_frequent"));
      (err as any).retryAfter = retryAfter;
      throw err;
    }
    const devCode =
      typeof result.dev_code === "string" ? result.dev_code : undefined;
    return { ok: true, dev_code: devCode };
  }
  return data as { ok: boolean; dev_code?: string };
}

export async function verifyOTP(req: OTPVerifyRequest) {
  const data = await request(`${BASE}/otp/verify`, req);
  const payload =
    typeof data === "object" && data !== null
      ? (data as Record<string, unknown>)
      : {};
  if (typeof payload.job_id === "string") {
    await pollJob(payload.job_id);
    const fin = await request(`${BASE}/provision/finalize`, {
      job_id: payload.job_id,
    });
    return fin;
  }
  return data;
}

export async function setup(req: {
  username: string;
  phone: string;
  email?: string;
}): Promise<{ ok: boolean; dev_code?: string }> {
  const data = await request(`${BASE}/setup`, req);
  const payload =
    typeof data === "object" && data !== null
      ? (data as Record<string, unknown>)
      : {};
  if (typeof payload.job_id === "string") {
    const job = await pollJob(payload.job_id);
    const result =
      typeof job.result === "object" && job.result !== null
        ? (job.result as Record<string, unknown>)
        : {};
    const retryAfter =
      typeof result.retry_after === "number" ? result.retry_after : 0;
    if (retryAfter > 0) {
      const err = new Error(t("err.otp_too_frequent"));
      (err as any).retryAfter = retryAfter;
      throw err;
    }
    const devCode =
      typeof result.dev_code === "string" ? result.dev_code : undefined;
    return { ok: true, dev_code: devCode };
  }
  return data as { ok: boolean; dev_code?: string };
}

export async function logout() {
  await request(`${BASE}/logout`);
}

export async function updateDisplayName(displayName: string) {
  const data = await request(`${BASE}/display-name`, { display_name: displayName });
  const payload =
    typeof data === "object" && data !== null
      ? (data as Record<string, unknown>)
      : {};
  if (typeof payload.job_id === "string") {
    await pollJob(payload.job_id);
  }
  return data;
}

export async function updateSettings(req: {
  username?: string;
  phone?: string;
  email?: string;
  display_name?: string;
}) {
  const data = await request(`${BASE}/settings`, req);
  const payload =
    typeof data === "object" && data !== null
      ? (data as Record<string, unknown>)
      : {};
  const ids: string[] = [];
  if (typeof payload.job_id === "string") ids.push(payload.job_id);
  if (Array.isArray(payload.job_ids)) {
    for (const v of payload.job_ids) {
      if (typeof v === "string") ids.push(v);
    }
  }
  for (const id of ids) {
    await pollJob(id);
  }
  return data;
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
