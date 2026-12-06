---
title: Frontend
description: SSR, React hydration, localization, and frontend builds.
section: Guides
order: 3
---

## Server-rendered page shell

Module pages use Go HTML templates under `view/pages/`. A page wrapper provides
metadata, stylesheet and script references, and initial data for React. The
server-rendered HTML is returned before the client bundle starts.

## React hydration

The module entrypoint mounts the React application into the page's mount point.
Keep the SSR skeleton geometry aligned with the hydrated UI to avoid layout
shift during startup. Use shared UI primitives from `internal/components/`
when they fit the feature.

## Bundling

The root `bun run build` builds the shared CSS and core frontend, then invokes
`scripts/build-modules.mjs`. Modules that declare a `build` script in their
`package.json` are discovered by `scripts/modules.mjs` and built separately.
Their output is served from `static/js/`.

Styles use Tailwind through the project build pipeline. Prefer existing utility
patterns and shared component classes over introducing global styles.

## Localization

`locales/id.json` and `locales/en.json` are the shared message catalogs for Go
templates and React. Add user-facing strings to both catalogs rather than
hardcoding copy in a component or template. The selected language is persisted
using the `gatra_lang` cookie.
