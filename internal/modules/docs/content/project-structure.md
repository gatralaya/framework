---
title: Project structure
description: Where code lives in a Gatra project.
section: Getting started
order: 3
---

## Top level

The main entrypoint is `cmd/gatra/main.go`. Shared runtime code lives under `internal/framework/`. Feature modules live under `internal/modules/`.

Static assets are served from `static/`, and locale files live in `locales/`.

## Module layout

A typical module contains Go files for model, repository, service, handler, routes, and registration, plus a `view/` directory for React code and SSR page wrappers.

This keeps the feature easy to find and easy to change without jumping across unrelated folders.

## Shared layer

Use `internal/framework/` for cross-cutting runtime concerns and `internal/components/` for reusable UI primitives. Avoid adding new shared abstractions unless multiple modules truly need them.
