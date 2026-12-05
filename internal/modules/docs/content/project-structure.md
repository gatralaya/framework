---
title: Project structure
description: Where application, framework, and feature code lives.
section: Getting started
order: 3
---

## Top-level directories

```text
cmd/gatra/                 Application entrypoint and module imports
internal/framework/        Shared Go runtime: config, routing, SQLite, SSR, i18n
internal/components/       Reusable React/TypeScript UI primitives
internal/modules/          Feature modules, including their views
locales/                   Shared Indonesian and English message catalogs
static/                    Built CSS and frontend bundles
```

`cmd/gatra/main.go` composes the framework with the modules imported by the
application. The result is one Go process and one deployable binary.

## Feature module layout

```text
internal/modules/<name>/
  model.go
  repository.go
  service.go
  handler.go
  routes.go
  module.go
  view/
    pages/*.gohtml
    App.tsx
    api.ts
    components/*.tsx
    entry.tsx
  package.json
```

Not every module needs every file. The convention keeps backend code, SSR page
wrappers, and interactive UI close to the feature they implement.

## Request flow

API requests pass through a module handler to its service and repository, which
uses the shared SQLite database. Page requests render Go HTML templates for the
initial response; React hydrates the page to add client-side interaction.

Use `internal/framework/` for shared runtime behavior and
`internal/components/` for UI primitives used across modules. Keep feature
specific behavior in its owning module rather than adding shared abstractions
prematurely.
