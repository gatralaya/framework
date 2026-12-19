---
title: Modules
description: Create, register, and build feature modules.
section: Guides
order: 1
---

## Module boundaries

Modules are feature-oriented packages under `internal/modules/<name>/`. A
module may own its model, repository, service, handlers, routes, React UI, and
optional SSR templates for public pages. Authenticated CRUD/manage screens are
SPAs backed by JSON APIs. Modules run in the same process and share the
framework runtime; they are not independent services.

## Registration

Each module registers itself during initialization:

```go
func init() {
    framework.RegisterModule(Register)
}
```

Module packages import `internal/framework/core` (whose Go package name is
`framework`) to register and use the runtime API. To include a built-in module
in the server, add its blank import to
`internal/framework/builtins/modules.go`; the `internal/framework` facade
imports that registry, so `cmd/gatra/main.go` only imports the facade.
Module packages register during initialization, and registration order can
affect route priority.

## Routes

Declare routes in `routes.go` and return `[]framework.Route`. Use
`framework.AccessPublic` for public routes and `framework.AccessPrivate` for
routes that require a session. Manage entry routes serve the SPA shell; API
routes return protected JSON. Public view/detail routes may render SSR when
crawlability or SEO is needed.

Private modules use the user namespace for page and API routes:
`/{username}/...` and `/{username}/api/...`. The namespace provides stable
navigation, bookmarks, and account-specific URLs; authorization is still enforced
by the session and the workspace/tenant boundary, never by the username alone.

## Application shell and frontend composition

The private `/app` page is a shared SPA shell with the sidebar, header,
workspace picker, and right control panel. Feature modules do not create their
own application shell; each module contributes private routes that lazily load
their React bundle, route-specific loading skeleton, and manual panel when
available. A generated module registry combines those contributions into one
client-side router, so navigation between modules needs no full-page request.

A page route that does not itself load private data may use `AccessPublic` so
the page code can perform the session redirect or validation. Data reads and
mutations must remain `AccessPrivate`.

## Frontend build discovery

Keep React/TypeScript code and optional public-page templates in the module's
`view/` directory.
If the module has a frontend bundle, add a `build` script to its `package.json`.
The root `bun run build` discovers and builds those modules automatically.

## Bilingual module manuals

Every module has a user or operator manual in both languages:
`internal/modules/<name>/manual/id/manual.md` and
`internal/modules/<name>/manual/en/manual.md`. Create both when adding a module
and keep them in sync whenever its user-visible behavior, workflows,
permissions, navigation, or configuration changes. The manuals should explain
how to use or operate the module, not repeat implementation details.

For modules that show a manual in the UI, load the matching Markdown file for
the selected language and render it in the module's manual panel. Follow
`.opencode/skills/module-manual/SKILL.md` for the authoring and synchronization
workflow.

A module that displays a manual may also include:

```text
internal/modules/<name>/
├── view/
│   ├── private-app.tsx
│   └── components/<Name>Manual.tsx
└── manual/
    ├── id/manual.md
    └── en/manual.md
```

## Background work

Some features need work outside the request path. Gatra Framework provides optional
runtime modules for a persistent job queue, interval scheduling, and email
delivery. They stay inactive—without goroutines or network connections—until
enabled. See [Job](job), [scheduler](scheduler), and [mailer](mailer) when a
feature needs asynchronous or scheduled work. For an end-to-end example inside
a feature module, see [Module usage example](module-usage).

## Conventions

- Keep feature-specific code in its module; use `internal/framework/` for
  cross-cutting runtime behavior and `internal/components/` for shared UI.
- Put user-facing text in both `locales/id.json` and `locales/en.json`.
- Build authenticated CRUD/manage screens as SPAs backed by protected JSON APIs;
  use SSR selectively for public view/detail URLs that need crawlability or SEO.
- Add focused tests and run `make lint` and `make test` before merging.

See `internal/modules/tasks/` for a backend and UI example, and
`internal/modules/auth/` for session-aware routes and integration with `/app`.
