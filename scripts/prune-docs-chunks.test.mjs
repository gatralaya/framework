import assert from "node:assert/strict";
import { mkdtemp, mkdir, readFile, rm, writeFile } from "node:fs/promises";
import { resolve } from "node:path";
import test from "node:test";

import { pruneDocsChunks } from "./prune-docs-chunks.mjs";

test("retains chunks referenced by dynamic imports from the App entry", async (t) => {
  const root = await mkdtemp(resolve(process.cwd(), ".prune-docs-test-"));
  t.after(() => rm(root, { recursive: true, force: true }));

  const chunksDir = resolve(root, "static/js/chunks");
  const contentDir = resolve(root, "internal/modules/docs/content/en");
  await mkdir(chunksDir, { recursive: true });
  await mkdir(contentDir, { recursive: true });
  await mkdir(resolve(root, "static/js"), { recursive: true });

  await writeFile(resolve(contentDir, "index.md"), "# Docs");
  await writeFile(resolve(root, "static/js/docs.js"), "");
  await writeFile(
    resolve(root, "static/js/entry.js"),
    'const load=()=>import("./chunks/docs-App-admin.js");const panel=()=>import("./chunks/docs-UsageManual-admin.js");const stale=()=>import("./chunks/docs-missing.js");',
  );
  await writeFile(resolve(chunksDir, "docs-mermaid.core-core.js"), "");
  await writeFile(resolve(chunksDir, "docs-App-admin.js"), "");
  await writeFile(resolve(chunksDir, "docs-UsageManual-admin.js"), "");
  await writeFile(resolve(chunksDir, "docs-mermaid.sequence-unused.js"), "");

  await pruneDocsChunks({
    root,
    chunksDir,
    contentDir,
    entryFile: resolve(root, "static/js/docs.js"),
  });

  await assert.doesNotReject(() =>
    readFile(resolve(chunksDir, "docs-App-admin.js")),
  );
  await assert.doesNotReject(() =>
    readFile(resolve(chunksDir, "docs-UsageManual-admin.js")),
  );
  await assert.rejects(
    () => readFile(resolve(chunksDir, "docs-mermaid.sequence-unused.js")),
    { code: "ENOENT" },
  );
});
