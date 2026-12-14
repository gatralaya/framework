// Pangkas chunk Mermaid yang tidak dipakai dokumentasi.
//
// Mermaid mendaftarkan semua jenis diagram secara lazy, sehingga esbuild
// menghasilkan chunk untuk semuanya. Dokumentasi Gatra saat ini hanya memakai
// flowchart, jadi chunk diagram lain (sequence, gantt, dan sebagainya) tidak
// perlu ikut dikirim.
//
// Skrip ini konservatif:
// - Jika menemukan jenis diagram atau direktif yang belum didukung, semua chunk
//   dipertahankan agar dokumentasi tetap berfungsi.
// - Jika semua diagram adalah flowchart/graph tanpa direktif, hanya chunk
//   flowchart, layout ELK (default Mermaid), dagre (fallback), dan katex (label
//   matematika) yang disimpan.
import { readFile, readdir, rm } from "node:fs/promises";
import { statSync } from "node:fs";
import { basename, dirname, resolve } from "node:path";

const root = resolve(import.meta.dirname, "..");
const chunksDir = resolve(root, "static/js/chunks");
const contentDir = resolve(root, "internal/modules/docs/content");
const entryFile = resolve(root, "static/js/docs.js");

async function collectMarkdown(dir) {
  const found = [];
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const path = resolve(dir, entry.name);
    if (entry.isDirectory()) {
      found.push(...(await collectMarkdown(path)));
    } else if (entry.name.endsWith(".md")) {
      found.push(path);
    }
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
      // Goldmark memakai token pertama info string sebagai bahasa, jadi
      // ```mermaid title="..." tetap dirender sebagai diagram.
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

    // Direktif/config front-matter dapat mengubah layout (mis. dagre/grid)
    // atau mengaktifkan fitur lain, jadi jangan pangkas chunk apa pun.
    if (body.includes("%%{") || first === "---") {
      unsupported.push(`${file}: direktif/config Mermaid`);
      continue;
    }
    if (!/^(graph|flowchart)(\s|$)/.test(first ?? "")) {
      unsupported.push(`${file}: ${(first ?? "").split(/\s+/)[0] || "blok kosong"}`);
    }
  }
}

if (unsupported.length > 0) {
  console.log(
    `[prune] Jenis diagram belum didukung, chunk Mermaid tidak dipangkas: ${unsupported[0]}`,
  );
  process.exit(0);
}

const files = new Set(await readdir(chunksDir));
const coreChunk = [...files].find((name) =>
  /^docs-mermaid\.core-.*\.js$/.test(name),
);
if (!coreChunk) process.exit(0);

const entryFiles = (await readdir(resolve(root, "static/js")))
  .filter((name) => name.endsWith(".js") && name !== "docs.js")
  .map((name) => resolve(root, "static/js", name));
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

  const source = await readFile(file, "utf8");
  for (const match of source.matchAll(/(?:from|import)\s*"\.\/([^"]+\.js)"/g)) {
    const dependency = resolve(dirname(file), match[1]);
    if (files.has(basename(dependency))) queue.push(dependency);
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

if (removed > 0) {
  console.log(
    `[prune] ${removed} chunk Mermaid tidak terpakai dihapus (${(removedBytes / 1024 / 1024).toFixed(2)} MB).`,
  );
}
