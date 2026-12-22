// E2E: user baru -> starter tasks ter-inject -> arsip kosong bukan error.
// Pakai: bun run build && go build -o /tmp/gatra-e2e ./cmd/gatra && node scripts/e2e-tasks-archive.cjs
const { spawn } = require("node:child_process");
const fs = require("node:fs");

const PORT = 3211;
const BASE = `http://127.0.0.1:${PORT}`;

async function waitUp() {
  for (let i = 0; i < 50; i++) {
    try {
      const res = await fetch(`${BASE}/health`);
      if (res.ok) return;
    } catch {}
    await new Promise((r) => setTimeout(r, 200));
  }
  throw new Error("server tidak kunjung up");
}

function cookieFrom(setCookie) {
  if (!setCookie) return "";
  return setCookie.split(";")[0];
}

(async () => {
  const db = "/tmp/gatra-e2e-archive.db";
  try { fs.unlinkSync(db); } catch {}
  const server = spawn("/tmp/gatra-e2e", [], {
    env: { ...process.env, PORT: String(PORT), DATABASE_URL: db, APP_ENV: "development", GATRA_DEV: "1" },
    stdio: "inherit",
  });
  try {
    await waitUp();

    const email = `new-${Date.now()}@example.com`;
    const username = email.split("@")[0];
    const phone = `62${String(Date.now()).slice(-10)}`;
    // 1) daftar (setup) -> kirim OTP WhatsApp (mock di mode dev)
    let res = await fetch(`${BASE}/api/auth/setup`, {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ username, phone, email }),
    });
    const otp = await res.json();
    if (!res.ok || !otp.dev_code) throw new Error("setup gagal: " + JSON.stringify(otp));

    // 2) verify OTP (buat user baru + session)
    res = await fetch(`${BASE}/api/auth/otp/verify`, {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ username, code: otp.dev_code }),
    });
    const verified = await res.json();
    const cookie = cookieFrom(res.headers.get("set-cookie"));
    if (!res.ok || !verified.user?.id || !cookie) {
      throw new Error("verify gagal: " + JSON.stringify(verified));
    }

    const auth = { cookie, "content-type": "application/json" };

    // 3) tasks harus ter-inject untuk user baru
    res = await fetch(`${BASE}/api/tasks`, { headers: auth });
    const tasks = await res.json();
    if (!res.ok) throw new Error("list tasks gagal: " + JSON.stringify(tasks));
    if (!Array.isArray(tasks.tasks) || tasks.tasks.length !== 10) {
      throw new Error("starter tasks tidak ter-inject: " + JSON.stringify(tasks.tasks?.length));
    }
    const bad = tasks.tasks.find((t) => !t.id || !t.title || t.status !== "todo");
    if (bad) throw new Error("data task tidak valid: " + JSON.stringify(bad));

    // 4) arsip kosong harus sukses (bukan error)
    const ws = tasks.workspace?.id || "";
    res = await fetch(`${BASE}/api/tasks/archived?workspace_id=${encodeURIComponent(ws)}`, { headers: auth });
    const archived = await res.json();
    if (!res.ok) throw new Error("list archived gagal: " + JSON.stringify(archived));
    if (!Array.isArray(archived.tasks) || archived.tasks.length !== 0) {
      throw new Error("arsip harus kosong untuk user baru: " + JSON.stringify(archived));
    }

    // 5) settings arsip harus tersedia
    res = await fetch(`${BASE}/api/tasks/settings?workspace_id=${encodeURIComponent(ws)}`, { headers: auth });
    const settings = await res.json();
    if (!res.ok || !settings.settings || settings.settings.archive_after_days < 1) {
      throw new Error("settings arsip gagal: " + JSON.stringify(settings));
    }

    console.log("E2E TASKS ARCHIVE OK");
  } finally {
    server.kill();
  }
})().catch((err) => {
  console.error("E2E FAIL:", err.message);
  process.exit(1);
});
