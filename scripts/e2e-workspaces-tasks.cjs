// E2E untuk modul workspaces + tasks.
//
// Menjalankan biner Go sungguhan dengan database SQLite sementara, lalu
// memverifikasi alur HTTP lengkap: login OTP -> workspace CRUD -> undangan &
// keanggotaan -> task CRUD, archive/restore, grup, sprint, serta isolasi antar user.
//
// Pakai:  bun run e2e
// Atau:   node scripts/e2e-workspaces-tasks.cjs
// Opsi:   E2E_PORT=3212 bun run e2e
//         GATRA_BIN=/path/ke/gatra bun run e2e   (lewat build Go)

const { spawn, spawnSync } = require("node:child_process");
const fs = require("node:fs");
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
  if (options.body !== undefined) {
    headers["content-type"] = options.contentType || "application/json";
  }
  const response = await fetch(`${BASE}${urlPath}`, {
    method,
    headers,
    body:
      options.body === undefined
        ? undefined
        : options.rawBody
          ? options.body
          : JSON.stringify(options.body),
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

async function waitForJSON(method, urlPath, cookie, predicate, label, timeoutMs = 30000) {
  const deadline = Date.now() + timeoutMs;
  let latest = null;
  while (Date.now() < deadline) {
    latest = await call(method, urlPath, { cookie });
    if (latest.status === 200 && predicate(latest.json)) return latest;
    await new Promise((resolve) => setTimeout(resolve, 500));
  }
  throw new Error(`${label} tidak catch up sebelum timeout: ${latest?.text ?? "no response"}`);
}

async function uploadAttachment(ownerNamespace, workspaceID, attachmentID, filename, content, options = {}) {
  const boundary = `----gatra-e2e-${Date.now()}-${attachmentID}`;
  const body = Buffer.concat([
    Buffer.from(
      `--${boundary}\r\n` +
        `Content-Disposition: form-data; name="file"; filename="${filename}"\r\n` +
        "Content-Type: application/octet-stream\r\n\r\n",
    ),
    Buffer.from(content),
    Buffer.from(`\r\n--${boundary}--\r\n`),
  ]);
  const path =
    `/${encodeURIComponent(ownerNamespace)}/api/tasks/attachments/` +
    `${encodeURIComponent(workspaceID)}/${encodeURIComponent(attachmentID)}/` +
    encodeURIComponent(filename);
  return call("POST", path, {
    ...options,
    body,
    rawBody: true,
    contentType: `multipart/form-data; boundary=${boundary}`,
  });
}

function cookieFrom(result) {
  if (!result.setCookie) return "";
  return result.setCookie.split(";")[0];
}

function scope(email) {
  return `/@${email}`;
}

function hasPrivateModule(name) {
  return fs.existsSync(path.join(ROOT, "internal", "private", name, "module.go"));
}

async function signIn(email) {
  const username = email.split("@")[0].toLowerCase();
  const digest = [...email].reduce((hash, char) => (hash * 31 + char.charCodeAt(0)) >>> 0, 7);
  const phone = `62${String(digest).padStart(10, "0").slice(0, 10)}`;
  const requested = await call("POST", "/api/auth/setup", {
    body: { username, phone, email },
    expected: 200,
  });
  const code = requested.json && requested.json.dev_code;
  assert(code, `dev_code tidak tersedia untuk ${email}: ${requested.text}`);
  const verified = await call("POST", "/api/auth/otp/verify", {
    body: { username, code },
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
  tempDir = fs.mkdtempSync(path.join(ROOT, ".e2e-workspaces-tasks-"));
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
      SCHEDULER_ENABLED: "true",
      JOBS_ENABLED: "true",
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
  const hasUsageModule = hasPrivateModule("usage");
  const hasAdminModule = hasPrivateModule("admin");

  step("health check & auth guard");
  const health = await call("GET", "/health", { expected: 200 });
  assert(health.json && health.json.status === "ok", `health tidak ok: ${health.text}`);
  await call("GET", `${ownerScope}/api/workspaces`, { expected: 401 });
  await call("GET", `${ownerScope}/api/tasks`, { expected: 401 });
  await call("GET", `/${ownerEmail}/api/tasks/attachments/invalid/invalid/file.txt`, {
    expected: 401,
  });

  step("login owner & member lewat OTP mode dev");
  const owner = await signIn(ownerEmail);
  const member = await signIn(memberEmail);
  const me = await call("GET", "/api/auth/me", { cookie: owner.cookie, expected: 200 });
  assert(me.json.user.id === owner.userID, "id user pada /api/auth/me tidak sesuai");

  step("home feed memilih landing publik atau feed privat dan memakai queue global");
  const publicHome = await call("GET", "/", { expected: 200 });
  assert(publicHome.text.includes("landing.hero.title_1") === false && publicHome.text.includes("Gatra"), "landing publik tidak tampil untuk anonim");
  const privateHome = await call("GET", "/", { cookie: owner.cookie, expected: 200 });
  assert(privateHome.text.includes("/api/feed") && privateHome.text.includes("feed-form"), "feed privat tidak tampil di / untuk pengguna login");
  await call("GET", "/api/feed", { expected: 401 });
  await call("POST", "/api/feed", {
    cookie: owner.cookie,
    body: { text: "   \n  " },
    expected: 400,
  });
  const createdPost = await call("POST", "/api/feed", {
    cookie: owner.cookie,
    body: { text: `Need a business partner ${stamp}` },
    expected: 201,
  });
  assert(createdPost.json.id && createdPost.json.author_id === owner.userID, `post tidak diterima: ${createdPost.text}`);
  const globalFeed = await waitForJSON("GET", "/api/feed", member.cookie,
    (data) => data && data.posts && data.posts.some((post) => post.id === createdPost.json.id),
    "post feed global");
  assert(globalFeed.json.posts.some((post) => post.author === owner.email), "identitas penulis tidak tampil pada feed global");
  await call("PATCH", `/api/feed/${encodeURIComponent(createdPost.json.id)}`, {
    cookie: member.cookie,
    body: { text: "unauthorized edit" },
    expected: 403,
  });
  await call("PATCH", `/api/feed/${encodeURIComponent(createdPost.json.id)}`, {
    cookie: owner.cookie,
    body: { text: `Updated business need ${stamp}` },
    expected: 200,
  });
  await waitForJSON("GET", "/api/feed", member.cookie,
    (data) => data && data.posts && data.posts.some((post) => post.id === createdPost.json.id && post.text === `Updated business need ${stamp}`),
    "perubahan post feed");
  await call("DELETE", `/api/feed/${encodeURIComponent(createdPost.json.id)}`, {
    cookie: member.cookie,
    expected: 403,
  });
  await call("DELETE", `/api/feed/${encodeURIComponent(createdPost.json.id)}`, {
    cookie: owner.cookie,
    expected: 200,
  });
  const deletedFeed = await waitForJSON("GET", "/api/feed", member.cookie,
    (data) => data && data.posts && !data.posts.some((post) => post.id === createdPost.json.id),
    "penghapusan post feed");
  assert(deletedFeed.json.posts.every((post) => post.id !== createdPost.json.id), "post terhapus masih tampil");

  step("signup seed: optional billing modules and private-page access");
  if (hasUsageModule) {
    const ownerUsage = await call("GET", `${ownerScope}/api/usage`, {
      cookie: owner.cookie,
      expected: 200,
    });
    const memberUsage = await call("GET", `${memberScope}/api/usage`, {
      cookie: member.cookie,
      expected: 200,
    });
    for (const [label, usage] of [["owner", ownerUsage], ["member", memberUsage]]) {
      assert(
        usage.json.balance.remaining_tokens === 100000 &&
          usage.json.balance.total_granted === 100000 &&
          usage.json.balance.total_charged === 0,
        `${label} signup changed the real initial grant or balance: ${usage.text}`,
      );
      assert(
        Array.isArray(usage.json.workspaces) &&
          usage.json.workspaces.length === 4 &&
          usage.json.workspaces[0].total_requests === 0 &&
          usage.json.workspaces[0].total_tokens === 0 &&
          !Object.hasOwn(usage.json, "sample"),
        `${label} sample usage leaked into billing API data: ${usage.text}`,
      );
    }
  } else {
    const ownerUsage = await call("GET", `${ownerScope}/api/usage`, {
      cookie: owner.cookie,
    });
    assert(
      ownerUsage.status === 404,
      `Usage API should be absent without its private module, got HTTP ${ownerUsage.status}`,
    );
    const ownerUsagePage = await call("GET", `${ownerScope}/usage`, {
      cookie: owner.cookie,
    });
    assert(
      ownerUsagePage.status === 404,
      `Usage page should be absent without its private module, got HTTP ${ownerUsagePage.status}`,
    );
  }

  if (hasAdminModule) {
    const ownerVisibility = await call("GET", `${ownerScope}/api/admin/visibility`, {
      cookie: owner.cookie,
    });
    assert(ownerVisibility.status === 403, `ordinary account Admin visibility status=${ownerVisibility.status}`);
    const ownerAdminAPI = await call("GET", "/api/admin/billing/initial-grant", {
      cookie: owner.cookie,
    });
    assert(ownerAdminAPI.status === 403, `ordinary account read Admin config: HTTP ${ownerAdminAPI.status}`);
    const ownerAdminPage = await call("GET", "/admin/billing", { cookie: owner.cookie });
    assert(
      ownerAdminPage.status === 403 && !ownerAdminPage.text.includes("/static/js/entry.js"),
      `ordinary account received Admin page: HTTP ${ownerAdminPage.status}`,
    );
  } else {
    const ownerVisibility = await call("GET", `${ownerScope}/api/admin/visibility`, {
      cookie: owner.cookie,
    });
    assert(
      ownerVisibility.status === 404,
      `Admin visibility should be absent without its private module, got HTTP ${ownerVisibility.status}`,
    );
    const ownerAdminAPI = await call("GET", "/api/admin/billing/initial-grant", {
      cookie: owner.cookie,
    });
    assert(
      ownerAdminAPI.status === 404,
      `Admin billing API should be absent without its private module, got HTTP ${ownerAdminAPI.status}`,
    );
    const ownerAdminPage = await call("GET", "/admin/billing", { cookie: owner.cookie });
    assert(
      ownerAdminPage.status === 404,
      `Admin billing page should be absent without its private module, got HTTP ${ownerAdminPage.status}`,
    );
  }

  const ownerLocalePages = [
    "/workspaces",
    "/tasks?view=board",
    "/tasks?view=list",
    "/tasks?view=archive",
    "/sprints",
    "/sprints/plan",
    "/insights",
    "/insights/velocity",
    "/insights/sprints/burndown",
  ];
  if (hasUsageModule) ownerLocalePages.push("/usage");
  for (const lang of ["id", "en"]) {
    const cookie = `${owner.cookie}; gatra_lang=${lang}`;
    for (const page of ownerLocalePages) {
      const response = await call("GET", `${ownerScope}${page}`, { cookie, expected: 200 });
      assert(
        response.text.includes('id="app"') && response.text.includes(`"lang":"${lang}"`),
        `private page ${page} did not bootstrap locale ${lang}`,
      );
    }
  }

  const initial = await call("GET", `${ownerScope}/api/workspaces`, {
    cookie: owner.cookie,
    expected: 200,
  });
  const memberInitial = await call("GET", `${memberScope}/api/workspaces`, {
    cookie: member.cookie,
    expected: 200,
  });
  const personal = initial.json.workspaces.find((workspace) => workspace.type === "personal");
  const memberPersonal = memberInitial.json.workspaces.find((workspace) => workspace.type === "personal");
  assert(personal && personal.id && memberPersonal && memberPersonal.id, "signup personal workspaces missing");
  assert(personal.id !== memberPersonal.id, "two signup tenants share a personal workspace ID");
  assert(personal.role === "owner" && memberPersonal.role === "owner", "signup personal workspace role is not owner");

  const ownerSeededTasks = await call("GET", `${ownerScope}/api/tasks?workspace_id=${personal.id}`, {
    cookie: owner.cookie,
    expected: 200,
  });
  const memberSeededTasks = await call("GET", `${memberScope}/api/tasks?workspace_id=${memberPersonal.id}`, {
    cookie: member.cookie,
    expected: 200,
  });
  const ownerArchived = await call("GET", `${ownerScope}/api/tasks/archived?workspace_id=${personal.id}`, {
    cookie: owner.cookie,
    expected: 200,
  });
  const statusCounts = (tasks) =>
    tasks.reduce((counts, task) => {
      counts[task.status] = (counts[task.status] || 0) + 1;
      return counts;
    }, {});
  const seededCounts = statusCounts(ownerSeededTasks.json.tasks);
  assert(
    ownerSeededTasks.json.tasks.length === 20 &&
      seededCounts.todo === 14 &&
      seededCounts.in_progress === 4 &&
      seededCounts.done === 2 &&
      ownerArchived.json.tasks.length === 3,
    `signup seed baseline mismatch: active=${JSON.stringify(seededCounts)} archived=${ownerArchived.text}`,
  );
  assert(
    memberSeededTasks.json.tasks.length === 20 &&
      memberSeededTasks.json.tasks.every((task) => task.workspace_id === memberPersonal.id),
    `second tenant seed is incomplete or cross-scoped: ${memberSeededTasks.text}`,
  );
  assert(
    ownerSeededTasks.json.tasks.every((task) => task.workspace_id === personal.id),
    `owner seed contains a task from another workspace: ${ownerSeededTasks.text}`,
  );

  const ownerSprints = await call("GET", `${ownerScope}/api/sprints?workspace_id=${personal.id}`, {
    cookie: owner.cookie,
    expected: 200,
  });
  const memberSprints = await call("GET", `${memberScope}/api/sprints?workspace_id=${memberPersonal.id}`, {
    cookie: member.cookie,
    expected: 200,
  });
  assert(
    ownerSprints.json.sprints.length === 5 &&
      memberSprints.json.sprints.length === 5 &&
      ownerSprints.json.sprints.every((sprint) => sprint.workspace_id === personal.id) &&
      memberSprints.json.sprints.every((sprint) => sprint.workspace_id === memberPersonal.id),
    "signup sprint records are missing or cross-tenant",
  );

  const wrongTenantTask = await call("GET", `${memberScope}/api/tasks?workspace_id=${personal.id}`, {
    cookie: member.cookie,
  });
  assert(
    wrongTenantTask.status === 403 || wrongTenantTask.status === 404,
    `second tenant accessed first tenant tasks: HTTP ${wrongTenantTask.status}`,
  );

  step("signup seed: projection catch-up and synthetic-data disclosure");
  const caughtUpOwnerInsights = await waitForJSON(
    "GET",
    `${ownerScope}/api/insights?workspace_id=${personal.id}`,
    owner.cookie,
    (report) =>
      report?.history_available &&
      report.includes_synthetic_starter_activity &&
      report.throughput > 0 &&
      report.cycle_task_count > 0,
    "owner Insights projection",
  );
  const memberInsights = await waitForJSON(
    "GET",
    `${memberScope}/api/insights?workspace_id=${memberPersonal.id}`,
    member.cookie,
    (report) =>
      report?.history_available &&
      report.includes_synthetic_starter_activity &&
      report.throughput > 0,
    "second tenant Insights projection",
  );
  assert(caughtUpOwnerInsights.json.period.preset === "7d", "default seeded Insights period is not 7d");
  assert(memberInsights.json.throughput > 0, "second tenant seeded Insights has no activity");

  const excludedInsights = await call(
    "GET",
    `${ownerScope}/api/insights?workspace_id=${personal.id}&preset=custom&start=2000-01-01&end=2000-01-02`,
    { cookie: owner.cookie, expected: 200 },
  );
  assert(
    excludedInsights.json.includes_synthetic_starter_activity === false,
    `report outside seeded history disclosed synthetic activity: ${excludedInsights.text}`,
  );
  const wrongTenantReport = await call(
    "GET",
    `${memberScope}/api/insights?workspace_id=${personal.id}`,
    { cookie: member.cookie },
  );
  assert(
    wrongTenantReport.status === 403 || wrongTenantReport.status === 404,
    `second tenant accessed first tenant report: HTTP ${wrongTenantReport.status}`,
  );

  const today = new Date().toISOString().slice(0, 10);
  const currentSprint = ownerSprints.json.sprints.find(
    (sprint) => sprint.start_date && sprint.end_date && sprint.start_date <= today && sprint.end_date >= today,
  );
  const futureSprint = ownerSprints.json.sprints.find((sprint) => sprint.start_date && sprint.start_date > today);
  assert(currentSprint && futureSprint, "signup seed must include current and future sprints");
  const seedChartStartDate = new Date(Date.parse(`${today}T00:00:00Z`) - 7 * 24 * 60 * 60 * 1000)
    .toISOString()
    .slice(0, 10);
  const completedChart = await waitForJSON(
    "GET",
    `${ownerScope}/api/insights/sprints/${currentSprint.id}/chart?workspace_id=${personal.id}` +
      `&start_date=${seedChartStartDate}&end_date=${today}`,
    owner.cookie,
    (report) =>
      report?.history_available &&
      report.includes_synthetic_starter_activity &&
      Array.isArray(report.points) &&
      report.points.some((point) => point.remaining !== null || point.completed !== null),
    "completed sprint chart projection",
  );
  assert(
    completedChart.json.sprint.id === currentSprint.id,
    `current chart returned a different sprint: ${completedChart.text}`,
  );
  const completedSeedSprints = ownerSprints.json.sprints.filter(
    (sprint) => sprint.end_date && sprint.end_date < today,
  );
  assert(completedSeedSprints.length === 2, `signup seed should include two completed sprints: ${ownerSprints.text}`);
  for (const sprint of completedSeedSprints) {
    const report = await waitForJSON(
      "GET",
      `${ownerScope}/api/insights/sprints/${sprint.id}/chart?workspace_id=${personal.id}`,
      owner.cookie,
      (value) =>
        value?.history_available &&
        value.includes_synthetic_starter_activity &&
        value.points?.some((point) => point.completed > 0),
      `completed seed sprint ${sprint.name} history`,
    );
    assert(report.json.sprint.id === sprint.id, `chart returned the wrong sprint: ${report.text}`);
  }
  const futureChart = await call(
    "GET",
    `${ownerScope}/api/insights/sprints/${futureSprint.id}/chart?workspace_id=${personal.id}`,
    { cookie: owner.cookie, expected: 200 },
  );
  const futureChartUnavailable =
    futureChart.json.history_available === false &&
      futureChart.json.points.every(
        (point) => point.remaining === null && point.completed === null && point.total_scope === null,
      );
  const velocity = await waitForJSON(
    "GET",
    `${ownerScope}/api/insights/velocity?workspace_id=${personal.id}`,
    owner.cookie,
    (report) =>
      report.points?.some(
        (point) =>
          point.sprint.end_date &&
          point.sprint.end_date < today &&
          point.history_available &&
          point.velocity !== null,
      ),
    "seeded velocity projection",
  );
  assert(
    typeof velocity.json.includes_synthetic_starter_activity === "boolean",
    `velocity response omitted synthetic-activity provenance: ${velocity.text}`,
  );
  const completedVelocityPoints = velocity.json.points.filter(
    (point) =>
      point.sprint.end_date &&
      point.sprint.end_date < today &&
      point.history_available &&
      point.velocity > 0,
  );
  assert(
    completedVelocityPoints.length === 2,
    `both completed seed sprints should have projected velocity: ${velocity.text}`,
  );
  assert(
    velocity.json.points.some((point) => point.sprint.id === futureSprint.id && point.velocity === null),
    `future sprint velocity should be unavailable: ${velocity.text}`,
  );
  const sprintCompletion = await waitForJSON(
    "GET",
    `${ownerScope}/api/insights/sprint-completion?workspace_id=${personal.id}`,
    owner.cookie,
    (report) =>
      report?.workspace_id === personal.id &&
      report.unit === "tasks" &&
      Array.isArray(report.points) &&
      report.points.some((point) => point.end_date && point.end_date < today && point.history_available),
    "sprint completion projection",
  );
  assert(
    sprintCompletion.json.points.length === ownerSprints.json.sprints.length,
    `sprint completion omitted workspace sprints: ${sprintCompletion.text}`,
  );
  for (const point of sprintCompletion.json.points) {
    if (point.history_available && point.total_scope > 0) {
      assert(
        point.completion_rate === (point.completed / point.total_scope) * 100,
        `sprint completion rate does not match its aggregates: ${JSON.stringify(point)}`,
      );
    } else {
      assert(
        point.completion_rate === null,
        `unavailable or empty sprint should not have a completion rate: ${JSON.stringify(point)}`,
      );
    }
  }
  assert(
    sprintCompletion.json.points.some(
      (point) =>
        point.id === futureSprint.id &&
        point.reference_date > today &&
        point.completed === null &&
        point.total_scope === null &&
        point.completion_rate === null,
    ),
    `future sprint completion should be unavailable: ${sprintCompletion.text}`,
  );
  const wrongTenantCompletion = await call(
    "GET",
    `${memberScope}/api/insights/sprint-completion?workspace_id=${personal.id}`,
    { cookie: member.cookie },
  );
  assert(
    wrongTenantCompletion.status === 403 || wrongTenantCompletion.status === 404,
    `second tenant accessed first tenant sprint completion: HTTP ${wrongTenantCompletion.status}`,
  );

  step("shell halaman SPA workspaces, tasks, sprints & plan");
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
  const sprintsShell = await call("GET", `${ownerScope}/sprints`, {
    cookie: owner.cookie,
    expected: 200,
  });
  assert(sprintsShell.text.includes('id="app"'), "shell halaman sprints tidak ditemukan");
  const planShell = await call("GET", `${ownerScope}/sprints/plan`, {
    cookie: owner.cookie,
    expected: 200,
  });
  assert(planShell.text.includes('id="app"'), "shell halaman plan tidak ditemukan");
  const legacyPlan = await call("GET", `${ownerScope}/plan`, {
    cookie: owner.cookie,
    expected: 301,
  });
  assert(
    legacyPlan.text.includes(`${ownerScope}/sprints/plan`),
    "route lama Plan tidak mengalihkan ke halaman Plan di Sprints",
  );
  const insightsShell = await call("GET", `${ownerScope}/insights`, {
    cookie: owner.cookie,
    expected: 200,
  });
  assert(insightsShell.text.includes('id="app"'), "shell halaman insights tidak ditemukan");

  // ---------- WORKSPACES ----------
  step("workspaces: personal workspace ter-buat saat signup");

  step("workspaces: create, get, update");
  const created = await call("POST", `${ownerScope}/api/workspaces`, {
    cookie: owner.cookie,
    body: { name: `Tim E2E ${stamp}` },
    expected: 201,
  });
  const shared = created.json.workspace;
  assert(shared && shared.id && shared.type === "shared", `create workspace gagal: ${created.text}`);
  step("insights: snapshot terotorisasi dan validasi periode");
  await call("GET", `${ownerScope}/api/insights?workspace_id=${shared.id}`, {
    cookie: owner.cookie,
    expected: 200,
  });
  const insightsReport = await call("GET", `${ownerScope}/api/insights?workspace_id=${shared.id}&preset=7d`, {
    cookie: owner.cookie,
    expected: 200,
  });
  assert(insightsReport.json.snapshot && Array.isArray(Object.entries(insightsReport.json.snapshot.status_counts)),
    `snapshot insights bukan respons yang diharapkan: ${insightsReport.text}`);
  assert(typeof insightsReport.json.throughput === "number",
    `throughput insights bukan angka: ${insightsReport.text}`);
  const dailyThroughput = insightsReport.json.throughput_by_day;
  assert(Array.isArray(dailyThroughput), `seri throughput harian tidak ditemukan: ${insightsReport.text}`);
  assert(insightsReport.json.history_available === false && dailyThroughput.length === 0,
    `riwayat baru seharusnya menghasilkan seri kosong: ${insightsReport.text}`);
  assert(insightsReport.json.throughput === 0,
    `throughput tanpa riwayat seharusnya nol: ${insightsReport.text}`);
  assert(insightsReport.json.includes_synthetic_starter_activity === false,
    `workspace bersama baru tidak boleh menandai data contoh: ${insightsReport.text}`);
  const starterInsights = await call("GET", `${ownerScope}/api/insights?workspace_id=${personal.id}&preset=7d`, {
    cookie: owner.cookie,
    expected: 200,
  });
  assert(typeof starterInsights.json.includes_synthetic_starter_activity === "boolean",
    `respons laporan starter harus menyertakan cakupan data contoh: ${starterInsights.text}`);
  const excludedStarterInsights = await call(
    "GET",
    `${ownerScope}/api/insights?workspace_id=${personal.id}&preset=custom&start=2000-01-01&end=2000-01-02`,
    { cookie: owner.cookie, expected: 200 },
  );
  assert(excludedStarterInsights.json.includes_synthetic_starter_activity === false,
    `periode yang tidak mencakup starter tidak boleh menandai data contoh: ${excludedStarterInsights.text}`);
  await call("GET", `${ownerScope}/api/insights?workspace_id=${shared.id}&preset=custom&start=2024-01-01&end=2026-01-02`, {
    cookie: owner.cookie,
    expected: 400,
  });
  await call("GET", `${ownerScope}/api/insights?workspace_id=${shared.id}&preset=custom&start=2026-12-14&end=2026-12-01`, {
    cookie: owner.cookie,
    expected: 400,
  });
  await call("GET", `${memberScope}/api/insights?workspace_id=${personal.id}&preset=7d`, {
    cookie: member.cookie,
  });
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

  step("attachments: upload/download owner namespace, size, dan isolasi workspace");
  const attachmentID = `attachment-${stamp}`;
  const attachmentFilename = "report final.txt";
  const attachmentContent = `attachment-${stamp}`;
  const uploaded = await uploadAttachment(
    ownerEmail,
    shared.id,
    attachmentID,
    attachmentFilename,
    attachmentContent,
    { cookie: member.cookie, expected: 201 },
  );
  assert(
    uploaded.json.attachment &&
      uploaded.json.attachment.id === attachmentID &&
      uploaded.json.attachment.workspace_id === shared.id &&
      uploaded.json.attachment.url.includes("report%20final.txt"),
    `upload attachment gagal: ${uploaded.text}`,
  );
  const attachmentPath =
    `/${encodeURIComponent(ownerEmail)}/api/tasks/attachments/` +
    `${encodeURIComponent(shared.id)}/${encodeURIComponent(attachmentID)}/` +
    encodeURIComponent(attachmentFilename);
  const downloaded = await call("GET", attachmentPath, {
    cookie: member.cookie,
    expected: 200,
  });
  assert(downloaded.text === attachmentContent, `download attachment salah: ${downloaded.text}`);
  await call("GET", `${memberScope}/api/tasks/attachments/${shared.id}/${attachmentID}/${encodeURIComponent(attachmentFilename)}`, {
    cookie: member.cookie,
    expected: 404,
  });
  await call("GET", `${ownerScope}/api/tasks/attachments/${personal.id}/${attachmentID}/${encodeURIComponent(attachmentFilename)}`, {
    cookie: member.cookie,
    expected: 404,
  });
  await uploadAttachment(
    ownerEmail,
    personal.id,
    `cross-workspace-${stamp}`,
    "cross-workspace.txt",
    "not allowed",
    { cookie: member.cookie, expected: 404 },
  );
  await uploadAttachment(
    ownerEmail,
    shared.id,
    `oversized-${stamp}`,
    "oversized.bin",
    Buffer.alloc(10 * 1024 * 1024 + 1, "x"),
    { cookie: member.cookie, expected: 413 },
  );

  // ---------- TASKS ----------
  step("tasks: starter tasks & pengaturan arsip");
  const list = await call("GET", `${ownerScope}/api/tasks?workspace_id=${personal.id}`, {
    cookie: owner.cookie,
    expected: 200,
  });
  assert(
    Array.isArray(list.json.tasks) && list.json.tasks.length === 20,
    `starter tasks = ${list.json.tasks && list.json.tasks.length}, ingin 20`,
  );
  assert(list.json.tasks.every((item) => item.id && item.title), "starter tasks tidak valid");
  const starterAssigned = list.json.tasks.filter((item) => item.sprint_id).length;
  const starterBacklogTasks = list.json.tasks.filter((item) => !item.sprint_id);
  const starterBacklog = starterBacklogTasks.length;
  const knownSeedSprintIDs = new Set(ownerSprints.json.sprints.map((sprint) => sprint.id));
  assert(
    starterAssigned === 19 &&
      starterBacklog === 1 &&
      starterBacklogTasks[0].status === "todo" &&
      list.json.tasks.every((item) => !item.sprint_id || knownSeedSprintIDs.has(item.sprint_id)),
    `starter tasks have invalid sprint associations: ${starterAssigned} assigned, ${starterBacklog} backlog`,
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

  step("tasks: status no-sprint diblokir sampai task masuk sprint");
  await call("PATCH", `${ownerScope}/api/tasks/${task.id}`, {
    cookie: owner.cookie,
    body: { status: "done", workspace_id: personal.id },
    expected: 400,
  });

  step("sprints: create, assign, move, archive/restore, dan delete");
  const sprintA = await call("POST", `${ownerScope}/api/sprints`, {
    cookie: owner.cookie,
    body: { workspace_id: personal.id, name: `Sprint A ${stamp}`, start_date: "2026-01-10", end_date: "2026-01-20" },
    expected: 201,
  });
  assert(sprintA.json.sprint && sprintA.json.sprint.id, `create sprint gagal: ${sprintA.text}`);
  const sprintB = await call("POST", `${ownerScope}/api/sprints`, {
    cookie: owner.cookie,
    body: { workspace_id: personal.id, name: `Sprint B ${stamp}` },
    expected: 201,
  });
  assert(sprintB.json.sprint && sprintB.json.sprint.id, `create sprint kedua gagal: ${sprintB.text}`);
  const assigned = await call("PATCH", `${ownerScope}/api/sprints/tasks/${task.id}`, {
    cookie: owner.cookie,
    body: { workspace_id: personal.id, sprint_id: sprintA.json.sprint.id },
    expected: 200,
  });
  assert(assigned.json.task.sprint_id === sprintA.json.sprint.id, `assign sprint gagal: ${assigned.text}`);
  const moved = await call("PATCH", `${ownerScope}/api/sprints/tasks/${task.id}`, {
    cookie: owner.cookie,
    body: { workspace_id: personal.id, sprint_id: sprintB.json.sprint.id },
    expected: 200,
  });
  assert(moved.json.task.sprint_id === sprintB.json.sprint.id, `move sprint gagal: ${moved.text}`);
  const sprintOverview = await call("GET", `${ownerScope}/api/sprints?workspace_id=${personal.id}`, {
    cookie: owner.cookie,
    expected: 200,
  });
  assert(
    sprintOverview.json.tasks.some((item) => item.id === task.id && item.sprint_id === sprintB.json.sprint.id),
    `overview sprint tidak memuat task yang dipindahkan: ${sprintOverview.text.slice(0, 500)}`,
  );
  const sprintTaskCount = sprintOverview.json.tasks.filter((item) => item.id === task.id).length;
  assert(sprintTaskCount === 1, `task muncul ganda setelah update/assignment: count=${sprintTaskCount}`);
  const renamedSprint = await call(
    "PATCH",
    `${ownerScope}/api/sprints/${sprintB.json.sprint.id}?workspace_id=${personal.id}`,
    {
      cookie: owner.cookie,
      body: { name: `Sprint B Ubah ${stamp}` },
      expected: 200,
    },
  );
  assert(renamedSprint.json.sprint.name === `Sprint B Ubah ${stamp}`, `ubah sprint gagal: ${renamedSprint.text}`);
  const afterRename = await call("GET", `${ownerScope}/api/sprints?workspace_id=${personal.id}`, {
    cookie: owner.cookie,
    expected: 200,
  });
  const renamedTaskCount = afterRename.json.tasks.filter((item) => item.id === task.id).length;
  assert(renamedTaskCount === 1, `task menjadi ganda setelah menyimpan sprint: count=${renamedTaskCount}`);

  step("task comments: root, balasan, izin workspace, edit, dan arsip");
  const rootCommentResult = await call(
    "POST",
    `${ownerScope}/api/tasks/${task.id}/comments`,
    {
      cookie: owner.cookie,
      body: { workspace_id: personal.id, body: `Root komentar ${stamp}` },
      expected: 201,
    },
  );
  const rootComment = rootCommentResult.json.comment;
  assert(rootComment && rootComment.id, `create root comment gagal: ${rootCommentResult.text}`);
  const replyResult = await call(
    "POST",
    `${ownerScope}/api/tasks/${task.id}/comments`,
    {
      cookie: owner.cookie,
      body: {
        workspace_id: personal.id,
        body: `Balasan komentar ${stamp}`,
        parent_comment_id: rootComment.id,
        reply_to_comment_id: rootComment.id,
      },
      expected: 201,
    },
  );
  const reply = replyResult.json.comment;
  assert(reply && reply.parent_comment_id === rootComment.id, `create reply gagal: ${replyResult.text}`);
  const commentList = await call(
    "GET",
    `${ownerScope}/api/tasks/${task.id}/comments?workspace_id=${personal.id}`,
    { cookie: owner.cookie, expected: 200 },
  );
  const listedRoot = commentList.json.comments && commentList.json.comments[0];
  assert(
    listedRoot && listedRoot.id === rootComment.id && listedRoot.reply_count === 1 &&
      listedRoot.replies && listedRoot.replies[0].id === reply.id,
    `list thread komentar tidak sesuai: ${commentList.text}`,
  );
  const blockedRootDelete = await call(
    "DELETE",
    `${ownerScope}/api/tasks/${task.id}/comments/${rootComment.id}?workspace_id=${personal.id}`,
    { cookie: owner.cookie, expected: 409 },
  );
  assert(blockedRootDelete.json.error, `root berbalasan tidak ditolak: ${blockedRootDelete.text}`);
  const memberCommentRead = await call(
    "GET",
    `${memberScope}/api/tasks/${task.id}/comments?workspace_id=${personal.id}`,
    { cookie: member.cookie },
  );
  assert(
    memberCommentRead.status === 403 || memberCommentRead.status === 404,
    `non-member bisa membaca komentar: HTTP ${memberCommentRead.status}`,
  );
  const updatedRoot = await call(
    "PATCH",
    `${ownerScope}/api/tasks/${task.id}/comments/${rootComment.id}`,
    {
      cookie: owner.cookie,
      body: { workspace_id: personal.id, body: `Komentar diubah ${stamp}` },
      expected: 200,
    },
  );
  assert(
    updatedRoot.json.comment.body === `Komentar diubah ${stamp}` &&
      updatedRoot.json.comment.edited_at && updatedRoot.json.comment.commented_at === rootComment.commented_at,
    `edit komentar tidak sesuai: ${updatedRoot.text}`,
  );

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
  const archivedComments = await call(
    "GET",
    `${ownerScope}/api/tasks/${task.id}/comments?workspace_id=${personal.id}`,
    { cookie: owner.cookie, expected: 200 },
  );
  assert(
    archivedComments.json.comments.some((item) => item.id === rootComment.id),
    `komentar task terarsip tidak dapat dibaca: ${archivedComments.text}`,
  );
  const archivedCommentCreate = await call(
    "POST",
    `${ownerScope}/api/tasks/${task.id}/comments`,
    {
      cookie: owner.cookie,
      body: { workspace_id: personal.id, body: "Komentar pada task arsip" },
    },
  );
  assert(
    archivedCommentCreate.status === 409,
    `komentar baru pada task arsip tidak ditolak: HTTP ${archivedCommentCreate.status}`,
  );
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
  const restoredOverview = await call("GET", `${ownerScope}/api/sprints?workspace_id=${personal.id}`, {
    cookie: owner.cookie,
    expected: 200,
  });
  assert(
    restoredOverview.json.tasks.some((item) => item.id === task.id && item.sprint_id === sprintB.json.sprint.id),
    `asosiasi sprint hilang setelah archive/restore: ${restoredOverview.text.slice(0, 500)}`,
  );
  await call("DELETE", `${ownerScope}/api/sprints/${sprintB.json.sprint.id}?workspace_id=${personal.id}`, {
    cookie: owner.cookie,
    expected: 200,
  });
  const backlogOverview = await call("GET", `${ownerScope}/api/sprints?workspace_id=${personal.id}`, {
    cookie: owner.cookie,
    expected: 200,
  });
  assert(
    backlogOverview.json.tasks.some((item) => item.id === task.id && !item.sprint_id),
    `delete sprint tidak mengembalikan task ke backlog: ${backlogOverview.text.slice(0, 500)}`,
  );
  await call("DELETE", `${ownerScope}/api/tasks/${task.id}?workspace_id=${personal.id}`, {
    cookie: owner.cookie,
    expected: 204,
  });
  await call(
    "GET",
    `${ownerScope}/api/tasks/${task.id}/comments?workspace_id=${personal.id}`,
    { cookie: owner.cookie, expected: 404 },
  );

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

  // ---------- SUBTASKS ----------
  step("subtasks: create, relasi, validasi, lifecycle, dan hapus");
  const parentTask = await call("POST", `${ownerScope}/api/tasks`, {
    cookie: owner.cookie,
    body: { title: `Parent subtask E2E ${stamp}`, workspace_id: personal.id },
    expected: 201,
  });
  assert(parentTask.json.task.id, `create parent gagal: ${parentTask.text}`);
  const parentID = parentTask.json.task.id;

  const subtask = await call("POST", `${ownerScope}/api/tasks`, {
    cookie: owner.cookie,
    body: {
      title: `Subtask E2E ${stamp}`,
      workspace_id: personal.id,
      parent_task_id: parentID,
      status: "in_progress",
      assignee_id: owner.userID,
    },
    expected: 201,
  });
  const child = subtask.json.task;
  assert(
    child.id && child.parent_task_id === parentID && child.parent &&
      child.parent.id === parentID && child.parent.title === parentTask.json.task.title,
    `create subtask/relasi gagal: ${subtask.text}`,
  );
  assert(child.status === "todo", `status awal subtask bukan todo: ${child.status}`);
  assert(child.assignee && child.assignee.id === owner.userID, `assignee subtask tidak tersimpan: ${subtask.text}`);

  step("subtask comments: create, list, and cleanup");
  const subtaskComment = await call(
    "POST",
    `${ownerScope}/api/tasks/${child.id}/comments`,
    {
      cookie: owner.cookie,
      body: { workspace_id: personal.id, body: `Komentar subtask ${stamp}` },
      expected: 201,
    },
  );
  assert(subtaskComment.json.comment && subtaskComment.json.comment.id,
    `create komentar subtask gagal: ${subtaskComment.text}`);
  const subtaskCommentList = await call(
    "GET",
    `${ownerScope}/api/tasks/${child.id}/comments?workspace_id=${personal.id}`,
    { cookie: owner.cookie, expected: 200 },
  );
  assert(
    subtaskCommentList.json.comments.some((item) => item.id === subtaskComment.json.comment.id),
    `komentar subtask tidak muncul: ${subtaskCommentList.text}`,
  );

  const tasksWithSubtask = await call(
    "GET",
    `${ownerScope}/api/tasks?workspace_id=${personal.id}`,
    { cookie: owner.cookie, expected: 200 },
  );
  const listedChild = tasksWithSubtask.json.tasks.find((item) => item.id === child.id);
  assert(
    listedChild && listedChild.parent_task_id === parentID &&
      listedChild.parent && listedChild.parent.title === parentTask.json.task.title,
    `list tidak memuat relasi/metadata subtask: ${tasksWithSubtask.text.slice(0, 500)}`,
  );

  const nested = await call("POST", `${ownerScope}/api/tasks`, {
    cookie: owner.cookie,
    body: {
      title: `Nested E2E ${stamp}`,
      workspace_id: personal.id,
      parent_task_id: child.id,
    },
    expected: 400,
  });
  assert(nested.json && typeof nested.json.error === "string" && nested.json.error.length > 0,
    `nested subtask tidak ditolak eksplisit: ${nested.text}`);

  const crossWorkspace = await call("POST", `${ownerScope}/api/tasks`, {
    cookie: owner.cookie,
    body: {
      title: `Cross workspace E2E ${stamp}`,
      workspace_id: shared.id,
      parent_task_id: parentID,
    },
    expected: 400,
  });
  assert(crossWorkspace.json && typeof crossWorkspace.json.error === "string",
    `parent lintas workspace tidak ditolak eksplisit: ${crossWorkspace.text}`);

  const patchedChild = await call("PATCH", `${ownerScope}/api/tasks/${child.id}`, {
    cookie: owner.cookie,
    body: { parent_task_id: "", title: `Subtask E2E Ubah ${stamp}`, workspace_id: personal.id },
    expected: 200,
  });
  assert(
    patchedChild.json.task.parent_task_id === parentID &&
      patchedChild.json.task.title === `Subtask E2E Ubah ${stamp}`,
    `PATCH mengubah relasi subtask: ${patchedChild.text}`,
  );

  const blockedDelete = await call(
    "DELETE",
    `${ownerScope}/api/tasks/${parentID}?workspace_id=${personal.id}`,
    { cookie: owner.cookie, expected: 409 },
  );
  assert(blockedDelete.json && typeof blockedDelete.json.error === "string",
    `hapus parent beranak tidak ditolak eksplisit: ${blockedDelete.text}`);

  const assignedChild = await call("PATCH", `${ownerScope}/api/sprints/tasks/${child.id}`, {
    cookie: owner.cookie,
    body: { workspace_id: personal.id, sprint_id: sprintA.json.sprint.id },
    expected: 200,
  });
  assert(
    assignedChild.json.task.sprint_id === sprintA.json.sprint.id,
    `assign subtask ke sprint gagal: ${assignedChild.text}`,
  );
  const childDone = await call("PATCH", `${ownerScope}/api/tasks/${child.id}`, {
    cookie: owner.cookie,
    body: { status: "done", workspace_id: personal.id },
    expected: 200,
  });
  assert(childDone.json.task.status === "done", `update subtask done gagal: ${childDone.text}`);
  const childArchived = await call(
    "POST",
    `${ownerScope}/api/tasks/${child.id}/archive?workspace_id=${personal.id}`,
    { cookie: owner.cookie, expected: 200 },
  );
  assert(
    childArchived.json.task.archived_at && childArchived.json.task.parent_task_id === parentID,
    `arsip subtask merusak relasi: ${childArchived.text}`,
  );
  const archivedSubtasks = await call(
    "GET",
    `${ownerScope}/api/tasks/archived?workspace_id=${personal.id}`,
    { cookie: owner.cookie, expected: 200 },
  );
  const archivedChild = archivedSubtasks.json.tasks.find((item) => item.id === child.id);
  assert(
    archivedChild && archivedChild.parent && archivedChild.parent.id === parentID,
    `subtask terarsip kehilangan metadata parent: ${archivedSubtasks.text.slice(0, 500)}`,
  );

  await call(
    "POST",
    `${ownerScope}/api/tasks/${child.id}/restore?workspace_id=${personal.id}`,
    { cookie: owner.cookie, expected: 200 },
  );
  await call("DELETE", `${ownerScope}/api/tasks/${child.id}?workspace_id=${personal.id}`, {
    cookie: owner.cookie,
    expected: 204,
  });
  await call(
    "GET",
    `${ownerScope}/api/tasks/${child.id}/comments?workspace_id=${personal.id}`,
    { cookie: owner.cookie, expected: 404 },
  );
  await call("DELETE", `${ownerScope}/api/tasks/${parentID}?workspace_id=${personal.id}`, {
    cookie: owner.cookie,
    expected: 204,
  });

  step("tasks + workspaces: task workspace bersama terlihat anggota");
  const sharedTask = await call("POST", `${ownerScope}/api/tasks`, {
    cookie: owner.cookie,
    body: { title: `Task bareng ${stamp}`, workspace_id: shared.id },
    expected: 201,
  });
  assert(sharedTask.json.task.id, `create task workspace bersama gagal: ${sharedTask.text}`);
  const chartStartDate = new Date().toISOString().slice(0, 10);
  const chartEndDate = new Date(
    Date.parse(`${chartStartDate}T00:00:00Z`) + 24 * 60 * 60 * 1000,
  )
    .toISOString()
    .slice(0, 10);
  const sharedSprint = await call("POST", `${ownerScope}/api/sprints`, {
    cookie: owner.cookie,
    body: {
      workspace_id: shared.id,
      name: `Sprint bareng ${stamp}`,
      start_date: chartStartDate,
      end_date: chartEndDate,
    },
    expected: 201,
  });
  assert(sharedSprint.json.sprint && sharedSprint.json.sprint.id, `create sprint bersama gagal: ${sharedSprint.text}`);
  const memberAssignment = await call("PATCH", `${memberScope}/api/sprints/tasks/${sharedTask.json.task.id}`, {
    cookie: member.cookie,
    body: { workspace_id: shared.id, sprint_id: sharedSprint.json.sprint.id },
    expected: 200,
  });
  assert(
    memberAssignment.json.task.sprint_id === sharedSprint.json.sprint.id,
    `anggota tidak dapat assign sprint: ${memberAssignment.text}`,
  );
  step("insights: sprint chart mengizinkan anggota, menolak akses tanpa sesi/lintas workspace");
  const chartPath =
    `${memberScope}/api/insights/sprints/${sharedSprint.json.sprint.id}/chart` +
    `?workspace_id=${shared.id}`;
  const unauthorizedChart = await call("GET", chartPath, { expected: 401 });
  assert(
    typeof unauthorizedChart.json?.error === "string" &&
      !Array.isArray(unauthorizedChart.json?.points),
    `respons tanpa sesi membocorkan chart atau bukan JSON error: ${unauthorizedChart.text}`,
  );
  const sprintChart = await call("GET", chartPath, {
    cookie: member.cookie,
    expected: 200,
  });
  assert(
    sprintChart.json.sprint?.id === sharedSprint.json.sprint.id &&
      sprintChart.json.sprint?.name === sharedSprint.json.sprint.name,
    `sprint chart tidak memuat sprint terpilih: ${sprintChart.text}`,
  );
  assert(
    sprintChart.json.unit === "tasks" &&
      sprintChart.json.period?.start === `${chartStartDate}T00:00:00Z` &&
      sprintChart.json.period?.end === `${chartEndDate}T23:59:59Z`,
    `periode/satuan sprint chart tidak sesuai: ${sprintChart.text}`,
  );
  assert(
    Array.isArray(sprintChart.json.points) &&
      sprintChart.json.points.length === 2 &&
      sprintChart.json.points[0].bucket_date === chartStartDate &&
      sprintChart.json.points[1].bucket_date === chartEndDate,
    `sprint chart tidak mengembalikan titik harian lengkap: ${sprintChart.text}`,
  );
  assert(
    sprintChart.json.history_available === false &&
      sprintChart.json.points.every(
        (point) =>
          point.remaining === null &&
          point.completed === null &&
          point.total_scope === null,
      ),
    `histori chart yang belum diproyeksikan harus unavailable, bukan nol: ${sprintChart.text}`,
  );
  const crossWorkspaceChart = await call(
    "GET",
    `${memberScope}/api/insights/sprints/${sprintA.json.sprint.id}/chart?workspace_id=${personal.id}`,
    { cookie: member.cookie },
  );
  assert(
    [403, 404].includes(crossWorkspaceChart.status) &&
      typeof crossWorkspaceChart.json?.error === "string" &&
      !Array.isArray(crossWorkspaceChart.json?.points),
    `anggota membaca chart lintas workspace: HTTP ${crossWorkspaceChart.status}`,
  );
  await call("PATCH", `${memberScope}/api/sprints/tasks/${sharedTask.json.task.id}`, {
    cookie: member.cookie,
    body: { workspace_id: personal.id, sprint_id: sharedSprint.json.sprint.id },
    expected: 404,
  });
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

  assert(
    futureChartUnavailable,
    `future sprint chart fabricated values: ${futureChart.text}`,
  );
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
