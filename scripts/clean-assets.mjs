// Membersihkan chunk hasil build lama agar hash usang tidak menumpuk.
// Tanpa argumen: hapus seluruh folder chunks. Dengan prefix: hanya chunk
// milik modul tersebut (mis. "docs" menghapus docs-*).
import { readdir, rm } from "node:fs/promises";
import { resolve } from "node:path";

const root = resolve(import.meta.dirname, "..");
const chunksDir = resolve(root, "static/js/chunks");
const prefix = process.argv[2];

if (!prefix) {
  await rm(chunksDir, { recursive: true, force: true });
} else {
  const entries = await readdir(chunksDir).catch(() => []);
  await Promise.all(
    entries
      .filter((name) => name.startsWith(`${prefix}-`))
      .map((name) => rm(resolve(chunksDir, name), { force: true })),
  );
}
