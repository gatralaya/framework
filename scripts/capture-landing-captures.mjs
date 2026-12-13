// Re-capture preview images used on the Gatra landing page.
import { spawnSync } from "node:child_process";
import { mkdirSync } from "node:fs";
import { resolve } from "node:path";
import { chromium } from "playwright";

const root = resolve(import.meta.dirname, "..");
const base = process.env.CAPTURE_BASE_URL || "http://127.0.0.1:3000";
const email = process.env.CAPTURE_EMAIL || "capture@gatralaya.com";
const out = resolve(root, "static/images/captures");

const viewportArgs = process.argv.filter((arg) => arg.startsWith("--viewport="));
const targetArgs = process.argv.filter((arg) => arg.startsWith("--target="));
const viewportMode = viewportArgs.at(-1)?.split("=")[1] || "all";
const targets = targetArgs.length
  ? targetArgs.map((arg) => arg.split("=")[1])
  : ["board", "task-create", "task-detail", "task-edit", "subtask-create", "subtask-detail", "subtask-edit", "archive", "list", "workspaces", "sprints", "sprints-create-filled", "plan"];

const viewports =
  viewportMode === "desktop"
    ? [["desktop", { width: 1440, height: 1000 }]]
    : viewportMode === "mobile"
      ? [["mobile", { width: 390, height: 844 }]]
      : [
          ["desktop", { width: 1440, height: 1000 }],
          ["mobile", { width: 390, height: 844 }],
        ];

mkdirSync(out, { recursive: true });

const browser = await chromium.launch({ headless: true });

async function authenticate(context, page) {
  const requested = await context.request.post(`${base}/api/auth/otp/request`, {
    data: { email },
  });
  const requestJson = await requested.json();
  if (!requestJson.dev_code) {
    throw new Error(`OTP unavailable: ${await requested.text()}`);
  }

  const verified = await context.request.post(`${base}/api/auth/otp/verify`, {
    data: { email, code: requestJson.dev_code },
  });
  if (!verified.ok()) {
    throw new Error(`OTP verify failed: ${await verified.text()}`);
  }
}

async function openPage(page, path) {
  await page.goto(`${base}/${email}${path}`, { waitUntil: "networkidle" });
  await page.waitForTimeout(1000);
}

async function capture(page, name) {
  await page.screenshot({ path: resolve(out, `${name}.png`), type: "png" });
}

async function escapeModal(page) {
  await page.keyboard.press("Escape");
  await page.waitForTimeout(200);
}

for (const [name, viewport] of viewports) {
  const context = await browser.newContext({ viewport });
  const page = await context.newPage();
  await authenticate(context, page);

  if (targets.includes("board") || targets.some((target) => target.startsWith("task") || target.startsWith("subtask"))) {
    await openPage(page, "/tasks?view=board");
  }

  if (targets.includes("board")) {
    await capture(page, `tasks-board-${name}`);
  }

  if (targets.includes("task-create")) {
    await page.getByRole("button", { name: /Tambah tugas ke|Add task to/i }).click();
    await page.waitForTimeout(300);
    await capture(page, `tasks-board-create-modal-${name}`);
    await escapeModal(page);
  }

  if (targets.includes("task-detail") || targets.includes("task-edit")) {
    const taskTitle = page.getByRole("button", { name: /Buka detail Rencanakan minggu pertama|Open details for Plan the first week/i }).first();
    await taskTitle.click();
    await page.waitForTimeout(300);
  }

  if (targets.includes("task-detail")) {
    await capture(page, `tasks-board-detail-modal-${name}`);
  }

  if (targets.includes("task-edit")) {
    await page.getByRole("button", { name: "Edit", exact: true }).click();
    await page.waitForTimeout(300);
    await capture(page, `tasks-board-edit-modal-${name}`);
  }

  if (targets.includes("subtask-detail") || targets.includes("subtask-edit") || targets.includes("subtask-create")) {
    await escapeModal(page);
  }

  if (targets.includes("subtask-create")) {
    await openPage(page, "/tasks?view=board");
    await page.getByRole("button", { name: /Buka detail Rencanakan minggu pertama|Open details for Plan the first week/i }).first().click();
    await page.waitForTimeout(300);
    await page.getByRole("button", { name: "Edit", exact: true }).click();
    await page.waitForTimeout(300);
    await page.getByPlaceholder(/Judul subtask|Subtask title/i).fill("Konfirmasi alur rilis");
    await page.waitForTimeout(300);
    await capture(page, `tasks-board-subtask-create-modal-${name}`);
  }

  if (targets.includes("subtask-detail")) {
    await escapeModal(page);
    await openPage(page, "/tasks?view=board");
    await page.getByRole("button", { name: /Buka detail Rencanakan minggu pertama|Open details for Plan the first week/i }).first().click();
    await page.waitForTimeout(300);
    await page.getByRole("button", { name: /Lihat detail subtask|View details for subtask/i }).first().click();
    await page.waitForTimeout(300);
    await capture(page, `tasks-board-subtask-detail-modal-${name}`);
  }

  if (targets.includes("subtask-edit")) {
    await escapeModal(page);
    await openPage(page, "/tasks?view=board");
    await page.getByRole("button", { name: /Buka detail Rencanakan minggu pertama|Open details for Plan the first week/i }).first().click();
    await page.waitForTimeout(300);
    await page.getByRole("button", { name: "Edit", exact: true }).click();
    await page.waitForTimeout(300);
    await page.getByRole("button", { name: /Ubah subtask|Edit subtask/i }).first().click();
    await page.waitForTimeout(300);
    await capture(page, `tasks-board-subtask-edit-modal-${name}`);
  }

  if (targets.includes("archive")) {
    await openPage(page, "/tasks?view=archive");
    await capture(page, `tasks-archive-${name}`);
  }

  if (targets.includes("list")) {
    await openPage(page, "/tasks?view=list");
    await capture(page, `tasks-list-${name}`);
  }

  if (targets.includes("workspaces")) {
    await openPage(page, "/workspaces");
    await capture(page, `workspaces-${name}`);
  }

  if (targets.includes("sprints")) {
    await openPage(page, "/sprints");
    await capture(page, `sprints-${name}`);
  }

  if (targets.includes("sprints-create-filled")) {
    await openPage(page, "/sprints");
    await page.getByPlaceholder(/Nama sprint|Sprint name/i).fill("Sprint Rilis Mingguan");
    await page.getByLabel(/Tanggal mulai|Start date/i).fill("2026-12-14");
    await page.getByLabel(/Tanggal selesai|End date/i).fill("2026-12-20");
    await page.waitForTimeout(300);
    await capture(page, `sprints-create-filled-${name}`);
  }

  if (targets.includes("plan")) {
    await openPage(page, "/plan");
    const sprintToggle = page.getByRole("button", { name: /Buka atau tutup sprint|Expand or collapse sprint/i }).first();
    await sprintToggle.waitFor({ state: "visible" });
    if ((await sprintToggle.getAttribute("aria-expanded")) !== "true") {
      await sprintToggle.click();
    }
    await page.waitForTimeout(500);
    await capture(page, `plan-${name}`);
  }

  await context.close();
}

await browser.close();

const pngNames = targets.flatMap((target) => {
  if (target === "board") return viewports.map(([name]) => `tasks-board-${name}`);
  if (target === "task-create") return viewports.map(([name]) => `tasks-board-create-modal-${name}`);
  if (target === "task-detail") return viewports.map(([name]) => `tasks-board-detail-modal-${name}`);
  if (target === "task-edit") return viewports.map(([name]) => `tasks-board-edit-modal-${name}`);
  if (target === "subtask-create") return viewports.map(([name]) => `tasks-board-subtask-create-modal-${name}`);
  if (target === "subtask-detail") return viewports.map(([name]) => `tasks-board-subtask-detail-modal-${name}`);
  if (target === "subtask-edit") return viewports.map(([name]) => `tasks-board-subtask-edit-modal-${name}`);
  if (target === "archive") return viewports.map(([name]) => `tasks-archive-${name}`);
  if (target === "list") return viewports.map(([name]) => `tasks-list-${name}`);
  if (target === "workspaces") return viewports.map(([name]) => `workspaces-${name}`);
  if (target === "sprints") return viewports.map(([name]) => `sprints-${name}`);
  if (target === "sprints-create-filled") return viewports.map(([name]) => `sprints-create-filled-${name}`);
  if (target === "plan") return viewports.map(([name]) => `plan-${name}`);
  return [];
});

const py = [
  "from PIL import Image",
  "import sys",
  "for name in sys.argv[1:]:",
  "    png = name + '.png'",
  "    if not __import__('os').path.exists(png):",
  "        continue",
  "    Image.open(png).save(name + '.webp', 'WEBP', quality=88)",
  "    __import__('os').unlink(png)",
].join("\n");

const converted = spawnSync(
  "python3",
  ["-c", py, ...pngNames.map((name) => resolve(out, name))],
  { encoding: "utf8" },
);
if (converted.status !== 0) {
  throw new Error(`WebP conversion failed:\n${converted.stderr}`);
}
