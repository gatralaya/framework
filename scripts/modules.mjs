// Discovery modul frontend: setiap internal/modules/<name>/ dan
// internal/private/<name>/ yang punya package.json dengan script "build"
// otomatis ikut ter-build/di-watch. Tidak ada daftar nama modul yang
// di-hardcode.
import { readdir, readFile } from "node:fs/promises";
import { resolve } from "node:path";

export const modulesDir = resolve(process.cwd(), "internal/modules");
export const privateModulesDir = resolve(process.cwd(), "internal/private");

export async function discoverModules({
  modulesDir: publicModulesDir = modulesDir,
  privateModulesDir: privateRoot = privateModulesDir,
} = {}) {
  const modules = [];
  const moduleRoots = [
    { dir: publicModulesDir, optional: false },
    { dir: privateRoot, optional: true },
  ];

  for (const root of moduleRoots) {
    let entries;
    try {
      entries = await readdir(root.dir, { withFileTypes: true });
    } catch (error) {
      if (root.optional && error?.code === "ENOENT") continue;
      throw error;
    }

    for (const entry of entries) {
      if (!entry.isDirectory()) continue;

      const dir = resolve(root.dir, entry.name);
      let pkg;
      try {
        pkg = JSON.parse(await readFile(resolve(dir, "package.json"), "utf8"));
      } catch {
        continue; // bukan modul dengan frontend
      }
      if (!pkg.scripts?.build) continue;

      const duplicate = modules.find((module) => module.name === entry.name);
      if (duplicate) {
        throw new Error(
          `Duplicate frontend module "${entry.name}" found in ${duplicate.dir} and ${dir}. Rename or remove one module.`,
        );
      }

      modules.push({ name: entry.name, dir });
    }
  }

  return modules.sort((a, b) => a.name.localeCompare(b.name));
}
