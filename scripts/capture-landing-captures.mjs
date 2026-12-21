// Re-capture authenticated app pages used on the Gatra landing page.
import { spawnSync } from "node:child_process";
import { mkdirSync } from "node:fs";
import { resolve } from "node:path";
import { chromium } from "playwright";

const root = resolve(import.meta.dirname, "..");
const base = process.env.CAPTURE_BASE_URL || "http://127.0.0.1:3000";
const email = process.env.CAPTURE_EMAIL || "capture@gatralaya.com";
const out = resolve(root, "static/images/captures");

const targetPaths = {
  dashboard: "/app",
  feed: "/feed",
  workspaces: "/workspaces",
  "tasks-backlog": "/tasks?view=backlog",
  "tasks-board": "/tasks?view=board",
  "tasks-list": "/tasks?view=list",
  "tasks-archive": "/tasks?view=archive",
  sprints: "/sprints",
  plan: "/plan",
  insights: "/insights",
  "insights-burndown": "/sprints/burndown",
  "insights-burnup": "/sprints/burndown",
  "insights-velocity": "/sprints/velocity",
  "insights-sprint-completion": "/sprints/completion",
  "messages": "/messages",
  "messages-sent": "/messages",
  "messages-received": "/messages",
  usage: "/usage",
};
const viewportArgs = process.argv.filter((arg) => arg.startsWith("--viewport="));
const targetArgs = process.argv.filter((arg) => arg.startsWith("--target="));
const viewportMode = viewportArgs.at(-1)?.split("=")[1] || "all";
const targets = targetArgs.length
  ? targetArgs.map((arg) => arg.split("=")[1])
  : Object.keys(targetPaths);

if (!["all", "desktop", "mobile"].includes(viewportMode)) {
  throw new Error(`Unknown viewport: ${viewportMode}`);
}
for (const target of targets) {
  if (!Object.hasOwn(targetPaths, target)) {
    throw new Error(`Unknown capture target: ${target}`);
  }
}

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

async function authenticate(context) {
  const requested = await context.request.post(`${base}/api/auth/otp/request`, {
    data: { email },
  });
  const requestJson = await requested.json();
  if (!requested.ok() || !requestJson.dev_code) {
    throw new Error(`OTP unavailable: ${JSON.stringify(requestJson)}`);
  }

  const verified = await context.request.post(`${base}/api/auth/otp/verify`, {
    data: { email, code: requestJson.dev_code },
  });
  if (!verified.ok()) {
    throw new Error(`OTP verify failed: ${await verified.text()}`);
  }
}

async function openPage(page, path) {
  const response = await page.goto(`${base}/${email}${path}`, {
    waitUntil: "networkidle",
  });
  if (!response?.ok()) {
    throw new Error(`Failed to open ${path}: HTTP ${response?.status() ?? "none"}`);
  }
  await page.waitForTimeout(1000);
}

async function capture(page, name) {
  await page.screenshot({ path: resolve(out, `${name}.png`), type: "png" });
}

for (const [viewportName, viewport] of viewports) {
  const context = await browser.newContext({ viewport, locale: "id-ID" });
  try {
    await context.addCookies([
      { name: "gatra_lang", value: "id", url: base, sameSite: "Lax" },
    ]);
    await authenticate(context);
    const page = await context.newPage();

    for (const target of targets) {
      await openPage(page, targetPaths[target]);
      if (target === "plan") {
        const sprintToggle = page.getByRole("button", {
          name: /Buka atau tutup sprint|Expand or collapse sprint/i,
        }).first();
        await sprintToggle.waitFor({ state: "visible" });
        if ((await sprintToggle.getAttribute("aria-expanded")) !== "true") {
          await sprintToggle.click();
        }
        await page.waitForTimeout(500);
      }
      if (target === "insights-burndown" || target === "insights-burnup") {
        const chartName = target.endsWith("burnup") ? "Burnup" : "Burndown";
        const chartTab = page.getByRole("tab", { name: new RegExp(chartName, "i") });
        await chartTab.waitFor({ state: "visible" });
        if ((await chartTab.getAttribute("aria-selected")) !== "true") {
          await chartTab.click();
        }
        await page
          .getByRole("img", { name: new RegExp(chartName, "i") })
          .waitFor({ state: "visible" });
        await page.waitForTimeout(500);
      }
      if (target === "insights-velocity") {
        await page
          .getByRole("img", {
            name: /Grafik batang jumlah task|Bar chart of completed task/i,
          })
          .waitFor({ state: "visible" });
        await page.waitForTimeout(500);
      }
      if (target === "insights-sprint-completion") {
        await page
          .getByRole("img", {
            name: /Grafik persentase penyelesaian untuk setiap sprint|Completion percentage chart for each sprint/i,
          })
          .waitFor({ state: "visible" });
        await page.waitForTimeout(500);
      }
      if (target === "messages-sent" || target === "messages-received") {
        const tabName =
          target === "messages-sent" ? /Terkirim|Sent/i : /Diterima|Received/i;
        const tab = page.getByRole("tab", { name: tabName });
        await tab.waitFor({ state: "visible" });
        if ((await tab.getAttribute("aria-selected")) !== "true") {
          await tab.click();
        }
        await page.waitForTimeout(500);
      }
      await capture(page, `${target}-${viewportName}`);
    }
  } finally {
    await context.close();
  }
}

await browser.close();

const pngNames = targets.flatMap((target) =>
  viewports.map(([viewportName]) => `${target}-${viewportName}`),
);
const py = [
  "from PIL import Image",
  "import os, sys",
  "for name in sys.argv[1:]:",
  "    png = name + '.png'",
  "    if not os.path.exists(png):",
  "        raise FileNotFoundError(png)",
  "    Image.open(png).save(name + '.webp', 'WEBP', quality=88)",
  "    os.unlink(png)",
].join("\n");

const converted = spawnSync(
  "python3",
  ["-c", py, ...pngNames.map((name) => resolve(out, name))],
  { encoding: "utf8" },
);
if (converted.status !== 0) {
  throw new Error(`WebP conversion failed:\n${converted.stderr}`);
}
