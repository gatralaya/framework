import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import ts from "typescript";
import { fileURLToPath } from "node:url";
import test from "node:test";

const script = path.join(path.dirname(fileURLToPath(import.meta.url)), "new-module.mjs");

test("generates a module aligned with current CRUD and page-shell patterns", (t) => {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), "gatra-module-"));
  t.after(() => fs.rmSync(root, { recursive: true, force: true }));

  fs.mkdirSync(path.join(root, "internal/framework/builtins"), { recursive: true });
  fs.mkdirSync(path.join(root, "locales"), { recursive: true });
  fs.writeFileSync(
    path.join(root, "internal/framework/builtins/modules.go"),
    "package builtins\n\nimport (\n)\n",
  );
  fs.writeFileSync(path.join(root, "locales/id.json"), "{}\n");
  fs.writeFileSync(path.join(root, "locales/en.json"), "{}\n");

  execFileSync(process.execPath, [script, "support_items"], { cwd: root });

  const moduleDir = path.join(root, "internal/modules/support_items");
  const read = (file) => fs.readFileSync(path.join(moduleDir, file), "utf8");
  const routes = read("routes.go");
  const handler = read("handler.go");
  const module = read("module.go");
  const api = read("view/api.ts");
  const entry = read("view/components/entry.tsx");
  const shell = read("view/pages/index.gohtml");

  assert.match(routes, /Method: "PATCH", Path: "\/api\/support_items\/\{id\}"/);
  assert.match(module, /internal\/framework\/core/);
  assert.match(handler, /ErrNotFound/);
  assert.match(api, /credentials: "include"/);
  assert.match(api, /method: "PATCH"/);
  assert.match(api, /encodeURIComponent\(id\)/);
  assert.match(read("view/App.tsx"), /updateSupportItem\(id, value\)/);
  assert.match(entry, /SessionUserMenu/);
  assert.match(entry, /PageTitle/);
  assert.match(shell, /role="status" aria-label="\{\{ \.T "auth\.form\.loading" \}\}"/);

  const goFiles = ["module.go", "model.go", "repository.go", "service.go", "routes.go", "handler.go", "pages.go"];
  for (const file of goFiles) {
    const formatted = execFileSync("gofmt", ["-d", path.join(moduleDir, file)], { encoding: "utf8" });
    assert.equal(formatted, "", `${file} should be gofmt clean`);
  }

  const projectRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
  fs.symlinkSync(path.join(projectRoot, "node_modules"), path.join(root, "node_modules"), "dir");
  fs.symlinkSync(path.join(projectRoot, "internal/modules/auth"), path.join(root, "internal/modules/auth"), "dir");
  fs.symlinkSync(path.join(projectRoot, "internal/modules/index"), path.join(root, "internal/modules/index"), "dir");
  fs.symlinkSync(path.join(projectRoot, "internal/components"), path.join(root, "internal/components"), "dir");
  const program = ts.createProgram(
    ["view/App.tsx", "view/api.ts", "view/components/entry.tsx"].map((file) =>
      path.join(moduleDir, file),
    ),
    {
      target: ts.ScriptTarget.ES2022,
      lib: ["lib.es2022.d.ts", "lib.dom.d.ts", "lib.dom.iterable.d.ts"],
      module: ts.ModuleKind.ESNext,
      moduleResolution: ts.ModuleResolutionKind.Bundler,
      jsx: ts.JsxEmit.ReactJSX,
      strict: true,
      esModuleInterop: true,
      skipLibCheck: true,
      noEmit: true,
      noUnusedLocals: true,
      noUnusedParameters: true,
      noFallthroughCasesInSwitch: true,
      noUncheckedIndexedAccess: true,
    },
  );
  const typeErrors = ts.getPreEmitDiagnostics(program).filter(
    (diagnostic) => diagnostic.category === ts.DiagnosticCategory.Error,
  );
  assert.deepEqual(
    typeErrors.map((diagnostic) => ts.flattenDiagnosticMessageText(diagnostic.messageText, "\n")),
    [],
    "generated frontend should type-check",
  );

  const builtins = fs.readFileSync(path.join(root, "internal/framework/builtins/modules.go"), "utf8");
  assert.match(builtins, /internal\/modules\/support_items/);
  for (const locale of ["id", "en"]) {
    const messages = JSON.parse(fs.readFileSync(path.join(root, `locales/${locale}.json`), "utf8"));
    assert.ok(messages["err.support_items_update_failed"]);
    assert.ok(messages["err.support_items_not_found"]);
  }
});
