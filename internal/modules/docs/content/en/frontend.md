---
title: Frontend
description: SSR, React hydration, localization, and frontend builds.
section: Guides
order: 4
---

## SPA management pages

Authenticated CRUD/manage pages are client-rendered SPAs. Their document shell
boots React; list, form, filtering, pagination, and mutations use the module's
JSON API without full-page navigation. Data and permissions remain server-owned:
authorize every API request and do not serialize private records into the HTML.
Support direct loads and refreshes on manage URLs; keep shareable state in the
URL when appropriate.

Use shared UI primitives from `internal/components/` when they fit the feature.
Show accessible loading, error, and empty states while API data is fetched.

In the private application, the `app` module owns the shared
header/sidebar/panel shell. Each feature module registers routes through
`private-app.tsx`, provides a route-specific loading fallback, and loads its
React component only when needed. A module manual is an optional right-panel
surface. Use query parameters for shareable context such as workspace and view,
and preserve the `/{username}/...` namespace when constructing URLs.

## Public server-rendered pages

Use Go HTML templates under `view/pages/` selectively for public view/detail
URLs that need crawlability, link previews, or SEO metadata. SSR should include
the public page's meaningful content and metadata, not only an empty React mount
point or loading skeleton. Never put private data in rendered HTML. If React
enhances SSR content, keep its first render consistent with the server output.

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
