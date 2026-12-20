---
title: Introduction
description: What Gatra Framework is and how its modular monolith architecture works.
section: Getting started
order: 1
---

## What is Gatra Framework?

Gatra Framework is a fullstack framework built with Go, React, and TypeScript. It follows
**colocation**: a feature's backend and frontend live together in
`internal/modules/<name>/`.

The application is a **modular monolith**. All modules are composed into one Go
process and one binary. The main database stores accounts and application
control data, while each user's tenant data is stored in a separate SQLite
database file. Modules provide logical boundaries in the codebase; they are not
separately deployed services.

## The problem it solves

In traditional MVC, code is split by global technical layers such as `controllers/`, `models/`, `views/`, `routes/`, and `services/`. Adding one feature like *invoices* means opening and changing many folders at once. When there are only a few features, this pattern is still manageable. When the codebase grows to dozens or hundreds of features, the context for one feature is scattered, changes are harder to trace, and related parts are easier to miss.

Gatra Framework solves this with module-based colocation: routes, handlers, data access, UI, and assets for the same feature live in one module directory.

| When adding a feature | Traditional MVC | Gatra (module colocation) |
| --- | --- | --- |
| Code location | Scattered across many technical-layer folders | Grouped in `internal/modules/<feature>/` |
| 1 feature | Still easy to follow | Easy to follow |
| Hundreds of features | Feature context is hard to find and change | Feature boundaries stay clear per module |
| Change impact | Requires jumping across global layers | Changes stay focused in the related module |

## Why SQLite?

SQLite makes the application easier to install and operate: there is no separate
database server to set up or run. The application can run as one binary, with a
main database for control data and separate SQLite files for each user's tenant
data. This reduces the components that need configuration, monitoring, and
maintenance, and makes deployment and data migration simpler.

SQLite is also lightweight, mature, and supports transactions, making it a good
fit for a single application instance with moderate write requirements. This
does not mean data is embedded in the binary: the main database and all user
database files need to be retained and backed up. For heavy write workloads or
vertical scaling, scale the instance resources and monitor disk capacity and
transaction queues. Separating databases per user limits data growth and write
contention between tenants.

## Why colocation?

Colocation means code that changes for the same reason lives close together. In Gatra Framework, a feature module is the primary unit of work, not a global technical layer.

A typical feature module lives in `internal/modules/<feature>/` and contains:

- `routes.go` — registers the feature's HTTP/JSON endpoints.
- `handler.go` / `service.go` — handles requests and feature business rules.
- `repository.go` / `model.go` — data access and feature data shapes.
- `pages.go` and optional SSR templates — public/view-detail pages that need crawlability or SEO.
- `view/` — React/TypeScript UI for management screens (SPA).
- `*_test.go` — tests for feature behavior next to the implementation.

A concrete example: the `internal/modules/tasks/` module contains routes, handlers, service, repository, models, attachments/comments, status/burndown projections, React views, and its tests in one module directory. When tasks behavior changes, a developer starts from this module instead of jumping across global `controllers/`, `services/`, or `views/` folders.

Colocation does **not** mean every piece of application code goes into a feature module. The boundaries remain:

- `internal/framework/` for runtime/cross-cutting concerns (router, auth, config, database, rendering, registry).
- `internal/components/` for reusable UI primitives shared across modules.
- `cmd/gatra` for application composition and importing registered modules.

Authenticated CRUD/manage screens remain SPAs backed by JSON APIs. Public pages that need crawlability/SEO can use `.gohtml` SSR in the same module. This keeps feature boundaries clear while still choosing the right delivery mode (SPA or SSR) for each page.

## Architecture at a glance

```mermaid
flowchart TD
    Browser["Browser"] --> Manage["Manage SPA"]
    Browser --> Public["Public detail"]

    subgraph Runtime["Gatra Framework"]
        Manage --> API["JSON API"]
        API --> Core["Handler + Service"]
        Core --> Repository["Repository"]
        Public --> SSR[".gohtml SSR"]
    end

    Repository --> Tenant[("Per-user SQLite")]
    Auth["Control data"] --> Main[("Main SQLite")]
    Modules["Registered modules"] -.-> Runtime
    SSR --> Browser
```

Modules register through `framework.RegisterModule` and are imported by
`cmd/gatra`. The module import order also determines route priority. This
approach keeps deployment simple while preserving feature-oriented code
boundaries; it does not make modules independently scalable services.

## Trade-offs

Colocation keeps everyday feature work focused, but a very large module can
still need deliberate internal organization. The frontend build uses Bun and
esbuild, so contributors need Bun in addition to Go.

## Next steps

Use the [Quickstart](quickstart) to run Gatra Framework locally, then read
[Project structure](project-structure) and [Modules](modules) to learn where
code belongs and how modules are composed.
