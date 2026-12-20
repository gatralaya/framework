import assert from "node:assert/strict";
import { mkdtemp, mkdir, readFile, rm, stat, writeFile } from "node:fs/promises";
import { resolve } from "node:path";
import test from "node:test";

import {
  discoverModules,
  privateAppRegistrySource,
  pruneObsoletePrivateAppBundles,
  standaloneEntryModules,
  writeFileIfChanged,
} from "./modules.mjs";

async function createFixture() {
  const root = await mkdtemp(resolve(process.cwd(), ".modules-test-"));
  const modulesDir = resolve(root, "modules");
  const privateModulesDir = resolve(root, "private");
  await mkdir(modulesDir);
  await mkdir(privateModulesDir);
  return { root, modulesDir, privateModulesDir };
}

async function addModule(root, name, pkg = { scripts: { build: "build" } }) {
  const dir = resolve(root, name);
  await mkdir(dir);
  await writeFile(resolve(dir, "package.json"), JSON.stringify(pkg));
  return dir;
}

test("discovers public and private modules", async (t) => {
  const fixture = await createFixture();
  t.after(() => rm(fixture.root, { recursive: true, force: true }));

  const publicDir = await addModule(fixture.modulesDir, "public");
  const privateDir = await addModule(fixture.privateModulesDir, "private");

  const modules = await discoverModules(fixture);

  assert.deepEqual(modules, [
    { name: "private", dir: privateDir, hasPrivateAppContribution: false },
    { name: "public", dir: publicDir, hasPrivateAppContribution: false },
  ]);
});

test("succeeds when the private root is absent", async (t) => {
  const fixture = await createFixture();
  t.after(() => rm(fixture.root, { recursive: true, force: true }));
  await rm(fixture.privateModulesDir, { recursive: true });
  const publicDir = await addModule(fixture.modulesDir, "public");

  const modules = await discoverModules(fixture);

  assert.deepEqual(modules, [
    { name: "public", dir: publicDir, hasPrivateAppContribution: false },
  ]);
});

test("rejects duplicate module names across roots", async (t) => {
  const fixture = await createFixture();
  t.after(() => rm(fixture.root, { recursive: true, force: true }));
  const publicDir = await addModule(fixture.modulesDir, "duplicate");
  const privateDir = await addModule(fixture.privateModulesDir, "duplicate");

  await assert.rejects(
    discoverModules(fixture),
    (error) =>
      error.message.includes('Duplicate frontend module "duplicate"') &&
      error.message.includes(publicDir) &&
      error.message.includes(privateDir),
  );
});

test("ignores directories without frontend sources", async (t) => {
  const fixture = await createFixture();
  t.after(() => rm(fixture.root, { recursive: true, force: true }));
  await mkdir(resolve(fixture.modulesDir, "no-package"));
  await addModule(fixture.modulesDir, "no-build", { scripts: {} });
  await addModule(fixture.modulesDir, "buildable");

  const modules = await discoverModules(fixture);

  assert.deepEqual(modules.map(({ name }) => name), ["buildable"]);
});

test("returns modules in deterministic name order", async (t) => {
  const fixture = await createFixture();
  t.after(() => rm(fixture.root, { recursive: true, force: true }));
  await addModule(fixture.modulesDir, "zulu");
  await addModule(fixture.privateModulesDir, "alpha");
  await addModule(fixture.modulesDir, "middle");

  const first = await discoverModules(fixture);
  const second = await discoverModules(fixture);

  assert.deepEqual(
    first.map(({ name }) => name),
    ["alpha", "middle", "zulu"],
  );
  assert.deepEqual(second, first);
});

test("does not touch generated files when their content is unchanged", async (t) => {
  const fixture = await createFixture();
  t.after(() => rm(fixture.root, { recursive: true, force: true }));
  const generated = resolve(fixture.root, "private-registry.generated.ts");

  assert.equal(await writeFileIfChanged(generated, "export {};\n"), true);
  const before = await readFile(generated, "utf8");
  const beforeStat = await stat(generated, { bigint: true });

  assert.equal(await writeFileIfChanged(generated, "export {};\n"), false);
  const afterStat = await stat(generated, { bigint: true });

  assert.equal(await readFile(generated, "utf8"), before);
  assert.equal(afterStat.mtimeNs, beforeStat.mtimeNs);
  assert.equal(await writeFileIfChanged(generated, "export const changed = true;\n"), true);
  assert.equal(await readFile(generated, "utf8"), "export const changed = true;\n");
});

test("generates a public-only registry when the private root is absent", async (t) => {
  const fixture = await createFixture();
  t.after(() => rm(fixture.root, { recursive: true, force: true }));
  await rm(fixture.privateModulesDir, { recursive: true });
  const tasksDir = await addModule(fixture.modulesDir, "tasks", { scripts: {} });
  await mkdir(resolve(tasksDir, "view"), { recursive: true });
  await writeFile(resolve(tasksDir, "view/private-app.tsx"), "export {};");

  const modules = await discoverModules(fixture);
  const source = privateAppRegistrySource(modules, resolve(fixture.root, "app/view"));

  assert.match(source, /tasks\/view\/private-app/);
  assert.doesNotMatch(source, /internal\/private/);
});

test("discovers contributions without standalone build scripts", async (t) => {
  const fixture = await createFixture();
  t.after(() => rm(fixture.root, { recursive: true, force: true }));
  const tasksDir = await addModule(fixture.modulesDir, "tasks", { scripts: {} });
  const authDir = await addModule(fixture.modulesDir, "auth");
  await mkdir(resolve(tasksDir, "view"), { recursive: true });
  await writeFile(resolve(tasksDir, "view/private-app.tsx"), "export {};");

  const modules = await discoverModules(fixture);

  assert.deepEqual(
    modules.map(({ name, hasPrivateAppContribution }) => ({
      name,
      hasPrivateAppContribution,
    })),
    [
      { name: "auth", hasPrivateAppContribution: false },
      { name: "tasks", hasPrivateAppContribution: true },
    ],
  );
  assert.deepEqual(standaloneEntryModules(modules).map(({ name }) => name), ["auth"]);
  assert.equal(authDir.endsWith("auth"), true);
});

test("discovers optional private contributions without build scripts", async (t) => {
  const fixture = await createFixture();
  t.after(() => rm(fixture.root, { recursive: true, force: true }));
  const adminDir = await addModule(fixture.privateModulesDir, "admin", { scripts: {} });
  await mkdir(resolve(adminDir, "view"), { recursive: true });
  await writeFile(resolve(adminDir, "view/private-app.tsx"), "export {};");

  const modules = await discoverModules(fixture);

  assert.deepEqual(modules, [
    { name: "admin", dir: adminDir, hasPrivateAppContribution: true },
  ]);
});

test("auth, docs, and feed keep independent frontend entry builds", async () => {
  const modules = await discoverModules();

  assert.deepEqual(
    standaloneEntryModules(modules).map(({ name }) => name),
    ["auth", "docs", "feed"],
  );
});

test("prunes only obsolete contribution bundles", async (t) => {
  const fixture = await createFixture();
  t.after(() => rm(fixture.root, { recursive: true, force: true }));
  const staticDir = resolve(fixture.root, "static/js");
  await mkdir(staticDir, { recursive: true });
  await writeFile(resolve(staticDir, "entry.js"), "");
  await writeFile(resolve(staticDir, "auth.js"), "");
  await writeFile(resolve(staticDir, "docs.js"), "");
  await writeFile(resolve(staticDir, "tasks.js"), "");
  await writeFile(resolve(staticDir, "vendor.js"), "");
  await writeFile(resolve(staticDir, "theme.css"), "");
  await writeFile(resolve(staticDir, "admin.js"), "");
  await writeFile(resolve(staticDir, "usage.js"), "");

  const modules = [
    { name: "tasks", hasPrivateAppContribution: true },
    { name: "admin", hasPrivateAppContribution: true },
    { name: "usage", hasPrivateAppContribution: true },
    { name: "auth", hasPrivateAppContribution: false },
    { name: "docs", hasPrivateAppContribution: false },
  ];
  const removed = await pruneObsoletePrivateAppBundles({
    staticDir,
    modules,
  });

  assert.deepEqual(removed.sort(), ["admin.js", "tasks.js", "usage.js"]);
  await assert.doesNotReject(() => readFile(resolve(staticDir, "entry.js")));
  await assert.doesNotReject(() => readFile(resolve(staticDir, "auth.js")));
  await assert.doesNotReject(() => readFile(resolve(staticDir, "docs.js")));
  await assert.doesNotReject(() => readFile(resolve(staticDir, "vendor.js")));
  await assert.doesNotReject(() => readFile(resolve(staticDir, "theme.css")));
  await assert.rejects(() => readFile(resolve(staticDir, "tasks.js")), { code: "ENOENT" });
  await assert.rejects(() => readFile(resolve(staticDir, "admin.js")), { code: "ENOENT" });
  await assert.rejects(() => readFile(resolve(staticDir, "usage.js")), { code: "ENOENT" });
});

test("prunes known optional private bundles without requiring the private root", async (t) => {
  const fixture = await createFixture();
  t.after(() => rm(fixture.root, { recursive: true, force: true }));
  const staticDir = resolve(fixture.root, "static/js");
  await mkdir(staticDir, { recursive: true });
  await writeFile(resolve(staticDir, "auth.js"), "");
  await writeFile(resolve(staticDir, "docs.js"), "");
  await writeFile(resolve(staticDir, "vendor.js"), "");
  await writeFile(resolve(staticDir, "admin.js"), "");
  await writeFile(resolve(staticDir, "usage.js"), "");

  const removed = await pruneObsoletePrivateAppBundles({
    staticDir,
    modules: [{ name: "auth", hasPrivateAppContribution: false }],
  });

  assert.deepEqual(removed.sort(), ["admin.js", "usage.js"]);
  await assert.doesNotReject(() => readFile(resolve(staticDir, "auth.js")));
  await assert.doesNotReject(() => readFile(resolve(staticDir, "docs.js")));
  await assert.doesNotReject(() => readFile(resolve(staticDir, "vendor.js")));
});
