// E2E untuk modul workspaces + tasks.
//
// Menjalankan biner Go sungguhan dengan database SQLite sementara, lalu
// memverifikasi alur HTTP lengkap: login OTP -> workspace CRUD -> undangan &
// keanggotaan -> task CRUD, archive/restore, grup, serta isolasi antar user.
//
// Pakai:  bun run e2e
// Atau:   node scripts/e2e-workspaces-tasks.cjs
// Opsi:   E2E_PORT=3212 bun run e2e
//         GATRA_BIN=/path/ke/gatra bun run e2e   (lewat build Go)

const { spawn, spawnSync } = require("node:child_process");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");

const ROOT = path.join(__dirname, "..");
const PORT = Number(process.env.E2E_PORT || 3212);
const BASE = `http://127.0.0.1:${PORT}`;

let server = null;
let serverOutput = "";
let serverExitCode = null;
let tempDir = null;

function step(message) {
  console.log(`  → ${message}`);
}

function assert(condition, message) {
  if (!condition) throw new Error(message);
}

function remember(chunk) {
  serverOutput += chunk.toString();
  if (serverOutput.length > 20000) serverOutput = serverOutput.slice(-20000);
}

function logs() {
  return serverOutput.trim().split("\n").slice(-40).join("\n");
}

async function waitUp() {
  for (let i = 0; i < 100; i++) {
    if (serverExitCode !== null) {
      throw new Error(`server keluar lebih awal (exit ${serverExitCode}).\n${logs()}`);
    }
    try {
      const response = await fetch(`${BASE}/health`);
      if (response.ok) return;
    } catch {}
    await new Promise((resolve) => setTimeout(resolve, 200));
  }
  throw new Error(`server tidak kunjung up dalam 20 detik.\n${logs()}`);
}

async function call(method, urlPath, options = {}) {
  const headers = {};
  if (options.cookie) headers.cookie = options.cookie;
  if (options.body !== undefined) headers["content-type"] = "application/json";
  const response = await fetch(`${BASE}${urlPath}`, {
    method,
    headers,
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
    redirect: "manual",
  });
  const text = await response.text();
  let json = null;
  if (text) {
    try {
      json = JSON.parse(text);
    } catch {}
  }
  if (options.expected !== undefined && response.status !== options.expected) {
    throw new Error(
      `${method} ${urlPath} → HTTP ${response.status} (harap ${options.expected}); body=${text.slice(0, 500)}`,
    );
  }
  return {
    status: response.status,
    json,
    text,
    setCookie: response.headers.get("set-cookie"),
  };
}

function cookieFrom(result) {
  if (!result.setCookie) return "";
  return result.setCookie.split(";")[0];
}

function scope(email) {
  return `/@${email}`;
}

async function signIn(email) {
  const requested = await call("POST", "/api/auth/otp/request", {
    body: { email },
    expected: 200,
  });
  const code = requested.json && requested.json.dev_code;
  assert(code, `dev_code tidak tersedia untuk ${email}: ${requested.text}`);
  const verified = await call("POST", "/api/auth/otp/verify", {
    body: { email, code },
    expected: 200,
  });
  const cookie = cookieFrom(verified);
  assert(cookie, `cookie sesi tidak dikembalikan untuk ${email}`);
  assert(
    verified.json && verified.json.user && verified.json.user.email === email,
    `respons verify tidak sesuai untuk ${email}: ${verified.text}`,
  );
  return { email, cookie, userID: verified.json.user.id };
}

async function run() {
  tempDir = fs.mkdtempSync(path.join(os.tmpdir(), "gatra-e2e-"));
  const controlDB = path.join(tempDir, "control.db");
  const tenantDir = path.join(tempDir, "tenants");
  fs.mkdirSync(tenantDir, { recursive: true });

  if (process.env.GATRA_BIN) {
    step(`memakai biner ${process.env.GATRA_BIN}`);
  } else {
    step("build biner Go");
    const binary = path.join(tempDir, "gatra");
    const build = spawnSync("go", ["build", "-o", binary, "./cmd/gatra"], {
      cwd: ROOT,
      stdio: "inherit",
    });
    assert(build.status === 0, "go build gagal");
    process.env.GATRA_BIN = binary;
  }

  step(`jalankan server E2E pada port ${PORT}`);
  server = spawn(process.env.GATRA_BIN, [], {
    cwd: ROOT,
    env: {
      ...process.env,
      PORT: String(PORT),
      BASE_URL: BASE,
      DATABASE_URL: controlDB,
      USER_DATABASE_DIR: tenantDir,
      APP_ENV: "development",
      GATRA_DEV: "1",
      MAILER_ENABLED: "false",
      SCHEDULER_ENABLED: "false",
      JOBS_ENABLED: "false",
    },
    stdio: ["ignore", "pipe", "pipe"],
  });
  server.stdout.on("data", remember);
  server.stderr.on("data", remember);
  server.on("exit", (code) => {
    serverExitCode = code;
  });
  await waitUp();

  const stamp = Date.now();
  const ownerEmail = `owner-${stamp}@example.test`;
  const memberEmail = `member-${stamp}@example.test`;
  const ownerScope = scope(ownerEmail);
  const memberScope = scope(memberEmail);

  step("health check & auth guard");
  const health = await call("GET", "/health", { expected: 200 });
  assert(health.json && health.json.status === "ok", `health tidak ok: ${health.text}`);
  await call("GET", `${ownerScope}/api/workspaces`, { expected: 401 });
  await call("GET", `${ownerScope}/api/tasks`, { expected: 401 });

  step("login owner & member lewat OTP mode dev");
  const owner = await signIn(ownerEmail);
  const member = await signIn(memberEmail);
  const me = await call("GET", "/api/auth/me", { cookie: owner.cookie, expected: 200 });
  assert(me.json.user.id === owner.userID, "id user pada /api/auth/me tidak sesuai");

  step("shell halaman SPA workspaces & tasks");
  const tasksShell = await call("GET", `${ownerScope}/tasks?view=board`, {
    cookie: owner.cookie,
    expected: 200,
  });
  assert(tasksShell.text.includes('id="app"'), "shell halaman tasks tidak ditemukan");
  const workspacesShell = await call("GET", `${ownerScope}/workspaces`, {
    cookie: owner.cookie,
    expected: 200,
  });
  assert(workspacesShell.text.includes('id="app"'), "shell halaman workspaces tidak ditemukan");

  // ---------- WORKSPACES ----------
  step("workspaces: personal workspace ter-buat saat signup");
  const initial = await call("GET", `${ownerScope}/api/workspaces`, {
    cookie: owner.cookie,
    expected: 200,
  });
  assert(Array.isArray(initial.json.workspaces), `workspaces bukan array: ${initial.text}`);
  const personal = initial.json.workspaces.find((workspace) => workspace.type === "personal");
  assert(personal && personal.id, "workspace personal tidak ditemukan");
  assert(personal.role === "owner", `role workspace personal = ${personal.role}`);

  step("workspaces: create, get, update");
  const created = await call("POST", `${ownerScope}/api/workspaces`, {
    cookie: owner.cookie,
    body: { name: `Tim E2E ${stamp}` },
    expected: 201,
  });
  const shared = created.json.workspace;
  assert(shared && shared.id && shared.type === "shared", `create workspace gagal: ${created.text}`);
  const detail = await call("GET", `${ownerScope}/api/workspaces/${shared.id}`, {
    cookie: owner.cookie,
    expected: 200,
  });
  assert(detail.json.workspace.name === shared.name, "get workspace nama tidak sesuai");
  const renamed = `Tim E2E Ubah ${stamp}`;
  const updated = await call("PATCH", `${ownerScope}/api/workspaces/${shared.id}`, {
    cookie: owner.cookie,
    body: { name: renamed },
    expected: 200,
  });
  assert(updated.json.workspace.name === renamed, "update workspace gagal");

  step("workspaces: undang & terima anggota");
  const invited = await call("POST", `${ownerScope}/api/workspaces/${shared.id}/invitations`, {
    cookie: owner.cookie,
    body: { email: memberEmail },
    expected: 201,
  });
  const invitation = invited.json.invitation;
  assert(
    invitation && invitation.token && invitation.status === "pending",
    `invite gagal: ${invited.text}`,
  );
  const invitations = await call("GET", `${ownerScope}/api/workspaces/${shared.id}/invitations`, {
    cookie: owner.cookie,
    expected: 200,
  });
  assert(
    invitations.json.invitations.some((item) => item.id === invitation.id),
    "undangan tidak muncul pada daftar",
  );
  const preview = await call(
    "GET",
    `${memberScope}/api/workspace-invitations/${invitation.id}?token=${invitation.token}`,
    { cookie: member.cookie, expected: 200 },
  );
  assert(preview.json.invitation.workspace_id === shared.id, "preview undangan tidak sesuai");
  const accepted = await call(
    "POST",
    `${memberScope}/api/workspace-invitations/${invitation.id}/accept`,
    { cookie: member.cookie, body: { token: invitation.token }, expected: 200 },
  );
  assert(accepted.json.workspace.id === shared.id, "accept undangan gagal");

  step("workspaces: anggota melihat workspace bersama");
  const memberWorkspaces = await call("GET", `${memberScope}/api/workspaces`, {
    cookie: member.cookie,
    expected: 200,
  });
  assert(
    memberWorkspaces.json.workspaces.some((workspace) => workspace.id === shared.id),
    "workspace bersama tidak terlihat oleh anggota",
  );
  const members = await call("GET", `${ownerScope}/api/workspaces/${shared.id}/members`, {
    cookie: owner.cookie,
    expected: 200,
  });
  assert(members.json.members.length === 2, `jumlah anggota = ${members.json.members.length}, ingin 2`);
  assert(members.json.members.some((item) => item.id === member.userID), "member tidak tercatat");

  // ---------- TASKS ----------
  step("tasks: starter tasks & pengaturan arsip");
  const list = await call("GET", `${ownerScope}/api/tasks?workspace_id=${personal.id}`, {
    cookie: owner.cookie,
    expected: 200,
  });
  assert(
    Array.isArray(list.json.tasks) && list.json.tasks.length === 10,
    `starter tasks = ${list.json.tasks && list.json.tasks.length}, ingin 10`,
  );
  assert(
    list.json.tasks.every((item) => item.id && item.title && item.status === "todo"),
    "starter tasks tidak valid",
  );
  assert(Array.isArray(list.json.groups) && list.json.groups.length >= 3, "grup bawaan tidak lengkap");
  assert(list.json.workspace && list.json.workspace.id === personal.id, "workspace respons task tidak sesuai");

  const settings = await call("GET", `${ownerScope}/api/tasks/settings?workspace_id=${personal.id}`, {
    cookie: owner.cookie,
    expected: 200,
  });
  assert(settings.json.settings.archive_after_days === 7, "pengaturan arsip awal bukan 7 hari");
  const changedSettings = await call("PATCH", `${ownerScope}/api/tasks/settings`, {
    cookie: owner.cookie,
    body: { workspace_id: personal.id, archive_after_days: 14 },
    expected: 200,
  });
  assert(changedSettings.json.settings.archive_after_days === 14, "update pengaturan arsip gagal");

  step("tasks: create → update → archive → restore → delete");
  const newTask = await call("POST", `${ownerScope}/api/tasks`, {
    cookie: owner.cookie,
    body: { title: `Task E2E ${stamp}`, details: "dibuat oleh E2E", workspace_id: personal.id },
    expected: 201,
  });
  const task = newTask.json.task;
  assert(task && task.id && task.status === "todo", `create task gagal: ${newTask.text}`);
  const done = await call("PATCH", `${ownerScope}/api/tasks/${task.id}`, {
    cookie: owner.cookie,
    body: { status: "done", workspace_id: personal.id },
    expected: 200,
  });
  assert(done.json.task.status === "done" && done.json.task.completed_at, `update task done gagal: ${done.text}`);
  const archived = await call(
    "POST",
    `${ownerScope}/api/tasks/${task.id}/archive?workspace_id=${personal.id}`,
    { cookie: owner.cookie, expected: 200 },
  );
  assert(archived.json.task.archived_at, "archive task gagal");
  const archivedList = await call(
    "GET",
    `${ownerScope}/api/tasks/archived?workspace_id=${personal.id}`,
    { cookie: owner.cookie, expected: 200 },
  );
  assert(archivedList.json.tasks.some((item) => item.id === task.id), "task tidak muncul pada arsip");
  const restored = await call(
    "POST",
    `${ownerScope}/api/tasks/${task.id}/restore?workspace_id=${personal.id}`,
    { cookie: owner.cookie, expected: 200 },
  );
  assert(!restored.json.task.archived_at, "restore task gagal");
  await call("DELETE", `${ownerScope}/api/tasks/${task.id}?workspace_id=${personal.id}`, {
    cookie: owner.cookie,
    expected: 204,
  });

  step("tasks: grup task");
  const group = await call("POST", `${ownerScope}/api/tasks/groups`, {
    cookie: owner.cookie,
    body: { name: `Grup E2E ${stamp}`, workspace_id: personal.id },
    expected: 201,
  });
  assert(group.json.group && group.json.group.id, `create group gagal: ${group.text}`);
  const groupRenamed = await call(
    "PATCH",
    `${ownerScope}/api/tasks/groups/${group.json.group.id}?workspace_id=${personal.id}`,
    {
      cookie: owner.cookie,
      body: { name: `Grup E2E Ubah ${stamp}` },
      expected: 200,
    },
  );
  assert(groupRenamed.json.group.name === `Grup E2E Ubah ${stamp}`, "update group gagal");
  await call(
    "DELETE",
    `${ownerScope}/api/tasks/groups/${group.json.group.id}?workspace_id=${personal.id}`,
    { cookie: owner.cookie, expected: 204 },
  );

  step("tasks + workspaces: task workspace bersama terlihat anggota");
  const sharedTask = await call("POST", `${ownerScope}/api/tasks`, {
    cookie: owner.cookie,
    body: { title: `Task bareng ${stamp}`, workspace_id: shared.id },
    expected: 201,
  });
  assert(sharedTask.json.task.id, `create task workspace bersama gagal: ${sharedTask.text}`);
  const memberTasks = await call("GET", `${memberScope}/api/tasks?workspace_id=${shared.id}`, {
    cookie: member.cookie,
    expected: 200,
  });
  assert(
    memberTasks.json.tasks.some((item) => item.id === sharedTask.json.task.id),
    "anggota tidak melihat task workspace bersama",
  );
  const forbidden = await call("GET", `${memberScope}/api/tasks?workspace_id=${personal.id}`, {
    cookie: member.cookie,
  });
  assert(
    [403, 404].includes(forbidden.status),
    `anggota mengakses workspace personal: HTTP ${forbidden.status}`,
  );

  step("workspaces: keluarkan anggota & hapus workspace");
  await call("POST", `${ownerScope}/api/workspaces/${shared.id}/members/${member.userID}/remove`, {
    cookie: owner.cookie,
    expected: 204,
  });
  const afterRemoval = await call("GET", `${memberScope}/api/workspaces`, {
    cookie: member.cookie,
    expected: 200,
  });
  assert(
    !afterRemoval.json.workspaces.some((workspace) => workspace.id === shared.id),
    "workspace bersama masih terlihat setelah anggota dikeluarkan",
  );
  await call("DELETE", `${ownerScope}/api/workspaces/${shared.id}`, {
    cookie: owner.cookie,
    expected: 204,
  });
  await call("GET", `${ownerScope}/api/workspaces/${shared.id}`, {
    cookie: owner.cookie,
    expected: 404,
  });

  console.log("E2E WORKSPACES + TASKS OK");
}

(async () => {
  try {
    await run();
  } catch (error) {
    console.error("E2E FAIL:", error.message);
    if (serverOutput) console.error("--- log server ---\n" + logs());
    process.exitCode = 1;
  } finally {
    if (server && serverExitCode === null) server.kill("SIGTERM");
    if (tempDir) {
      try {
        fs.rmSync(tempDir, { recursive: true, force: true });
      } catch {}
    }
  }
})();
