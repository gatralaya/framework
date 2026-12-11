---
title: Module generator
description: Scaffold a new feature module with the built-in generator.
section: Guides
order: 2
---

## Overview

Gatra Framework includes a generator that scaffolds a complete, colocation-ready module
under `internal/modules/<name>/`. It creates the Go backend, a React page,
localization keys, and wires the module into the application.

## Usage

```bash
make module name=<snake_case_name>
```

This runs `scripts/new-module.mjs` and then formats the generated Go files and
`internal/framework/builtins/modules.go` with `gofmt`.

You can also run the script directly:

```bash
bun scripts/new-module.mjs <snake_case_name>
```

The name must be `snake_case` (lowercase letters, digits, underscores) and must
not be one of the reserved names: `index`, `framework`, `app`, `api`, `static`.
The command fails if `internal/modules/<name>/` already exists.

## What it generates

```text
internal/modules/<name>/
  module.go              # automatic registration with init() + Register()
  model.go               # entity and request types
  repository.go          # SQLite migrations and queries
  service.go             # business logic
  handler.go             # HTTP handlers (page + JSON API)
  routes.go              # route declarations
  pages.go               # embedded SSR page template parser
  service_test.go        # initial unit tests
  package.json           # skrip build frontend
  view/
    api.ts               # klien API bertipe
    App.tsx              # React page component
    components/entry.tsx # entrypoint hydration
    pages/index.gohtml   # shell SSR
```

The generated module follows the same conventions as the hand-written modules:

- `func init()` calls `framework.RegisterModuleNamed("<name>", Register)` for
  auto-registration with a stable lifecycle status name.
- `Register()` runs migrations, wires repository → service → handler, registers a
  menu item, and mounts routes.
- The page route (`GET /<name>`) is public at the router level and redirects to
  `/login` when there is no session; the `/api/<name>` routes (GET/POST and
  PATCH/DELETE by ID) require an authenticated session (`AccessPrivate`).
- The SSR shell includes the initial-data payload and a skeleton whose geometry
  matches the hydrated layout.

## Automatic wiring

The generator also updates project-wide integration points:

- Adds a blank import for the new module in
  `internal/framework/builtins/modules.go`, so its `init()` runs. The generated
  module imports `internal/framework/core` to avoid an import cycle.
- Adds the menu and page/API localization keys to both `locales/id.json` and
  `locales/en.json` (existing keys are not overwritten).

## Bilingual module manual

The generator does not create user documentation. After scaffolding, add
`internal/modules/<name>/manual/id/manual.md` and
`internal/modules/<name>/manual/en/manual.md`, then keep both updated as the
module's user-visible behavior changes. Follow
`.opencode/skills/module-manual/SKILL.md`.

## After generating

Install dependencies (needed for the new module `package.json` in the workspace),
then run the quality gate:

```bash
bun install
make lint
make test
```

The generated code is a starting point. Rename fields, adjust the route access
level, and extend the repository/service/handler to match your feature, keeping
the colocation and i18n conventions described in [Modules](./modules).
