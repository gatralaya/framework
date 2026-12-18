// Pangkas chunk Mermaid yang tidak dipakai dokumentasi.
import { readFile, readdir, rm } from "node:fs/promises";
import { statSync } from "node:fs";
import { basename, dirname, resolve } from "node:path";

function chunkDependencies(source, file, files) {
  const dependencies = [];
  const patterns = [
    /(?:from\s*|import\s*)["']([^"']+)["']/g,
    /import\s*\(\s*["']([^"']+)["']\s*\)/g,
  ];
  for (const pattern of patterns) {
    for (const match of source.matchAll(pattern)) {
      if (!match[1].endsWith(".js")) continue;
      const dependency = resolve(dirname(file), match[1]);
      if (files.has(basename(dependency))) dependencies.push(dependency);
    }
  }
  return dependencies;
}

async function collectMarkdown(dir) {
  const found = [];
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const path = resolve(dir, entry.name);
    if (entry.isDirectory()) found.push(...(await collectMarkdown(path)));
    else if (entry.name.endsWith(".md")) found.push(path);
  }
  return found;
}

function mermaidBlocks(markdown) {
  const blocks = [];
  let marker = null;
  let current = null;
  for (const line of markdown.split(/\r?\n/)) {
    const trimmed = line.trim();
    if (marker === null) {
      const open = /^(`{3,}|~{3,})\s*(\S*)/.exec(trimmed);
      if (open && open[2].toLowerCase() === "mermaid") {
        marker = open[1][0];
        current = [];
      }
      continue;
    }
    if (trimmed.startsWith(marker) && trimmed.replaceAll(marker, "") === "") {
      blocks.push(current.join("\n"));
      marker = null;
      current = null;
      continue;
    }
    current.push(line);
  }
  return blocks;
}

export async function pruneDocsChunks({
  root = resolve(import.meta.dirname, ".."),
  chunksDir = resolve(root, "static/js/chunks"),
  contentDir = resolve(root, "internal/modules/docs/content"),
  entryFile = resolve(root, "static/js/docs.js"),
} = {}) {
  const unsupported = [];
  for (const file of await collectMarkdown(contentDir)) {
    const markdown = await readFile(file, "utf8");
    for (const code of mermaidBlocks(markdown)) {
      const body = code.trim();
      if (!body) continue;
      const first = body
        .split("\n")
        .map((line) => line.trim())
        .find((line) => line && !line.startsWith("%%"));
      if (body.includes("%%{") || first === "---") {
        unsupported.push(`${file}: direktif/config Mermaid`);
        continue;
      }
      if (!/^(graph|flowchart)(\s|$)/.test(first ?? "")) {
        unsupported.push(`${file}: ${(first ?? "").split(/\s+/)[0] || "blok kosong"}`);
      }
    }
  }

  if (unsupported.length > 0) return { removed: 0, removedBytes: 0 };

  const files = new Set(await readdir(chunksDir));
  const coreChunk = [...files].find((name) =>
    /^docs-mermaid\.core-.*\.js$/.test(name),
  );
  if (!coreChunk) return { removed: 0, removedBytes: 0 };

  const staticDir = resolve(root, "static/js");
  const entryFiles = (await readdir(staticDir))
    .filter((name) => name.endsWith(".js") && name !== "docs.js")
    .map((name) => resolve(staticDir, name));
  const roots = [entryFile, ...entryFiles, resolve(chunksDir, coreChunk)];
  for (const prefix of ["flowDiagram", "elk", "dagre", "katex"]) {
    for (const name of files) {
      if (name.startsWith(`docs-${prefix}-`)) {
        roots.push(resolve(chunksDir, name));
      }
    }
  }

  const keep = new Set();
  const queue = [...roots];
  while (queue.length > 0) {
    const file = queue.pop();
    if (keep.has(file)) continue;
    keep.add(file);
    let source;
    try {
      source = await readFile(file, "utf8");
    } catch (error) {
      if (error?.code === "ENOENT") continue;
      throw error;
    }
    for (const dependency of chunkDependencies(source, file, files)) {
      queue.push(dependency);
    }
  }

  let removed = 0;
  let removedBytes = 0;
  for (const name of files) {
    if (!name.startsWith("docs-")) continue;
    const file = resolve(chunksDir, name);
    if (keep.has(file)) continue;
    removedBytes += statSync(file).size;
    await rm(file, { force: true });
    removed++;
  }
  return { removed, removedBytes };
}

export { chunkDependencies };
