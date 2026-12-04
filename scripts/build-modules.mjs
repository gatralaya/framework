// Build bundle frontend semua modul hasil discovery (bukan daftar hardcode).
import { spawn } from "node:child_process";
import { discoverModules } from "./modules.mjs";

const runBuild = (dir) =>
  new Promise((done) => {
    const child = spawn("bun", ["run", "build"], { cwd: dir, stdio: "inherit" });
    child.on("exit", (code) => done(code ?? 1));
  });

const modules = await discoverModules();
const failed = [];

for (const mod of modules) {
  console.log(`[build] modul ${mod.name}`);
  if ((await runBuild(mod.dir)) !== 0) failed.push(mod.name);
}

if (failed.length > 0) {
  console.error(`[build] gagal: ${failed.join(", ")}`);
  process.exit(1);
}
console.log(`[build] ${modules.length} modul selesai`);
