import assert from "node:assert/strict";
import { mkdtemp, mkdir, rm, writeFile } from "node:fs/promises";
import { resolve } from "node:path";
import test from "node:test";

import { discoverModules } from "./modules.mjs";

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
    { name: "private", dir: privateDir },
    { name: "public", dir: publicDir },
  ]);
});

test("succeeds when the private root is absent", async (t) => {
  const fixture = await createFixture();
  t.after(() => rm(fixture.root, { recursive: true, force: true }));
  await rm(fixture.privateModulesDir, { recursive: true });
  const publicDir = await addModule(fixture.modulesDir, "public");

  const modules = await discoverModules(fixture);

  assert.deepEqual(modules, [{ name: "public", dir: publicDir }]);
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

test("ignores directories without package.json or a build script", async (t) => {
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
