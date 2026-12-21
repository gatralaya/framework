// Discovery modul frontend: source kontribusi App dan package frontend
// ber-entry mandiri ditemukan dari internal/modules/ serta internal/private/.
import { access, readdir, readFile, rm, writeFile } from "node:fs/promises";
import { existsSync } from "node:fs";
import { dirname, relative, resolve } from "node:path";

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
      let hasPrivateAppContribution = false;
      try {
        await access(resolve(dir, "view/private-app.tsx"));
        hasPrivateAppContribution = true;
      } catch {
        // Modules without a contribution may still own a separate public entry.
      }
      if (!pkg.scripts?.build && !hasPrivateAppContribution) continue;

      const duplicate = modules.find((module) => module.name === entry.name);
      if (duplicate) {
        throw new Error(
          `Duplicate frontend module "${entry.name}" found in ${duplicate.dir} and ${dir}. Rename or remove one module.`,
        );
      }

      modules.push({ name: entry.name, dir, hasPrivateAppContribution });
    }
  }

  return modules.sort((a, b) => a.name.localeCompare(b.name));
}

export function standaloneEntryModules(modules) {
  return modules.filter((mod) => {
    if (!mod.hasPrivateAppContribution) return true;
    if (!mod.dir) return false;
    return (
      existsSync(resolve(mod.dir, "view/components/entry.tsx")) ||
      existsSync(resolve(mod.dir, "view/entry.tsx"))
    );
  });
}

export async function writeFileIfChanged(path, content) {
  try {
    if ((await readFile(path, "utf8")) === content) return false;
  } catch (error) {
    if (error?.code !== "ENOENT") throw error;
  }
  await writeFile(path, content, "utf8");
  return true;
}

export function privateAppRegistrySource(modules, registryDir) {
  const contributionImports = [];
  const contributionNames = [];
  for (const mod of modules) {
    if (!mod.hasPrivateAppContribution) continue;
    const candidate = resolve(mod.dir, "view/private-app.tsx");
    const name = mod.name.replace(/[^A-Za-z0-9]/g, "_");
    const contributionName = `${name}PrivateApp`;
    let importPath = relative(registryDir, candidate)
      .replaceAll("\\", "/")
      .replace(/\.tsx$/, "");
    if (!importPath.startsWith(".")) importPath = `./${importPath}`;
    contributionImports.push(
      `import { privateAppContribution as ${contributionName} } from "${importPath}";`,
    );
    contributionNames.push(contributionName);
  }

  return `${contributionImports.join("\n")}

import type { PrivateAppContribution, PrivateRouteRecord } from "../../../components/private-app/contract";

const builtInRoutes: PrivateRouteRecord[] = [
  { path: "/app", mount: "root", menuKey: "dashboard" },
  { path: "/app", mount: "user", menuKey: "dashboard" },
];

export const privateAppContributions: PrivateAppContribution[] = [${contributionNames.join(",")}].filter(Boolean);
export const privateRoutes: PrivateRouteRecord[] = [
  ...builtInRoutes,
  ...privateAppContributions.flatMap((contribution) => contribution.routes),
];
`;
}

export async function writePrivateAppRegistry(modules, path) {
  return writeFileIfChanged(path, privateAppRegistrySource(modules, dirname(path)));
}

export async function pruneObsoletePrivateAppBundles({
  staticDir,
  modules,
}) {
  let entries;
  try {
    entries = await readdir(staticDir, { withFileTypes: true });
  } catch (error) {
    if (error?.code === "ENOENT") return [];
    throw error;
  }

  const removed = [];
  const obsoleteNames = new Set(["admin.js", "usage.js"]); // Optional private modules may be absent.
  for (const mod of modules) {
    const hasStandaloneEntry =
      !!mod.dir &&
      (existsSync(resolve(mod.dir, "view/components/entry.tsx")) ||
        existsSync(resolve(mod.dir, "view/entry.tsx")));
    if (mod.hasPrivateAppContribution && !hasStandaloneEntry) {
      obsoleteNames.add(`${mod.name}.js`);
    }
  }

  for (const entry of entries) {
    if (!entry.isFile() || !entry.name.endsWith(".js")) continue;
    if (!obsoleteNames.has(entry.name)) continue;
    await rm(resolve(staticDir, entry.name), { force: true });
    removed.push(entry.name);
  }

  return removed;
}
