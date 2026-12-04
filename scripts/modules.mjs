// Discovery modul frontend: setiap internal/modules/<name>/ yang punya
// package.json dengan script "build" otomatis ikut ter-build/di-watch.
// Tidak ada daftar nama modul yang di-hardcode.
import { readdir, readFile } from "node:fs/promises";
import { resolve } from "node:path";

export const modulesDir = resolve(process.cwd(), "internal/modules");

export async function discoverModules() {
  const entries = await readdir(modulesDir, { withFileTypes: true });
  const modules = [];

  for (const entry of entries) {
    if (!entry.isDirectory()) continue;

    const dir = resolve(modulesDir, entry.name);
    let pkg;
    try {
      pkg = JSON.parse(await readFile(resolve(dir, "package.json"), "utf8"));
    } catch {
      continue; // bukan modul dengan frontend
    }
    if (!pkg.scripts?.build) continue;

    modules.push({ name: entry.name, dir });
  }

  return modules.sort((a, b) => a.name.localeCompare(b.name));
}
