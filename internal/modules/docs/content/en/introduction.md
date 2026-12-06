---
title: Introduction
description: What Gatra is and how its modular monolith architecture works.
section: Getting started
order: 1
---

## What is Gatra?

Gatra is a fullstack framework built with Go, React, and TypeScript. It follows
**colocation**: a feature's backend and frontend live together in
`internal/modules/<name>/`.

The application is a **modular monolith**. All modules are composed into one Go
process and one binary, and use the shared SQLite database. Modules provide
logical boundaries in the codebase; they are not separately deployed services.

## Why colocation?

A feature module owns its routes, handlers, data access, React UI, and optional
SSR templates for public pages. Authenticated CRUD/manage screens are SPAs
backed by JSON APIs; public view/detail pages may use SSR when crawlability or
SEO is needed. Keeping these pieces together makes a feature easier to locate
and change without scattering its implementation across global technical layers.
Cross-cutting runtime code belongs in `internal/framework/`, while reusable UI
primitives belong in `internal/components/`.

## Architecture at a glance

```text
Browser → SPA manage → JSON API → Go handler → service → repository → SQLite
Public detail → .gohtml SSR → browser

cmd/gatra → framework + registered modules → one process / one binary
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

Use the [Quickstart](quickstart) to run Gatra locally, then read
[Project structure](project-structure) and [Modules](modules) to learn where
code belongs and how modules are composed.
