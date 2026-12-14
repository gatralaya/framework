// Build semua entry frontend sekaligus agar kode bersama memakai shared chunks.
import { access, rm } from "node:fs/promises";
import { resolve } from "node:path";
import { build } from "esbuild";
import { discoverModules } from "./modules.mjs";

const modules = await discoverModules();
const entries = {
  entry: resolve(process.cwd(), "internal/modules/index/view/entry.tsx"),
};

for (const mod of modules) {
  const candidates = [
    resolve(mod.dir, "view/components/entry.tsx"),
    resolve(mod.dir, "view/entry.tsx"),
  ];
  let entry;
  for (const candidate of candidates) {
    try {
      await access(candidate);
      entry = candidate;
      break;
    } catch {
      // Try the next conventional frontend entrypoint.
    }
  }
  if (!entry) {
    throw new Error(`Frontend entrypoint not found for module ${mod.name}`);
  }
  entries[mod.name] = entry;
}

await rm(resolve(process.cwd(), "static/js/chunks"), {
  recursive: true,
  force: true,
});

await build({
  entryPoints: entries,
  outdir: resolve(process.cwd(), "static/js"),
  entryNames: "[name]",
  chunkNames: "chunks/docs-[name]-[hash]",
  bundle: true,
  splitting: true,
  format: "esm",
  jsx: "automatic",
  loader: { ".md": "text" },
  minify: true,
  define: { "process.env.NODE_ENV": '"production"' },
});

console.log(`[build] ${Object.keys(entries).length} entry selesai dengan shared chunks`);
await import("./prune-docs-chunks.mjs");
