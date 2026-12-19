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

A feature module owns its routes, handlers, data access, React UI, and optional
SSR templates for public pages. Authenticated CRUD/manage screens are SPAs
backed by JSON APIs; public view/detail pages may use SSR when crawlability or
SEO is needed. Keeping these pieces together makes a feature easier to locate
and change without scattering its implementation across global technical layers.
Cross-cutting runtime code belongs in `internal/framework/`, while reusable UI
primitives belong in `internal/components/`.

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
