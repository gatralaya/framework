---
title: Comparison with Next.js (Go Support)
description: A brief comparison of Gatra Framework with Next.js 16.5 experimental Go support through route.go and proxy.go.
section: Comparison
order: 3
---

## Scope

This page compares Gatra Framework in this repository with
[Next.js 16.5](https://nextjs.org/blog/next-16-5), specifically the
[native language (Go) support](https://nextjs.org/blog/native-languages-in-nextjs)
introduced on December 2, 2026: the `route.go` and `proxy.go` conventions,
along with the first phase of rewriting the `next start` server in Go. Next.js
facts are summarized from the official [`route.go` API reference](https://nextjs.org/docs/app/api-reference/file-conventions/route-go)
(accessed 2026-12-23).

Go support in Next.js is still **experimental** and not recommended for
production. React, TypeScript, and Node.js remain the core of Next.js; Go is
used for selected backend paths within the same application rather than
replacing the entire runtime. Gatra Framework is a Go-first modular monolith.

This comparison is not a claim of complete feature parity; for Next.js details,
always refer to its official documentation.

## Summary of differences

| Aspect | Gatra Framework (this repository) | Next.js 16.5 (Go support) |
|---|---|---|
| Role of Go | Go-first: the entire backend, routing, and application process run in a single Go binary. | Experimental (`experimental.goRoutes: true`), not recommended for production; React/TypeScript/Node.js remain the core of the application. |
| Application shape | Modular monolith: modules composed via imports and `framework.RegisterModule` in `cmd/gatra`, one process/binary. | App Router application on Node.js; `route.go` directories are compiled by Turbopack into one shared Go executable serving all Go routes. |
| HTTP foundation | Standard Go handlers (`net/http`) through an internal mux/framework in a single process. | `route.go` uses `net/http` (`GET(w, r)`, `r.PathValue`, `ParamValues`); `next start --experimental-new-server` invokes Go routes directly without Node.js, while React rendering and TS/JS routes stay on Node.js. |
| Feature structure | **Colocation** per module in `internal/modules/<name>/`: routes, handlers, services, repositories, models, React UI, i18n, and tests. | File-system conventions under `app/` (Go routes alongside `page.tsx`/`route.ts`); `proxy.go` next to `app/` or inside `src/`. No application module registration. |
| Frontend | React + TypeScript bundled with Bun + esbuild (`static/js/*.js`); private CRUD/manage pages run as SPAs over JSON APIs. | React/TypeScript with the App Router (RSC, Server Actions, SSR/ISR/SSG) and Turbopack; `page.go` and `layout.go` are unsupported. |
| SSR & rendering | Go `.gohtml` templates are used selectively for public view/detail pages that need crawlability or SEO; SSR loads main content and metadata. | React rendering on Node.js; Go routes always execute dynamically and do not support ISR, `generateStaticParams`, `output: 'export'`, or Server Actions. |
| Database & migrations | SQLite as the shared database plus a separate file per tenant; SQL migrations are run by modules (`RunMigrations`). | No built-in database for `route.go`; driver/DB choice and migrations are managed entirely by the Go application. |
| Built-in features | Routing, auth/session (email one-time codes), workspaces, tasks, docs, jobs/scheduler/mailer (optional), i18n id/en, shared UI components. | Next.js features (routing, caching, React rendering); the `nextjs.org/go/proxy` SDK for `proxy.go`, with no built-in auth, database, or job queue for Go handlers. |
| Toolchain & build | Go 1.27.1+, Bun 1.4.5, Make, Air; `make dev`, `make test`, `make lint`, `make build`. | Go 1.24+ on `PATH` for `next dev`/`next build`, Turbopack required (Webpack unsupported), `go.mod` with `go 1.21+`, CGO-disabled builds; production does not need the Go toolchain. |
| Testing | `go test` + `vitest`/module-specific frontend tests; quality gate `make lint`/`make test`. | Direct `go run`/`go test` do not inject the generated wrapper or `ParamValues` helper; route integration is tested through Next.js, and a compile error in one route fails the build for all Go routes. |
| Deployment | Deployment script for an existing GCE VM through Cloudflare (`scripts/deploy-gce.sh`), systemd, one binary + SQLite files. | `next start` / `output: 'standalone'` copies the shared Go executable; adapters must support `runtime: 'go'`; builds target the build host's OS and architecture. |

## When to choose each

- **Choose Gatra Framework** if you want a lightweight, explicit Go-first
  codebase with feature-oriented colocation (backend/frontend/i18n in one
  module), SQLite without a separate database server, built-in features (auth,
  workspaces, jobs), and straightforward deployment to a VM without a Node.js
  runtime.
- **Choose Next.js with `route.go`** if your team is already invested in the
  Next.js/React ecosystem (RSC, ISR, hosting adapters) and wants to move
  specific CPU- or throughput-sensitive backend paths to Go without building a
  separate service and deployment, while accepting its experimental status and
  limitations.

## Read also: Colocation

If you come from Next.js, read the [Colocation](colocation) page before you
judge this comparison. It explains how Gatra Framework keeps each feature's Go
backend, React UI, i18n, routes, and tests in one module under
`internal/modules/<name>/`. That is different from the usual Next.js layout,
where routes, components, and API handlers are split across the `app/`
directory. The colocation page shows how a feature is built, tested, and shipped
as one unit, which is the main practical difference you will feel when moving
from Next.js conventions.

## Accuracy note

The Next.js facts on this page are summarized from the official Next.js 16.5
announcements and `route.go` API reference. Because Go support is still
experimental, conventions, limitations, and deployment support may change;
always refer to the official Next.js documentation for the latest information.
See also [Comparison with Laravel Go](comparison-laravel-go).
