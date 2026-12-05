---
title: Frontend
description: SSR shell, hydration, and styling.
section: Guides
order: 2
---

## SSR shell

Each page has a Go HTML wrapper under `view/pages/`. It includes metadata, loads the built CSS and JS bundle, and exposes `window.__INITIAL_DATA__` for hydration.

The shell should render a skeleton that matches the final layout to avoid layout shift.

## Hydration

The module entrypoint mounts a React component into `#app`. Shared shell components like `SiteShell` provide the common application frame.

Use shared UI components from `internal/components/` when they fit.

## Styling

Styles are built with Tailwind through the project build pipeline. Prefer existing utility patterns and shared component classes instead of adding new global styling rules.
