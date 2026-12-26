---
title: Project structure
description: Where application, framework, and feature code lives.
section: Getting started
order: 3
---

## Top-level directories

```text
.
├── cmd/
│   └── gatra/
│       └── main.go
├── internal/
│   ├── components/
│   ├── framework/
│   └── modules/
├── pkg/
│   ├── collectionstore/
│   └── id/
├── locales/
│   ├── en.json
│   └── id.json
└── static/
```

`cmd/gatra/main.go` starts the `internal/framework/` facade. The facade imports
the built-in registry in `internal/framework/builtins/`, while shared runtime
implementation lives in `internal/framework/core/`; feature modules depend on
that core package to avoid an import cycle. `internal/components/` contains
reusable React/TypeScript UI primitives, and `internal/modules/` contains
feature modules and their views. The result is one Go process and one
deployable binary.

## Feature module layout

```text
internal/modules/<name>/
├── handler.go
├── model.go
├── module.go
├── repository.go
├── routes.go
├── service.go
├── package.json
├── view/
│   ├── App.tsx
│   ├── api.ts
│   ├── components/
│   │   └── *.tsx
│   ├── private-app.tsx
│   └── entry.tsx
└── manual/
    ├── id/manual.md
    └── en/manual.md
```

Not every module needs every file. The convention keeps backend code, SSR page
wrappers, and interactive UI close to the feature they implement.

## Request flow

Private page requests are composed by the `/app` SPA shell and the module route
registry. Modules lazily load their React bundle, route-specific loading skeleton,
and manual panel while retaining module ownership of those surfaces.

API requests pass through session middleware, the module handler, service, and
repository. Control-plane account and metadata data is stored in the control
database. Module tenant data is opened through a per-user/workspace-owner SQLite
database resolver, rather than sharing one database across every tenant.

Public pages can use Go HTML templates for SSR. Private page shells should only
include menus and initial shell data, never workspace or task records.

Use `internal/framework/` for shared runtime behavior and
`internal/components/` for UI primitives used across modules. Keep feature
specific behavior in its owning module rather than adding shared abstractions
prematurely.

## SQLite persistence

Databases are opened by `internal/framework/core/database.go`. The
`busy_timeout`, foreign-key, and transaction-lock settings are included in the
DSN so every connection created by the pool keeps the same configuration.
`:memory:` databases continue to use a single connection.

Feature modules use `pkg/collectionstore/` for collection
schemas and records. Adding or removing fields is atomic with its related
indexes. Schema reads always obtain the current SQLite definition, preventing
stale cached data after DDL performed through another Store or pool in the
same process.
