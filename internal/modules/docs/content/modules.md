---
title: Modules
description: Create, register, and build feature modules.
section: Guides
order: 1
---

## Module boundaries

Modules are feature-oriented packages under `internal/modules/<name>/`. A
module may own its model, repository, service, handlers, routes, SSR templates,
and React UI. Modules run in the same process and share the framework runtime;
they are not independent services.

## Registration

Each module registers itself during initialization:

```go
func init() {
    framework.RegisterModule(Register)
}
```

Add a blank import for the module in `cmd/gatra/main.go` so its `init` function
runs. Import order determines route priority.

## Routes

Declare routes in `routes.go` and return `[]framework.Route`. Use
`framework.AccessPublic` for public routes and `framework.AccessPrivate` for
routes that require a session. Page routes commonly render an SSR shell; API
routes return JSON.

## Frontend build discovery

Keep React/TypeScript code and page wrappers in the module's `view/` directory.
If the module has a frontend bundle, add a `build` script to its `package.json`.
The root `bun run build` discovers and builds those modules automatically.

## Background work

Some features need work outside the request path. Gatra provides optional
runtime modules for a persistent job queue, interval scheduling, and email
delivery. They stay inactive—without goroutines or network connections—until
enabled. See [Job](job), [scheduler](scheduler), and [mailer](mailer) when a
feature needs asynchronous or scheduled work. For an end-to-end example inside
a feature module, see [Contoh penggunaan di modul](module-usage).

## Conventions

- Keep feature-specific code in its module; use `internal/framework/` for
  cross-cutting runtime behavior and `internal/components/` for shared UI.
- Put user-facing text in both `locales/id.json` and `locales/en.json`.
- Keep the server-rendered skeleton aligned with the hydrated layout.
- Add focused tests and run `make lint` and `make test` before merging.

See `internal/modules/tasks/` for a backend and UI example, and
`internal/modules/auth/` for session-aware routes and integration with `/app`.
