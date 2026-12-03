// E2E smoke test: jalankan server lalu cek halaman utama via Playwright.
// Pakai: bun run build && go build -o /tmp/gatra-e2e ./cmd/gatra && node scripts/e2e.cjs
const { spawn } = require("node:child_process");
const path = require("node:path");
const { chromium } = require(
  path.join(__dirname, "..", "node_modules", "playwright"),
);

const PORT = 3210;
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

(async () => {
  const server = spawn("/tmp/gatra-e2e", [], {
    env: { ...process.env, APP_PORT: String(PORT), DB_PATH: "/tmp/gatra-e2e.db" },
    stdio: "inherit",
  });
  try {
    await waitUp();
    const browser = await chromium.launch({
      headless: true,
      args: ["--no-sandbox", "--disable-dev-shm-usage"],
    });
    const page = await browser.newPage();
    await page.goto(`${BASE}/app`, { waitUntil: "networkidle" });
    await page.waitForSelector("#root > *", { timeout: 10000 });
    const health = await (await fetch(`${BASE}/health`)).json();
    if (health.status !== "ok") throw new Error("health check gagal");
    console.log("E2E OK");
    await browser.close();
  } finally {
    server.kill();
  }
})().catch((err) => {
  console.error("E2E FAIL:", err.message);
  process.exit(1);
});
